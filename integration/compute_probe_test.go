package integration_test

import (
	"testing"
	"unsafe"

	"bnema.dev/purego-vulkan/vulkan"
)

// TestHardwareCompute doubles values with a compute shader on the discrete GPU:
// staging buffer, device-local buffer, dispatch, and back, timed by timestamps.
// Run with PUREGO_VULKAN_HW_PROBE=1.
func TestHardwareCompute(t *testing.T) {
	p := newGPUProbe(t)
	p.openDevice(nil, nil)
	dev := p.dev
	if !dev.HasCmdCopyBuffer() || !dev.HasCmdDispatch() {
		t.Fatalf("BINDING_FAILURE: copy=%t dispatch=%t", dev.HasCmdCopyBuffer(), dev.HasCmdDispatch())
	}
	timed := p.timestampValidBits != 0
	if timed && (!dev.HasCreateQueryPool() || !dev.HasDestroyQueryPool() || !dev.HasCmdResetQueryPool() || !dev.HasCmdWriteTimestamp() || !dev.HasGetQueryPoolResults()) {
		t.Fatal("BINDING_FAILURE: timestamp query commands missing")
	}

	const count = 256
	const size = vulkan.DeviceSize(count * 4)
	staging, stagingMemory := p.buffer(size, vulkan.BufferUsageTransferSrcBit|vulkan.BufferUsageTransferDstBit, vulkan.MemoryPropertyHostVisibleBit|vulkan.MemoryPropertyHostCoherentBit)
	local, _ := p.buffer(size, vulkan.BufferUsageTransferSrcBit|vulkan.BufferUsageTransferDstBit|vulkan.BufferUsageStorageBufferBit, vulkan.MemoryPropertyDeviceLocalBit)
	var mapped unsafe.Pointer
	mustResult(t, "MapMemory", dev.MapMemory(p.device, stagingMemory, 0, size, 0, &mapped))
	defer dev.UnmapMemory(p.device, stagingMemory)
	values := unsafe.Slice((*uint32)(mapped), count)
	input := func(i int) uint32 { return uint32(i)*3 + 1 }
	for i := range values {
		values[i] = input(i)
	}

	compute := p.computePipeline("testdata/double.spv", vulkan.DescriptorTypeStorageBuffer)
	bufferInfo := vulkan.DescriptorBufferInfo{Buffer: local, Range: size}
	write := vulkan.WriteDescriptorSet{SType: vulkan.StructureTypeWriteDescriptorSet, DstSet: compute.set, DescriptorCount: 1, DescriptorType: vulkan.DescriptorTypeStorageBuffer, BufferInfo: &bufferInfo}
	dev.UpdateDescriptorSets(p.device, 1, &write, 0, nil)

	var queries vulkan.QueryPool
	if timed {
		info := vulkan.QueryPoolCreateInfo{SType: vulkan.StructureTypeQueryPoolCreateInfo, QueryType: vulkan.QueryTypeTimestamp, QueryCount: 2}
		mustResult(t, "CreateQueryPool", dev.CreateQueryPool(p.device, &info, nil, &queries))
		defer dev.DestroyQueryPool(p.device, queries, nil)
	}

	p.submit(func(commands vulkan.CommandBuffer) {
		if timed {
			dev.CmdResetQueryPool(commands, queries, 0, 2)
			dev.CmdWriteTimestamp(commands, vulkan.PipelineStageTopOfPipeBit, queries, 0)
		}
		region := vulkan.BufferCopy{Size: size}
		dev.CmdCopyBuffer(commands, staging, local, 1, &region)
		p.barrier(commands, vulkan.PipelineStageTransferBit, vulkan.AccessTransferWriteBit, vulkan.PipelineStageComputeShaderBit, vulkan.AccessShaderReadBit|vulkan.AccessShaderWriteBit)
		dev.CmdBindPipeline(commands, vulkan.PipelineBindPointCompute, compute.pipeline)
		dev.CmdBindDescriptorSets(commands, vulkan.PipelineBindPointCompute, compute.layout, 0, 1, &compute.set, 0, nil)
		dev.CmdDispatch(commands, count/64, 1, 1)
		p.barrier(commands, vulkan.PipelineStageComputeShaderBit, vulkan.AccessShaderWriteBit, vulkan.PipelineStageTransferBit, vulkan.AccessTransferReadBit)
		dev.CmdCopyBuffer(commands, local, staging, 1, &region)
		p.barrier(commands, vulkan.PipelineStageTransferBit, vulkan.AccessTransferWriteBit, vulkan.PipelineStageHostBit, vulkan.AccessHostReadBit)
		if timed {
			dev.CmdWriteTimestamp(commands, vulkan.PipelineStageBottomOfPipeBit, queries, 1)
		}
	})

	for i, got := range values {
		if want := 2 * input(i); got != want {
			t.Fatalf("value %d = %d, want %d", i, got, want)
		}
	}
	t.Logf("%d values doubled", count)

	if !timed {
		t.Log("timestamps unsupported: TimestampValidBits is 0")
		return
	}
	var stamps [2]uint64
	mustResult(t, "GetQueryPoolResults", dev.GetQueryPoolResults(p.device, queries, 0, 2, unsafe.Sizeof(stamps), unsafe.Pointer(&stamps), 8, vulkan.QueryResult64Bit|vulkan.QueryResultWaitBit))
	mask := ^uint64(0) >> (64 - p.timestampValidBits)
	first, second := stamps[0]&mask, stamps[1]&mask
	if second < first {
		t.Fatalf("timestamps go backwards: %d then %d", first, second)
	}
	period := float64(p.properties.Limits.TimestampPeriod)
	t.Logf("timestamps %d -> %d: %.0f ns (period %g ns, %d valid bits)", first, second, float64(second-first)*period, period, p.timestampValidBits)
}
