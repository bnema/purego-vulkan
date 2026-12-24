# Vulkan binding coverage

`cmd/vulkangen` reads the pinned Khronos registry at `registry/vk.xml` and supports four named coverage profiles:

| Profile | Intended use | Commands | Types | Constants | Extensions |
| --- | --- | ---: | ---: | ---: | ---: |
| `renderer` | Low-level offscreen/compositor renderer subset | 123 | 390 | 1196 | 19 |
| `wsi` | Renderer subset plus Linux surface/swapchain and image readback | 151 | 448 | 1265 | 25 |
| `game` | Default generated package: `wsi` plus compute, indirect draws, timing and ray queries | 213 | 516 | 1358 | 28 |
| `complete` | Audit / broad command generation for the pinned registry | 857 | 1080 | 2040 | 0 |

The counts are those of the generator's selection. `renderer`, `wsi` and `game` include enum values up to Vulkan 1.3 plus those of their extensions; `complete` includes every core version.

The pinned registry currently contains 864 command declarations. The complete profile selects 857 unique Vulkan command names after duplicate Vulkan/Vulkan SC registry variants are normalized away.

## Default profile

Committed generated files use the `game` profile, a superset of `wsi`.

`wsi` includes:

- the renderer command set from `renderer`;
- required core memory-property queries (`vkGetPhysicalDeviceMemoryProperties` and `vkGetPhysicalDeviceMemoryProperties2`);
- required core `vkCmdPipelineBarrier` coverage plus optional synchronization2 extension commands;
- `vkCmdCopyImage` and `VkImageCopy` for same-format image transfers without blit feature requirements;
- `vkCmdCopyImageToBuffer` for image readback from offscreen examples;
- `VK_KHR_surface` and `VK_KHR_swapchain`;
- Linux WSI platform extensions: `VK_KHR_wayland_surface`, `VK_KHR_xcb_surface`, and `VK_KHR_xlib_surface`.

`game` adds:

- extensions `VK_KHR_deferred_host_operations`, `VK_KHR_acceleration_structure` and `VK_KHR_ray_query`;
- buffer copy, fill and update;
- dynamic viewport, scissor, culling, topology, depth test and depth bias state;
- compute pipelines, dispatch and indirect draws;
- pipeline cache, query pools and timestamps;
- buffer device addresses, buffer memory requirements and binding, format properties and features;
- command and descriptor pool reset, descriptor set freeing and fence status;
- the Vulkan 1.1 to 1.3 feature structs and the structs these uses need.

All the commands `game` adds are optional.

WSI, other extension commands and the core commands `game` adds are loaded as optional dispatch methods because availability depends on the Vulkan version, enabled instance/device extensions and driver support. Check `HasX()` before invoking an optional method (for example `deviceDispatch.HasGetMemoryFdKHR()`), and check and enable the extension or feature too: `HasX()` only says that the symbol resolved, and calling a missing command panics. Core renderer commands remain required for the corresponding dispatch loader. Integer-class methods use fixed-arity purego syscalls; float-parameter methods use RegisterFunc.

## Complete profile

Use the complete profile when auditing command coverage against the registry or when a consumer needs command declarations beyond the default surface:

```sh
go run ./cmd/vulkangen --registry ./registry/vk.xml --out . --profile complete
```

The complete profile marks commands outside the renderer baseline optional so `LoadInstanceDispatch` and `LoadDeviceDispatch` do not require every extension command to resolve on a given system. It selects all command signatures and their type/constant closure, but it does not emit every extension metadata constant because several registry extension aliases collapse to duplicate Go names in a single package. Extension metadata for the committed surface is emitted by the default `game` profile.

## Intentionally unsupported

The package remains low-level Vulkan bindings only. It does not provide swapchain ownership, renderer framework code, render-pass builders, descriptor allocators, ray tracing pipelines, Win32 surfaces, scene abstractions, debug callback helpers, or platform window integration. Consumers create native windows and pass platform handles into the generated Vulkan structs explicitly.
