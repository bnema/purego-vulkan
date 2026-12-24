package integration_test

import (
	"encoding/binary"
	"fmt"
	"os"
	"runtime"
	"strings"
	"testing"
	"unsafe"

	"bnema.dev/purego"
	"bnema.dev/purego-vulkan/vulkan"
)

// gpuProbe holds the Vulkan objects shared by the GPU probes. Everything it
// creates is destroyed through t.Cleanup, in reverse order of creation.
type gpuProbe struct {
	t          *testing.T
	instance   *vulkan.InstanceDispatch
	phys       vulkan.PhysicalDevice
	properties vulkan.PhysicalDeviceProperties
	// Set by openDevice.
	device             vulkan.Device
	dev                *vulkan.DeviceDispatch
	queue              vulkan.Queue
	family             uint32
	timestampValidBits uint32
}

// newProbeInstance applies the hardware probe switches and creates the Vulkan
// 1.3 instance the probes use. To run under the validation layer, set
// VK_INSTANCE_LAYERS=VK_LAYER_KHRONOS_validation.
func newProbeInstance(t *testing.T) (vulkan.Instance, *vulkan.InstanceDispatch) {
	t.Helper()
	if os.Getenv("PUREGO_VULKAN_HW_PROBE") != "1" {
		t.Skip("set PUREGO_VULKAN_HW_PROBE=1")
	}
	if err := vulkan.Init(); err != nil {
		if strings.Contains(err.Error(), "resolve vkGetInstanceProcAddr") || strings.Contains(err.Error(), "dispatch") {
			t.Fatalf("BINDING_FAILURE: Init: %v", err)
		}
		t.Skipf("LOADER_UNAVAILABLE: %v", err)
	}
	global := vulkan.Global()
	if global == nil || !global.HasCreateInstance() {
		t.Fatal("BINDING_FAILURE: vkCreateInstance missing")
	}
	name := cStringBytes("Vulkan hardware probe")
	app := vulkan.ApplicationInfo{SType: vulkan.StructureTypeApplicationInfo, ApplicationName: &name[0], ApiVersion: vulkan.MakeVersion(1, 3, 0)}
	info := vulkan.InstanceCreateInfo{SType: vulkan.StructureTypeInstanceCreateInfo, ApplicationInfo: &app}
	var instance vulkan.Instance
	result := global.CreateInstance(&info, nil, &instance)
	runtime.KeepAlive(name)
	// A loader without a usable driver: nothing to probe.
	if result == vulkan.ErrorIncompatibleDriver {
		unsupportedProbe(t, "no Vulkan 1.3 driver: "+vulkan.ResultString(result))
	}
	mustResult(t, "CreateInstance", result)
	dispatch, err := vulkan.LoadInstanceDispatch(instance)
	if err != nil {
		if vulkan.VkDestroyInstance != nil {
			vulkan.VkDestroyInstance(instance, nil)
		}
		t.Fatalf("BINDING_FAILURE: LoadInstanceDispatch: %v", err)
	}
	t.Cleanup(func() { dispatch.DestroyInstance(instance, nil) })
	return instance, dispatch
}

// newGPUProbe creates an instance and selects the first discrete GPU supporting
// Vulkan 1.3.
func newGPUProbe(t *testing.T) *gpuProbe {
	t.Helper()
	instance, dispatch := newProbeInstance(t)
	p := &gpuProbe{t: t, instance: dispatch}
	for _, phys := range enumeratePhysicalDevices(t, dispatch, instance) {
		var properties vulkan.PhysicalDeviceProperties
		dispatch.GetPhysicalDeviceProperties(phys, &properties)
		if properties.DeviceType == vulkan.PhysicalDeviceTypeDiscreteGpu && properties.ApiVersion >= vulkan.MakeVersion(1, 3, 0) {
			p.phys, p.properties = phys, properties
			t.Logf("GPU: %s", fixedCString(properties.DeviceName[:]))
			return p
		}
	}
	unsupportedProbe(t, "no discrete GPU with Vulkan 1.3")
	return nil
}

