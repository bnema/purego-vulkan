package integration_test

import (
	"runtime"
	"testing"
	"unsafe"

	"bnema.dev/purego-vulkan/vulkan"
)

// TestHardwareRayQuery builds a one-triangle BLAS and a one-instance TLAS on the
// discrete GPU and traces them with ray queries from a compute shader. The
// returned custom index also proves the packed bitfields of the instance.
// Run with PUREGO_VULKAN_HW_PROBE=1.
func TestHardwareRayQuery(t *testing.T) {
	const customIndex = 0x123456

	p := newGPUProbe(t)
	extensions := []string{"VK_KHR_deferred_host_operations", "VK_KHR_acceleration_structure", "VK_KHR_ray_query"}
	available := enumerateDeviceExtensions(t, p.instance, p.phys)
	for _, extension := range extensions {
		if !contains(available, extension) {
			unsupportedProbe(t, extension)
		}
	}

	rayQuery := vulkan.PhysicalDeviceRayQueryFeaturesKHR{SType: vulkan.StructureTypePhysicalDeviceRayQueryFeaturesKHR}
	structures := vulkan.PhysicalDeviceAccelerationStructureFeaturesKHR{SType: vulkan.StructureTypePhysicalDeviceAccelerationStructureFeaturesKHR, Next: unsafe.Pointer(&rayQuery)}
	vulkan12 := vulkan.PhysicalDeviceVulkan12Features{SType: vulkan.StructureTypePhysicalDeviceVulkan12Features, Next: unsafe.Pointer(&structures)}
	features := vulkan.PhysicalDeviceFeatures2{SType: vulkan.StructureTypePhysicalDeviceFeatures2, Next: unsafe.Pointer(&vulkan12)}
	p.instance.GetPhysicalDeviceFeatures2(p.phys, &features)
	if vulkan12.BufferDeviceAddress == 0 || structures.AccelerationStructure == 0 || rayQuery.RayQuery == 0 {
		unsupportedProbe(t, "bufferDeviceAddress, accelerationStructure or rayQuery feature")
	}
	// Enable only the three features used here.
	vulkan12 = vulkan.PhysicalDeviceVulkan12Features{SType: vulkan.StructureTypePhysicalDeviceVulkan12Features, Next: unsafe.Pointer(&structures), BufferDeviceAddress: 1}
	structures = vulkan.PhysicalDeviceAccelerationStructureFeaturesKHR{SType: vulkan.StructureTypePhysicalDeviceAccelerationStructureFeaturesKHR, Next: unsafe.Pointer(&rayQuery), AccelerationStructure: 1}
	p.openDevice(extensions, unsafe.Pointer(&vulkan12))

	dev := p.dev
	if !dev.HasGetBufferDeviceAddress() || !dev.HasCreateAccelerationStructureKHR() || !dev.HasDestroyAccelerationStructureKHR() ||
		!dev.HasGetAccelerationStructureBuildSizesKHR() || !dev.HasGetAccelerationStructureDeviceAddressKHR() ||
		!dev.HasCmdBuildAccelerationStructuresKHR() || !dev.HasCmdDispatch() {
		t.Fatal("BINDING_FAILURE: ray query commands missing")
	}
	limits := vulkan.PhysicalDeviceAccelerationStructurePropertiesKHR{SType: vulkan.StructureTypePhysicalDeviceAccelerationStructurePropertiesKHR}
	properties := vulkan.PhysicalDeviceProperties2{SType: vulkan.StructureTypePhysicalDeviceProperties2, Next: unsafe.Pointer(&limits)}
	p.instance.GetPhysicalDeviceProperties2(p.phys, &properties)

	const host = vulkan.MemoryPropertyHostVisibleBit | vulkan.MemoryPropertyHostCoherentBit
	const input = vulkan.BufferUsageAccelerationStructureBuildInputReadOnlyBitKHR | vulkan.BufferUsageShaderDeviceAddressBit

	vertices := [3][3]float32{{-1, -1, 0}, {1, -1, 0}, {0, 1, 0}}
	vertexBuffer, vertexMemory := p.buffer(vulkan.DeviceSize(unsafe.Sizeof(vertices)), input, host)
	writeMemory(p, vertexMemory, vertices)

	// The geometry data is a C union, written through the matching member. The
	// union is a uint64 array that the garbage collector does not scan: a Go
	// object referenced from it (pNext, a host address) must be pinned with
	// runtime.Pinner until C is done. Only device addresses are stored here.
	triangles := vulkan.AccelerationStructureGeometryKHR{SType: vulkan.StructureTypeAccelerationStructureGeometryKHR, GeometryType: vulkan.GeometryTypeTrianglesKHR, Flags: vulkan.GeometryOpaqueBitKHR}
	*(*vulkan.AccelerationStructureGeometryTrianglesDataKHR)(unsafe.Pointer(&triangles.Geometry)) = vulkan.AccelerationStructureGeometryTrianglesDataKHR{
		SType:        vulkan.StructureTypeAccelerationStructureGeometryTrianglesDataKHR,
		VertexFormat: vulkan.FormatR32g32b32Sfloat,
		VertexData:   vulkan.DeviceOrHostAddressConstKHR{p.address(vertexBuffer)},
		VertexStride: vulkan.DeviceSize(unsafe.Sizeof(vertices[0])),
		MaxVertex:    2,
		IndexType:    vulkan.IndexTypeNoneKHR,
	}
	alignment := uint64(limits.MinAccelerationStructureScratchOffsetAlignment)
	blas := p.accelerationStructure("BLAS", vulkan.AccelerationStructureTypeBottomLevelKHR, &triangles, alignment)

	blasInfo := vulkan.AccelerationStructureDeviceAddressInfoKHR{SType: vulkan.StructureTypeAccelerationStructureDeviceAddressInfoKHR, AccelerationStructure: blas.handle}
	instance := vulkan.AccelerationStructureInstanceKHR{
		Transform:                  vulkan.TransformMatrixKHR{Matrix: [3][4]float32{{1, 0, 0, 0}, {0, 1, 0, 0}, {0, 0, 1, 0}}},
		InstanceCustomIndexAndMask: vulkan.PackBits24_8(customIndex, 0xFF),
		InstanceShaderBindingTableRecordOffsetAndFlags: vulkan.PackBits24_8(0, uint32(vulkan.GeometryInstanceTriangleFacingCullDisableBitKHR)),
		AccelerationStructureReference:                 uint64(dev.GetAccelerationStructureDeviceAddressKHR(p.device, &blasInfo)),
	}
	instanceBuffer, instanceMemory := p.buffer(vulkan.DeviceSize(unsafe.Sizeof(instance)), input, host)
	writeMemory(p, instanceMemory, instance)

	instances := vulkan.AccelerationStructureGeometryKHR{SType: vulkan.StructureTypeAccelerationStructureGeometryKHR, GeometryType: vulkan.GeometryTypeInstancesKHR}
	*(*vulkan.AccelerationStructureGeometryInstancesDataKHR)(unsafe.Pointer(&instances.Geometry)) = vulkan.AccelerationStructureGeometryInstancesDataKHR{
		SType: vulkan.StructureTypeAccelerationStructureGeometryInstancesDataKHR,
		Data:  vulkan.DeviceOrHostAddressConstKHR{p.address(instanceBuffer)},
	}
	tlas := p.accelerationStructure("TLAS", vulkan.AccelerationStructureTypeTopLevelKHR, &instances, alignment)

	type result struct{ Hit, CustomIndex uint32 }
	results := [2]result{{^uint32(0), ^uint32(0)}, {^uint32(0), ^uint32(0)}}
	resultBuffer, resultMemory := p.buffer(vulkan.DeviceSize(unsafe.Sizeof(results)), vulkan.BufferUsageStorageBufferBit, host)
	writeMemory(p, resultMemory, results)

	compute := p.computePipeline("testdata/rayquery.spv", vulkan.DescriptorTypeAccelerationStructureKHR, vulkan.DescriptorTypeStorageBuffer)
	sceneWrite := vulkan.WriteDescriptorSetAccelerationStructureKHR{SType: vulkan.StructureTypeWriteDescriptorSetAccelerationStructureKHR, AccelerationStructureCount: 1, AccelerationStructures: &tlas.handle}
	resultInfo := vulkan.DescriptorBufferInfo{Buffer: resultBuffer, Range: vulkan.DeviceSize(unsafe.Sizeof(results))}
	writes := []vulkan.WriteDescriptorSet{
		{SType: vulkan.StructureTypeWriteDescriptorSet, Next: unsafe.Pointer(&sceneWrite), DstSet: compute.set, DstBinding: 0, DescriptorCount: 1, DescriptorType: vulkan.DescriptorTypeAccelerationStructureKHR},
		{SType: vulkan.StructureTypeWriteDescriptorSet, DstSet: compute.set, DstBinding: 1, DescriptorCount: 1, DescriptorType: vulkan.DescriptorTypeStorageBuffer, BufferInfo: &resultInfo},
	}
	dev.UpdateDescriptorSets(p.device, uint32(len(writes)), &writes[0], 0, nil)

	timed := p.timestampValidBits != 0 && dev.HasCreateQueryPool() && dev.HasCmdWriteTimestamp()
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
		blas.build(p, commands)
		p.barrier(commands, vulkan.PipelineStageAccelerationStructureBuildBitKHR, vulkan.AccessAccelerationStructureWriteBitKHR, vulkan.PipelineStageAccelerationStructureBuildBitKHR, vulkan.AccessAccelerationStructureReadBitKHR)
		tlas.build(p, commands)
		if timed {
			dev.CmdWriteTimestamp(commands, vulkan.PipelineStageAccelerationStructureBuildBitKHR, queries, 1)
		}
		p.barrier(commands, vulkan.PipelineStageAccelerationStructureBuildBitKHR, vulkan.AccessAccelerationStructureWriteBitKHR, vulkan.PipelineStageComputeShaderBit, vulkan.AccessAccelerationStructureReadBitKHR)
		dev.CmdBindPipeline(commands, vulkan.PipelineBindPointCompute, compute.pipeline)
		dev.CmdBindDescriptorSets(commands, vulkan.PipelineBindPointCompute, compute.layout, 0, 1, &compute.set, 0, nil)
		dev.CmdDispatch(commands, 1, 1, 1)
		p.barrier(commands, vulkan.PipelineStageComputeShaderBit, vulkan.AccessShaderWriteBit, vulkan.PipelineStageHostBit, vulkan.AccessHostReadBit)
	})

	var mapped unsafe.Pointer
	mustResult(t, "MapMemory", dev.MapMemory(p.device, resultMemory, 0, vulkan.DeviceSize(unsafe.Sizeof(results)), 0, &mapped))
	results = *(*[2]result)(mapped)
	dev.UnmapMemory(p.device, resultMemory)

	if want := (result{Hit: 1, CustomIndex: customIndex}); results[0] != want {
		t.Errorf("first ray = %#x, want hit with custom index %#x", results[0], customIndex)
	}
	if want := (result{}); results[1] != want {
		t.Errorf("second ray = %#x, want miss", results[1])
	}
	t.Logf("rays: %#x %#x", results[0], results[1])

	if timed {
		var stamps [2]uint64
		mustResult(t, "GetQueryPoolResults", dev.GetQueryPoolResults(p.device, queries, 0, 2, unsafe.Sizeof(stamps), unsafe.Pointer(&stamps), 8, vulkan.QueryResult64Bit|vulkan.QueryResultWaitBit))
		mask := ^uint64(0) >> (64 - p.timestampValidBits)
		t.Logf("BLAS and TLAS build: %.0f ns", float64((stamps[1]-stamps[0])&mask)*float64(p.properties.Limits.TimestampPeriod))
	}
}

