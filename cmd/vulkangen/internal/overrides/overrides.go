package overrides

import (
	"fmt"
	"maps"
	"strings"

	"bnema.dev/purego-vulkan/cmd/vulkangen/internal/model"
)

var InitialCommands = []string{
	"vkGetInstanceProcAddr",
	"vkCreateInstance",
	"vkDestroyInstance",
	"vkEnumerateInstanceVersion",
	"vkEnumerateInstanceExtensionProperties",
	"vkEnumerateInstanceLayerProperties",
	"vkEnumeratePhysicalDevices",
	"vkGetPhysicalDeviceProperties",
	"vkGetPhysicalDeviceProperties2",
	"vkGetPhysicalDeviceFormatProperties2",
	"vkGetPhysicalDeviceImageFormatProperties2",
	"vkGetPhysicalDeviceMemoryProperties",
	"vkGetPhysicalDeviceMemoryProperties2",
	"vkGetPhysicalDeviceFeatures2",
	"vkGetPhysicalDeviceQueueFamilyProperties",
	"vkGetPhysicalDeviceQueueFamilyProperties2",
	"vkEnumerateDeviceExtensionProperties",
	"vkCreateDevice",
	"vkGetDeviceProcAddr",
	"vkDestroyDevice",
	"vkGetDeviceQueue",
	"vkDeviceWaitIdle",
	"vkQueueWaitIdle",
	"vkQueueSubmit",
	"vkCreateCommandPool",
	"vkDestroyCommandPool",
	"vkAllocateCommandBuffers",
	"vkFreeCommandBuffers",
	"vkBeginCommandBuffer",
	"vkEndCommandBuffer",
	"vkResetCommandBuffer",
	"vkCreateFence",
	"vkDestroyFence",
	"vkWaitForFences",
	"vkResetFences",
	"vkCreateSemaphore",
	"vkDestroySemaphore",
	"vkCreateImage",
	"vkDestroyImage",
	"vkGetImageMemoryRequirements",
	"vkGetImageMemoryRequirements2",
	"vkAllocateMemory",
	"vkFreeMemory",
	"vkBindImageMemory",
	"vkBindImageMemory2",
	"vkCreateImageView",
	"vkDestroyImageView",
	"vkCreateSampler",
	"vkDestroySampler",
	"vkCreateShaderModule",
	"vkDestroyShaderModule",
	"vkCreatePipelineLayout",
	"vkDestroyPipelineLayout",
	"vkCreateDescriptorSetLayout",
	"vkDestroyDescriptorSetLayout",
	"vkCreateDescriptorPool",
	"vkDestroyDescriptorPool",
	"vkAllocateDescriptorSets",
	"vkUpdateDescriptorSets",

	// Renderer-ready low-level surface: buffer upload, transfer, graphics pipeline,
	// draw, and dynamic rendering. Pipeline cache management commands are omitted;
	// VkPipelineCache is still selected through vkCreateGraphicsPipelines.
	"vkCreateBuffer",
	"vkDestroyBuffer",
	"vkGetBufferMemoryRequirements",
	"vkBindBufferMemory",
	"vkMapMemory",
	"vkUnmapMemory",
	"vkFlushMappedMemoryRanges",
	"vkInvalidateMappedMemoryRanges",
	"vkCmdCopyBufferToImage",
	"vkCmdBlitImage",
	"vkCmdCopyImage",
	"vkCmdPipelineBarrier",
	"vkCreateGraphicsPipelines",
	"vkDestroyPipeline",
	"vkCmdBindPipeline",
	"vkCmdBindDescriptorSets",
	"vkCmdBindVertexBuffers",
	"vkCmdBindIndexBuffer",
	"vkCmdDraw",
	"vkCmdDrawIndexed",
	"vkCmdPushConstants",
	"vkCmdBeginRendering",
	"vkCmdEndRendering",
	"vkCmdCopyImageToBuffer",
	"vkCmdPipelineBarrier2",
	"vkQueueSubmit2",
	"vkCreateDebugUtilsMessengerEXT",
	"vkDestroyDebugUtilsMessengerEXT",
}

var RequiredExtensions = []string{
	"VK_KHR_get_physical_device_properties2",
	"VK_KHR_bind_memory2",
	"VK_KHR_get_memory_requirements2",
	"VK_KHR_dedicated_allocation",
	"VK_KHR_external_memory_capabilities",
	"VK_KHR_external_memory",
	"VK_KHR_external_memory_fd",
	"VK_EXT_external_memory_dma_buf",
	"VK_EXT_image_drm_format_modifier",
	"VK_EXT_physical_device_drm",
	"VK_KHR_external_semaphore",
	"VK_KHR_external_semaphore_fd",
	"VK_KHR_synchronization2",
	"VK_EXT_queue_family_foreign",
	"VK_KHR_dynamic_rendering",
	"VK_EXT_debug_utils",
	"VK_EXT_global_priority",
	"VK_KHR_global_priority",
}