// loadDeviceDispatch loads the dispatch table of device. On failure it destroys
// the device before returning the error.
func loadDeviceDispatch(instance *vulkan.InstanceDispatch, device vulkan.Device) (*vulkan.DeviceDispatch, error) {
	dispatch, err := vulkan.LoadDeviceDispatch(instance, device)
	if err == nil {
		return dispatch, nil
	}
	// A partially loaded dispatch is not returned, so resolve the destructor
	// through the instance's vkGetDeviceProcAddr.
	if !instance.HasGetDeviceProcAddr() {
		return nil, fmt.Errorf("%w (device leaked: vkGetDeviceProcAddr missing)", err)
	}
	name := cStringBytes("vkDestroyDevice")
	address := instance.GetDeviceProcAddr(device, &name[0])
	runtime.KeepAlive(name)
	if address == 0 {
		return nil, fmt.Errorf("%w (device leaked: vkDestroyDevice missing)", err)
	}
	var destroy func(vulkan.Device, *vulkan.AllocationCallbacks)
	purego.RegisterFunc(&destroy, uintptr(address))
	destroy(device, nil)
	return nil, err
}

// timestamps reports whether the queue supports timestamps, and fails if it does
// but a query command is missing.
func (p *gpuProbe) timestamps() bool {
	p.t.Helper()
	if p.timestampValidBits == 0 {
		return false
	}
	dev := p.dev
	if !dev.HasCreateQueryPool() || !dev.HasDestroyQueryPool() || !dev.HasCmdResetQueryPool() || !dev.HasCmdWriteTimestamp() || !dev.HasGetQueryPoolResults() {
		p.t.Fatal("BINDING_FAILURE: timestamp query commands missing")
	}
	return true
}

// openDevice creates a device with one queue supporting compute. features is
// the pNext chain of VkDeviceCreateInfo and may be nil.
func (p *gpuProbe) openDevice(extensions []string, features unsafe.Pointer) {
	t := p.t
	t.Helper()
	var count uint32
	p.instance.GetPhysicalDeviceQueueFamilyProperties(p.phys, &count, nil)
	if count == 0 {
		unsupportedProbe(t, "no queue families")
	}
	families := make([]vulkan.QueueFamilyProperties, count)
	p.instance.GetPhysicalDeviceQueueFamilyProperties(p.phys, &count, &families[0])
	found := false
	for i, family := range families[:count] {
		if family.QueueFlags&vulkan.QueueComputeBit != 0 {
			p.family, p.timestampValidBits, found = uint32(i), family.TimestampValidBits, true
			break
		}
	}
	if !found {
		unsupportedProbe(t, "no compute queue")
	}

	priority := float32(1)
	queue := vulkan.DeviceQueueCreateInfo{SType: vulkan.StructureTypeDeviceQueueCreateInfo, QueueFamilyIndex: p.family, QueueCount: 1, QueuePriorities: &priority}
	info := vulkan.DeviceCreateInfo{SType: vulkan.StructureTypeDeviceCreateInfo, Next: features, QueueCreateInfoCount: 1, QueueCreateInfos: &queue}
	names := make([][]byte, len(extensions))
	pointers := make([]*byte, len(extensions))
	for i, extension := range extensions {
		names[i] = cStringBytes(extension)
		pointers[i] = &names[i][0]
	}
	if len(extensions) > 0 {
		info.EnabledExtensionCount, info.PpEnabledExtensionNames = uint32(len(extensions)), &pointers[0]
	}
	mustResult(t, "CreateDevice", p.instance.CreateDevice(p.phys, &info, nil, &p.device))
	runtime.KeepAlive(names)
	dev, err := loadDeviceDispatch(p.instance, p.device)
	if err != nil {
		t.Fatalf("BINDING_FAILURE: LoadDeviceDispatch: %v", err)
	}
	p.dev = dev
	t.Cleanup(func() { dev.DestroyDevice(p.device, nil) })
	dev.GetDeviceQueue(p.device, p.family, 0, &p.queue)
}

