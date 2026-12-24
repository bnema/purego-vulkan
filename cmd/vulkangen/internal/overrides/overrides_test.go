package overrides_test

import (
	"path/filepath"
	"testing"

	"bnema.dev/purego-vulkan/cmd/vulkangen/internal/model"
	"bnema.dev/purego-vulkan/cmd/vulkangen/internal/overrides"
	"bnema.dev/purego-vulkan/cmd/vulkangen/internal/parser"
)

func TestWSIProfileSelectsLinuxPresentationAndReadbackSurface(t *testing.T) {
	reg := parsePinnedRegistry(t)
	cfg, err := overrides.SelectionForProfile(reg, overrides.ProfileWSI)
	if err != nil {
		t.Fatalf("SelectionForProfile(wsi) error = %v", err)
	}
	sel, err := model.Select(reg, cfg)
	if err != nil {
		t.Fatalf("Select(wsi) error = %v", err)
	}

	for _, tt := range []struct {
		name     string
		optional bool
	}{
		{"vkCreateWaylandSurfaceKHR", true},
		{"vkCreateXcbSurfaceKHR", true},
		{"vkCreateXlibSurfaceKHR", true},
		{"vkCreateSwapchainKHR", true},
		{"vkGetSwapchainImagesKHR", true},
		{"vkAcquireNextImageKHR", true},
		{"vkQueuePresentKHR", true},
		{"vkCmdCopyImageToBuffer", false},
		{"vkCmdClearColorImage", false},
		{"vkGetImageSubresourceLayout", false},
		{"vkGetSemaphoreCounterValue", true},
		{"vkGetSemaphoreCounterValueKHR", true},
		{"vkWaitSemaphores", true},
		{"vkWaitSemaphoresKHR", true},
		{"vkSignalSemaphore", true},
		{"vkSignalSemaphoreKHR", true},
	} {
		cmd := sel.CommandByName(tt.name)
		if cmd == nil {
			t.Fatalf("WSI profile missing command %s", tt.name)
		}
		if cmd.Optional != tt.optional {
			t.Fatalf("WSI command %s optional = %t, want %t", tt.name, cmd.Optional, tt.optional)
		}
	}

	for _, name := range []string{
		"VK_KHR_surface",
		"VK_KHR_swapchain",
		"VK_KHR_wayland_surface",
		"VK_KHR_xcb_surface",
		"VK_KHR_xlib_surface",
		"VK_KHR_timeline_semaphore",
	} {
		if sel.ExtensionByName(name) == nil {
			t.Fatalf("WSI profile missing extension %s", name)
		}
	}

	for _, name := range []string{"wl_display", "wl_surface", "xcb_connection_t", "xcb_window_t", "Display", "Window"} {
		if sel.TypeByName(name) == nil {
			t.Fatalf("WSI profile missing native platform type %s", name)
		}
	}
	for _, name := range []string{
		"VkMemoryDedicatedRequirements",
		"VkMemoryDedicatedRequirementsKHR",
		"VkMemoryDedicatedAllocateInfo",
		"VkMemoryDedicatedAllocateInfoKHR",
	} {
		if sel.TypeByName(name) == nil {
			t.Fatalf("WSI profile missing exportable-image type %s", name)
		}
	}
}

func TestGameProfileExtendsWSIWithOptionalCommands(t *testing.T) {
	reg := parsePinnedRegistry(t)
	selectProfile := func(profile overrides.Profile) *model.SelectedRegistry {
		cfg, err := overrides.SelectionForProfile(reg, profile)
		if err != nil {
			t.Fatalf("SelectionForProfile(%s) error = %v", profile, err)
		}
		sel, err := model.Select(reg, cfg)
		if err != nil {
			t.Fatalf("Select(%s) error = %v", profile, err)
		}
		return sel
	}
	wsi := selectProfile(overrides.ProfileWSI)
	game := selectProfile(overrides.ProfileGame)

	for _, want := range wsi.Commands {
		got := game.CommandByName(want.Name)
		if got == nil {
			t.Errorf("game profile missing WSI command %s", want.Name)
		} else if got.Optional != want.Optional || got.Dispatch != want.Dispatch {
			t.Errorf("game command %s optional = %t, dispatch = %s; WSI has %t, %s",
				want.Name, got.Optional, got.Dispatch, want.Optional, want.Dispatch)
		}
	}
	for _, want := range wsi.Types {
		if game.TypeByName(want.Name) == nil {
			t.Errorf("game profile missing WSI type %s", want.Name)
		}
	}
	for _, want := range wsi.Extensions {
		if game.ExtensionByName(want.Name) == nil {
			t.Errorf("game profile missing WSI extension %s", want.Name)
		}
	}
	for _, cmd := range game.Commands {
		if wsi.CommandByName(cmd.Name) == nil && !cmd.Optional {
			t.Errorf("new game command %s optional = false", cmd.Name)
		}
	}

	for _, name := range []string{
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
	} {
		if game.CommandByName(name) == nil {
			t.Errorf("game profile missing command %s", name)
		}
	}
	for _, name := range []string{
		"VK_KHR_deferred_host_operations",
		"VK_KHR_acceleration_structure",
		"VK_KHR_ray_query",
	} {
		if game.ExtensionByName(name) == nil {
			t.Errorf("game profile missing extension %s", name)
		}
	}
	for _, name := range []string{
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
	} {
		if game.TypeByName(name) == nil {
			t.Errorf("game profile missing type %s", name)
		}
	}
}

func TestCompleteProfileSelectsPinnedRegistryCommandCoverageAsOptionalExpansion(t *testing.T) {
	reg := parsePinnedRegistry(t)
	cfg, err := overrides.SelectionForProfile(reg, overrides.ProfileComplete)
	if err != nil {
		t.Fatalf("SelectionForProfile(complete) error = %v", err)
	}
	sel, err := model.Select(reg, cfg)
	if err != nil {
		t.Fatalf("Select(complete) error = %v", err)
	}

	if got, wantAtLeast := len(sel.Commands), 850; got < wantAtLeast {
		t.Fatalf("complete profile selected %d commands, want at least %d", got, wantAtLeast)
	}
	for _, name := range []string{
		"vkCreateSwapchainKHR",
		"vkQueuePresentKHR",
		"vkCreateRenderPass",
		"vkCreateFramebuffer",
		"vkCreatePipelineCache",
		"vkCreateComputePipelines",
		"vkCmdSetViewport",
		"vkCreateQueryPool",
	} {
		cmd := sel.CommandByName(name)
		if cmd == nil {
			t.Fatalf("complete profile missing command %s", name)
		}
		if !cmd.Optional {
			t.Fatalf("complete expansion command %s optional = false", name)
		}
	}

	for _, name := range []string{"vkCreateInstance", "vkDestroyInstance", "vkCreateDevice", "vkDestroyDevice", "vkCmdCopyBufferToImage", "vkCmdCopyImageToBuffer"} {
		cmd := sel.CommandByName(name)
		if cmd == nil {
			t.Fatalf("complete profile missing required renderer command %s", name)
		}
		if cmd.Optional {
			t.Fatalf("required renderer command %s optional = true", name)
		}
	}
}

func parsePinnedRegistry(t *testing.T) *model.Registry {
	t.Helper()
	reg, err := parser.ParseFile(filepath.Join("..", "..", "..", "..", "registry", "vk.xml"))
	if err != nil {
		t.Fatalf("ParseFile() error = %v", err)
	}
	return reg
}