// gameCommands, gameExtensions and gameRootTypes are what the game profile adds
// to the WSI profile.
var gameCommands = []string{
	// Buffer copies.
	"vkCmdCopyBuffer",
	"vkCmdFillBuffer",
	"vkCmdUpdateBuffer",
	// Dynamic state.
	"vkCmdSetViewport",
	"vkCmdSetScissor",
	"vkCmdSetViewportWithCount",
	"vkCmdSetScissorWithCount",
	"vkCmdSetCullMode",
	"vkCmdSetFrontFace",
	"vkCmdSetPrimitiveTopology",
	"vkCmdSetDepthTestEnable",
	"vkCmdSetDepthWriteEnable",
	"vkCmdSetDepthCompareOp",
	"vkCmdSetDepthBias",
	"vkCmdSetDepthBiasEnable",
	// Compute and indirect draws.
	"vkCreateComputePipelines",
	"vkCmdDispatch",
	"vkCmdDispatchIndirect",
	"vkCmdDrawIndirect",
	"vkCmdDrawIndexedIndirect",
	"vkCmdDrawIndirectCount",
	"vkCmdDrawIndexedIndirectCount",
	// Pipeline cache and timing.
	"vkCreatePipelineCache",
	"vkDestroyPipelineCache",
	"vkGetPipelineCacheData",
	"vkCreateQueryPool",
	"vkDestroyQueryPool",
	"vkGetQueryPoolResults",
	"vkCmdResetQueryPool",
	"vkResetQueryPool",
	"vkCmdWriteTimestamp",
	"vkCmdWriteTimestamp2",
	// Buffer memory and physical device queries.
	"vkGetBufferDeviceAddress",
	"vkGetBufferMemoryRequirements2",
	"vkBindBufferMemory2",
	"vkGetPhysicalDeviceFormatProperties",
	"vkGetPhysicalDeviceFeatures",
	// Pools and fences.
	"vkResetCommandPool",
	"vkResetDescriptorPool",
	"vkFreeDescriptorSets",
	"vkGetFenceStatus",
}

var gameExtensions = []string{
	"VK_KHR_deferred_host_operations",
	"VK_KHR_acceleration_structure",
	"VK_KHR_ray_query",
}

// gameRootTypes are structs that no selected command takes by type, such as
// pNext chain members and indirect buffer layouts.
var gameRootTypes = []string{
	"VkPhysicalDeviceVulkan11Features",
	"VkPhysicalDeviceVulkan12Features",
	"VkPhysicalDeviceVulkan13Features",
	"VkDescriptorSetLayoutBindingFlagsCreateInfo",
	"VkDescriptorSetVariableDescriptorCountAllocateInfo",
	"VkDrawIndirectCommand",
	"VkDrawIndexedIndirectCommand",
	"VkDispatchIndirectCommand",
	"VkMemoryAllocateFlagsInfo",
	"VkPipelineRenderingCreateInfo",
	"VkAccelerationStructureInstanceKHR",
	"VkWriteDescriptorSetAccelerationStructureKHR",
}

var CommandOverrides = map[string]model.CommandOverride{
	"vkEnumerateInstanceVersion": {Optional: true},
	"vkGetDeviceProcAddr":        {Dispatch: model.DispatchInstance},

	"vkGetMemoryFdKHR":                         {Dispatch: model.DispatchDevice, Optional: true},
	"vkGetMemoryFdPropertiesKHR":               {Dispatch: model.DispatchDevice, Optional: true},
	"vkImportSemaphoreFdKHR":                   {Dispatch: model.DispatchDevice, Optional: true},
	"vkGetSemaphoreFdKHR":                      {Dispatch: model.DispatchDevice, Optional: true},
	"vkGetImageDrmFormatModifierPropertiesEXT": {Dispatch: model.DispatchDevice, Optional: true},
	"vkCreateDebugUtilsMessengerEXT":           {Dispatch: model.DispatchInstance, Optional: true},
	"vkDestroyDebugUtilsMessengerEXT":          {Dispatch: model.DispatchInstance, Optional: true},
	"vkCmdPipelineBarrier2":                    {Dispatch: model.DispatchDevice, Optional: true},
	"vkQueueSubmit2":                           {Dispatch: model.DispatchDevice, Optional: true},
}

type Profile string

const (
	ProfileRenderer Profile = "renderer"
	ProfileWSI      Profile = "wsi"
	ProfileGame     Profile = "game"
	ProfileComplete Profile = "complete"
)

func DefaultSelection() model.SelectionConfig {
	return rendererSelection()
}