// buffer creates a buffer bound to its own memory of a type with all of flags.
// A shader device address usage also allocates the memory for device addresses.
func (p *gpuProbe) buffer(size vulkan.DeviceSize, usage vulkan.BufferUsageFlags, flags vulkan.MemoryPropertyFlags) (vulkan.Buffer, vulkan.DeviceMemory) {
	t := p.t
	t.Helper()
	info := vulkan.BufferCreateInfo{SType: vulkan.StructureTypeBufferCreateInfo, Size: size, Usage: usage, SharingMode: vulkan.SharingModeExclusive}
	var buffer vulkan.Buffer
	mustResult(t, "CreateBuffer", p.dev.CreateBuffer(p.device, &info, nil, &buffer))
	var memory vulkan.DeviceMemory
	// Registered before the allocation so the buffer goes before its memory.
	t.Cleanup(func() {
		p.dev.DestroyBuffer(p.device, buffer, nil)
		p.dev.FreeMemory(p.device, memory, nil)
	})
	var requirements vulkan.MemoryRequirements
	p.dev.GetBufferMemoryRequirements(p.device, buffer, &requirements)
	var properties vulkan.PhysicalDeviceMemoryProperties
	p.instance.GetPhysicalDeviceMemoryProperties(p.phys, &properties)
	for i := uint32(0); i < properties.MemoryTypeCount; i++ {
		if requirements.MemoryTypeBits&(1<<i) == 0 || properties.MemoryTypes[i].PropertyFlags&flags != flags {
			continue
		}
		allocate := vulkan.MemoryAllocateInfo{SType: vulkan.StructureTypeMemoryAllocateInfo, AllocationSize: requirements.Size, MemoryTypeIndex: i}
		addressable := vulkan.MemoryAllocateFlagsInfo{SType: vulkan.StructureTypeMemoryAllocateFlagsInfo, Flags: vulkan.MemoryAllocateDeviceAddressBit}
		if usage&vulkan.BufferUsageShaderDeviceAddressBit != 0 {
			allocate.Next = unsafe.Pointer(&addressable)
		}
		mustResult(t, "AllocateMemory", p.dev.AllocateMemory(p.device, &allocate, nil, &memory))
		mustResult(t, "BindBufferMemory", p.dev.BindBufferMemory(p.device, buffer, memory, 0))
		return buffer, memory
	}
	t.Fatalf("no memory type with flags %#x for buffer usage %#x", flags, usage)
	return 0, 0
}

type computePipeline struct {
	pipeline vulkan.Pipeline
	layout   vulkan.PipelineLayout
	set      vulkan.DescriptorSet
}

// computePipeline builds the compute shader at path with one descriptor set
// holding one descriptor per entry of bindings, numbered from 0. The caller
// writes the descriptors.
func (p *gpuProbe) computePipeline(path string, bindings ...vulkan.DescriptorType) computePipeline {
	t := p.t
	t.Helper()
	if !p.dev.HasCreateComputePipelines() {
		t.Fatal("BINDING_FAILURE: vkCreateComputePipelines missing")
	}
	code := readSPIRV(t, path)

	layoutBindings := make([]vulkan.DescriptorSetLayoutBinding, len(bindings))
	poolSizes := make([]vulkan.DescriptorPoolSize, len(bindings))
	for i, kind := range bindings {
		layoutBindings[i] = vulkan.DescriptorSetLayoutBinding{Binding: uint32(i), DescriptorType: kind, DescriptorCount: 1, StageFlags: vulkan.ShaderStageComputeBit}
		poolSizes[i] = vulkan.DescriptorPoolSize{Type: kind, DescriptorCount: 1}
	}
	setInfo := vulkan.DescriptorSetLayoutCreateInfo{SType: vulkan.StructureTypeDescriptorSetLayoutCreateInfo, BindingCount: uint32(len(bindings)), Bindings: &layoutBindings[0]}
	var setLayout vulkan.DescriptorSetLayout
	mustResult(t, "CreateDescriptorSetLayout", p.dev.CreateDescriptorSetLayout(p.device, &setInfo, nil, &setLayout))
	t.Cleanup(func() { p.dev.DestroyDescriptorSetLayout(p.device, setLayout, nil) })

	poolInfo := vulkan.DescriptorPoolCreateInfo{SType: vulkan.StructureTypeDescriptorPoolCreateInfo, MaxSets: 1, PoolSizeCount: uint32(len(poolSizes)), PoolSizes: &poolSizes[0]}
	var pool vulkan.DescriptorPool
	mustResult(t, "CreateDescriptorPool", p.dev.CreateDescriptorPool(p.device, &poolInfo, nil, &pool))
	t.Cleanup(func() { p.dev.DestroyDescriptorPool(p.device, pool, nil) })

	var out computePipeline
	allocate := vulkan.DescriptorSetAllocateInfo{SType: vulkan.StructureTypeDescriptorSetAllocateInfo, DescriptorPool: pool, DescriptorSetCount: 1, SetLayouts: &setLayout}
	mustResult(t, "AllocateDescriptorSets", p.dev.AllocateDescriptorSets(p.device, &allocate, &out.set))

	layoutInfo := vulkan.PipelineLayoutCreateInfo{SType: vulkan.StructureTypePipelineLayoutCreateInfo, SetLayoutCount: 1, SetLayouts: &setLayout}
	mustResult(t, "CreatePipelineLayout", p.dev.CreatePipelineLayout(p.device, &layoutInfo, nil, &out.layout))
	t.Cleanup(func() { p.dev.DestroyPipelineLayout(p.device, out.layout, nil) })

	moduleInfo := vulkan.ShaderModuleCreateInfo{SType: vulkan.StructureTypeShaderModuleCreateInfo, CodeSize: uintptr(len(code) * 4), Code: &code[0]}
	var module vulkan.ShaderModule
	mustResult(t, "CreateShaderModule", p.dev.CreateShaderModule(p.device, &moduleInfo, nil, &module))
	defer p.dev.DestroyShaderModule(p.device, module, nil)

	entry := cStringBytes("main")
	info := vulkan.ComputePipelineCreateInfo{
		SType:  vulkan.StructureTypeComputePipelineCreateInfo,
		Stage:  vulkan.PipelineShaderStageCreateInfo{SType: vulkan.StructureTypePipelineShaderStageCreateInfo, Stage: vulkan.ShaderStageComputeBit, Module: module, Name: &entry[0]},
		Layout: out.layout,
	}
	mustResult(t, "CreateComputePipelines", p.dev.CreateComputePipelines(p.device, 0, 1, &info, nil, &out.pipeline))
	runtime.KeepAlive(entry)
	t.Cleanup(func() { p.dev.DestroyPipeline(p.device, out.pipeline, nil) })
	return out
}