// writeMemory copies value to the start of host-coherent memory.
func writeMemory[T any](p *gpuProbe, memory vulkan.DeviceMemory, value T) {
	p.t.Helper()
	var mapped unsafe.Pointer
	mustResult(p.t, "MapMemory", p.dev.MapMemory(p.device, memory, 0, vulkan.DeviceSize(unsafe.Sizeof(value)), 0, &mapped))
	*(*T)(mapped) = value
	p.dev.UnmapMemory(p.device, memory)
}

func (p *gpuProbe) address(buffer vulkan.Buffer) uint64 {
	info := vulkan.BufferDeviceAddressInfo{SType: vulkan.StructureTypeBufferDeviceAddressInfo, Buffer: buffer}
	return uint64(p.dev.GetBufferDeviceAddress(p.device, &info))
}

type accelerationStructure struct {
	handle vulkan.AccelerationStructureKHR
	info   vulkan.AccelerationStructureBuildGeometryInfoKHR
}

// accelerationStructure creates a structure for one primitive of geometry, with
// its storage and scratch buffers. build records its construction.
func (p *gpuProbe) accelerationStructure(name string, kind vulkan.AccelerationStructureTypeKHR, geometry *vulkan.AccelerationStructureGeometryKHR, scratchAlignment uint64) *accelerationStructure {
	t := p.t
	t.Helper()
	out := &accelerationStructure{info: vulkan.AccelerationStructureBuildGeometryInfoKHR{
		SType:         vulkan.StructureTypeAccelerationStructureBuildGeometryInfoKHR,
		Type:          kind,
		Flags:         vulkan.BuildAccelerationStructurePreferFastTraceBitKHR,
		Mode:          vulkan.BuildAccelerationStructureModeBuildKHR,
		GeometryCount: 1,
		Geometries:    geometry,
	}}
	primitives := uint32(1)
	sizes := vulkan.AccelerationStructureBuildSizesInfoKHR{SType: vulkan.StructureTypeAccelerationStructureBuildSizesInfoKHR}
	p.dev.GetAccelerationStructureBuildSizesKHR(p.device, vulkan.AccelerationStructureBuildTypeDeviceKHR, &out.info, &primitives, &sizes)
	if sizes.AccelerationStructureSize == 0 {
		t.Fatalf("%s: zero acceleration structure size", name)
	}
	t.Logf("%s: %d bytes, %d scratch bytes", name, sizes.AccelerationStructureSize, sizes.BuildScratchSize)

	storage, _ := p.buffer(sizes.AccelerationStructureSize, vulkan.BufferUsageAccelerationStructureStorageBitKHR|vulkan.BufferUsageShaderDeviceAddressBit, vulkan.MemoryPropertyDeviceLocalBit)
	info := vulkan.AccelerationStructureCreateInfoKHR{SType: vulkan.StructureTypeAccelerationStructureCreateInfoKHR, Buffer: storage, Size: sizes.AccelerationStructureSize, Type: kind}
	mustResult(t, "CreateAccelerationStructureKHR "+name, p.dev.CreateAccelerationStructureKHR(p.device, &info, nil, &out.handle))
	t.Cleanup(func() { p.dev.DestroyAccelerationStructureKHR(p.device, out.handle, nil) })

	scratch, _ := p.buffer(sizes.BuildScratchSize+vulkan.DeviceSize(scratchAlignment), vulkan.BufferUsageStorageBufferBit|vulkan.BufferUsageShaderDeviceAddressBit, vulkan.MemoryPropertyDeviceLocalBit)
	address := (p.address(scratch) + scratchAlignment - 1) &^ (scratchAlignment - 1)
	out.info.DstAccelerationStructure = out.handle
	out.info.ScratchData = vulkan.DeviceOrHostAddressKHR{address}
	return out
}

func (a *accelerationStructure) build(p *gpuProbe, commands vulkan.CommandBuffer) {
	ranges := vulkan.AccelerationStructureBuildRangeInfoKHR{PrimitiveCount: 1}
	pointer := &ranges
	p.dev.CmdBuildAccelerationStructuresKHR(commands, 1, &a.info, &pointer)
	runtime.KeepAlive(pointer)
}