func SelectionForProfile(reg *model.Registry, profile Profile) (model.SelectionConfig, error) {
	switch profile {
	case "", ProfileRenderer:
		return rendererSelection(), nil
	case ProfileWSI:
		return wsiSelection(), nil
	case ProfileGame:
		return gameSelection(), nil
	case ProfileComplete:
		if reg == nil {
			return model.SelectionConfig{}, fmt.Errorf("complete profile requires a registry")
		}
		return completeSelection(reg), nil
	default:
		return model.SelectionConfig{}, fmt.Errorf("unknown Vulkan generation profile %q", profile)
	}
}

func rendererSelection() model.SelectionConfig {
	return model.SelectionConfig{
		// Dedicated allocation is required for exportable DRM modifier images.
		// The structs are not direct command parameters, so retain them as roots.
		RootTypes: []string{
			"VkMemoryDedicatedRequirements",
			"VkMemoryDedicatedAllocateInfo",
			"VkDrmFormatModifierPropertiesList2EXT",
		},
		Commands:         append([]string(nil), InitialCommands...),
		Extensions:       append([]string(nil), RequiredExtensions...),
		CoreVersions:     []string{"VK_VERSION_1_0", "VK_VERSION_1_1", "VK_VERSION_1_2", "VK_VERSION_1_3"},
		CommandOverrides: cloneCommandOverrides(),
	}
}

func wsiSelection() model.SelectionConfig {
	cfg := rendererSelection()
	cfg.Commands = append(cfg.Commands,
		"vkCmdCopyImageToBuffer",
		"vkCmdClearColorImage",
		"vkGetImageSubresourceLayout",
		"vkWaitSemaphores",
		"vkSignalSemaphore",
		"vkGetSemaphoreCounterValue",
	)
	for _, name := range []string{
		"vkWaitSemaphores",
		"vkSignalSemaphore",
		"vkGetSemaphoreCounterValue",
	} {
		override := cfg.CommandOverrides[name]
		override.Optional = true
		cfg.CommandOverrides[name] = override
	}
	cfg.Extensions = append(cfg.Extensions,
		"VK_KHR_surface",
		"VK_KHR_swapchain",
		"VK_KHR_wayland_surface",
		"VK_KHR_xcb_surface",
		"VK_KHR_xlib_surface",
		"VK_KHR_timeline_semaphore",
	)
	return cfg
}

// gameSelection extends the WSI profile. Its commands are optional so that a
// driver lacking some of them, ray tracing in particular, still loads.
func gameSelection() model.SelectionConfig {
	cfg := wsiSelection()
	cfg.Commands = append(cfg.Commands, gameCommands...)
	for _, name := range gameCommands {
		override := cfg.CommandOverrides[name]
		override.Optional = true
		cfg.CommandOverrides[name] = override
	}
	cfg.Extensions = append(cfg.Extensions, gameExtensions...)
	cfg.RootTypes = append(cfg.RootTypes, gameRootTypes...)
	return cfg
}

func completeSelection(reg *model.Registry) model.SelectionConfig {
	cfg := rendererSelection()
	cfg.Commands = allCommandNames(reg)
	cfg.Extensions = nil
	cfg.CoreVersions = allVulkanCoreVersions(reg)
	cfg.CommandOverrides = cloneCommandOverrides()

	required := make(map[string]bool, len(InitialCommands))
	for _, name := range InitialCommands {
		required[name] = true
	}
	for _, name := range cfg.Commands {
		if required[name] {
			continue
		}
		override := cfg.CommandOverrides[name]
		override.Optional = true
		cfg.CommandOverrides[name] = override
	}
	return cfg
}

func allCommandNames(reg *model.Registry) []string {
	seen := make(map[string]bool, len(reg.Commands))
	out := make([]string, 0, len(reg.Commands))
	for _, cmd := range reg.Commands {
		if cmd.Name == "" || seen[cmd.Name] {
			continue
		}
		seen[cmd.Name] = true
		out = append(out, cmd.Name)
	}
	return out
}

func allVulkanCoreVersions(reg *model.Registry) []string {
	out := make([]string, 0, len(reg.Features))
	for _, feature := range reg.Features {
		if feature.Name == "" || !strings.HasPrefix(feature.Name, "VK_VERSION_") || !hasAPIToken(feature.API, "vulkan") {
			continue
		}
		out = append(out, feature.Name)
	}
	return out
}

func hasAPIToken(value, want string) bool {
	for token := range strings.SplitSeq(value, ",") {
		if strings.TrimSpace(token) == want {
			return true
		}
	}
	return false
}

func cloneCommandOverrides() map[string]model.CommandOverride {
	out := make(map[string]model.CommandOverride, len(CommandOverrides))
	maps.Copy(out, CommandOverrides)
	return out
}