// submit records one command buffer with record, submits it and waits for it.
func (p *gpuProbe) submit(record func(vulkan.CommandBuffer)) {
	t := p.t
	t.Helper()
	poolInfo := vulkan.CommandPoolCreateInfo{SType: vulkan.StructureTypeCommandPoolCreateInfo, QueueFamilyIndex: p.family}
	var pool vulkan.CommandPool
	mustResult(t, "CreateCommandPool", p.dev.CreateCommandPool(p.device, &poolInfo, nil, &pool))
	defer p.dev.DestroyCommandPool(p.device, pool, nil)
	allocate := vulkan.CommandBufferAllocateInfo{SType: vulkan.StructureTypeCommandBufferAllocateInfo, CommandPool: pool, Level: vulkan.CommandBufferLevelPrimary, CommandBufferCount: 1}
	var commands vulkan.CommandBuffer
	mustResult(t, "AllocateCommandBuffers", p.dev.AllocateCommandBuffers(p.device, &allocate, &commands))
	begin := vulkan.CommandBufferBeginInfo{SType: vulkan.StructureTypeCommandBufferBeginInfo, Flags: vulkan.CommandBufferUsageOneTimeSubmitBit}
	mustResult(t, "BeginCommandBuffer", p.dev.BeginCommandBuffer(commands, &begin))
	record(commands)
	mustResult(t, "EndCommandBuffer", p.dev.EndCommandBuffer(commands))

	fenceInfo := vulkan.FenceCreateInfo{SType: vulkan.StructureTypeFenceCreateInfo}
	var fence vulkan.Fence
	mustResult(t, "CreateFence", p.dev.CreateFence(p.device, &fenceInfo, nil, &fence))
	defer p.dev.DestroyFence(p.device, fence, nil)
	info := vulkan.SubmitInfo{SType: vulkan.StructureTypeSubmitInfo, CommandBufferCount: 1, CommandBuffers: &commands}
	mustResult(t, "QueueSubmit", p.dev.QueueSubmit(p.queue, 1, &info, fence))
	// Deferred last, so the queue is idle before the objects above are destroyed.
	defer p.dev.DeviceWaitIdle(p.device)
	mustResult(t, "WaitForFences", p.dev.WaitForFences(p.device, 1, &fence, 1, 10_000_000_000))
}

// barrier records a global memory dependency between two stages.
func (p *gpuProbe) barrier(commands vulkan.CommandBuffer, srcStage vulkan.PipelineStageFlags, srcAccess vulkan.AccessFlags, dstStage vulkan.PipelineStageFlags, dstAccess vulkan.AccessFlags) {
	barrier := vulkan.MemoryBarrier{SType: vulkan.StructureTypeMemoryBarrier, SrcAccessMask: srcAccess, DstAccessMask: dstAccess}
	p.dev.CmdPipelineBarrier(commands, srcStage, dstStage, 0, 1, &barrier, 0, nil, 0, nil)
}

func readSPIRV(t *testing.T, path string) []uint32 {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(data) == 0 || len(data)%4 != 0 {
		t.Fatalf("%s: %d bytes is not a SPIR-V module", path, len(data))
	}
	words := make([]uint32, len(data)/4)
	for i := range words {
		words[i] = binary.LittleEndian.Uint32(data[i*4:])
	}
	return words
}
