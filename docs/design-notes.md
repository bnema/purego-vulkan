# Design notes

`purego-vulkan` is a Linux-first, no-cgo Vulkan binding for Go that also loads on Windows. It exposes a low-level raw surface generated from `registry/vk.xml` plus a small handwritten runtime layer for loader initialization, result helpers, and explicit dispatch loading.

## Supported targets

Only 64-bit targets are supported. Non-dispatchable handles and `DeviceSize` are 64-bit and are passed to C through `uintptr`, which would truncate them on a 32-bit target, so the package does not compile there.

## Loader and dispatch design

`vulkan.Init` opens the loader, resolves `vkGetInstanceProcAddr`, registers it, and loads global commands. Outside Windows it uses `dlopen`/`dlsym` through `bnema.dev/purego` and tries the `VULKAN_SDK` libraries, then `libvulkan.so.1` and `libvulkan.so`. On Windows it uses `LoadLibrary`/`GetProcAddress` from `syscall` and tries `vulkan-1.dll` from System32 only (`LoadLibraryExW` with `LOAD_LIBRARY_SEARCH_SYSTEM32`), so a file of that name beside the executable is not loaded; this is checked under Wine, not on real Windows. A `WithLibraryPath` path comes first on both, and on Windows uses the usual DLL search. Failed initialization is retryable, so callers can supply `vulkan.WithLibraryPath` after a default lookup failure.

Vulkan commands are loaded through Vulkan dispatch rather than as a flat `dlsym` table:

- global commands are available through `vulkan.Global()` after `vulkan.Init()`;
- instance commands are loaded with `vulkan.LoadInstanceDispatch(instance)`;
- device commands are loaded with `vulkan.LoadDeviceDispatch(instanceDispatch, device)`.

Required commands return descriptive errors when missing. Optional commands, core ones as well as extension ones, remain nil when the loader or driver does not expose them, and calling one panics. `HasX()` only says that the symbol resolved: callers must also check that the extension or feature is supported, and enable it. The dispatch loaders serialize and clear their package-level purego registration staging before each load so optional symbols cannot leak between devices or instances.

## Generated profiles

The generator reads the pinned Khronos registry at `registry/vk.xml` and emits one of four profiles:

- `renderer`: the original low-level compositor renderer subset;
- `wsi`: adds Linux WSI/swapchain commands and image readback;
- `game`: the default committed profile, extending `wsi`, so one package serves compositors and games;
- `complete`: a broad pinned-registry profile for audit and consumers that need commands outside the default package.

See `docs/binding-coverage.md` for current command/type/constant/extension counts.

The `wsi` profile includes:

- core instance and device enumeration;
- CPU-visible buffer upload primitives (`vkMapMemory`, `vkUnmapMemory`, memory binding, buffers, and barriers);
- buffer/image transfer commands (`vkCmdCopyBufferToImage`, `vkCmdCopyImageToBuffer`, and image layout/access structures);
- required memory-property queries for allocation decisions (`vkGetPhysicalDeviceMemoryProperties` and `vkGetPhysicalDeviceMemoryProperties2`);
- required classic `vkCmdPipelineBarrier` support as the Vulkan 1.0 synchronization fallback, with synchronization2 extension commands exposed when present;
- command buffer, fence, semaphore, image, memory, descriptor, sampler, shader module, pipeline-layout, graphics-pipeline creation, and pipeline destruction setup;
- draw command recording (`vkCmdBindPipeline`, descriptor/vertex/index binding, `vkCmdDraw`, and `vkCmdDrawIndexed`);
- dynamic rendering commands and structures for render-target setup without generated render-pass builders;
- external memory fd / DMA-BUF support;
- external semaphore fd support;
- DRM format modifier and physical-device DRM property structures;
- synchronization2 command and structure support where present;
- Linux WSI and presentation bindings for `VK_KHR_surface`, `VK_KHR_swapchain`, `VK_KHR_wayland_surface`, `VK_KHR_xcb_surface`, and `VK_KHR_xlib_surface`.

The selected extension set includes:

- `VK_KHR_surface`
- `VK_KHR_swapchain`
- `VK_KHR_wayland_surface`
- `VK_KHR_xcb_surface`
- `VK_KHR_xlib_surface`
- `VK_KHR_dynamic_rendering`
- `VK_KHR_get_physical_device_properties2`
- `VK_KHR_bind_memory2`
- `VK_KHR_get_memory_requirements2`
- `VK_KHR_external_memory`
- `VK_KHR_external_memory_fd`
- `VK_EXT_external_memory_dma_buf`
- `VK_EXT_image_drm_format_modifier`
- `VK_EXT_physical_device_drm`
- `VK_KHR_external_semaphore`
- `VK_KHR_external_semaphore_capabilities`
- `VK_KHR_external_semaphore_fd`
- `VK_KHR_synchronization2`
- `VK_EXT_queue_family_foreign`
- `VK_KHR_dedicated_allocation`
- `VK_KHR_external_memory_capabilities`
- `VK_KHR_timeline_semaphore`
- `VK_EXT_debug_utils`
- `VK_EXT_global_priority`
- `VK_KHR_global_priority`

`game` adds compute, indirect draw, dynamic state, query, pipeline cache and buffer address commands, and the `VK_KHR_deferred_host_operations`, `VK_KHR_acceleration_structure` and `VK_KHR_ray_query` extensions. All its added commands are optional, and a driver lacking them still loads: callers check `HasX()`, and also check and enable the extension or feature, since `HasX()` only says that the symbol resolved. Calling a missing command panics.

The generator emits, for the types it declares, the enum values of the targeted core versions (up to Vulkan 1.3 for `renderer`, `wsi` and `game`) and of the selected extensions. Its output is deterministic.

Consecutive C bitfields sharing a 32-bit word are emitted as one `uint32` named by joining them with `And`, which keeps the C layout. `PackBits24_8` builds the 24/8 pairs, such as those of `AccelerationStructureInstanceKHR`.

The generator resolves aliases, feature constants, extension offset constants, guarded extension requirements, and core/KHR promoted command fallbacks for the selected subset. Generated files are committed and checked for freshness by `go generate ./...` plus `git diff --exit-code`.

## Unions and Go memory

Unions such as `AccelerationStructureGeometryDataKHR` and `DeviceOrHostAddressKHR` are `uint64` arrays. The garbage collector does not see a pointer stored in one, such as a `Next` chain or a host address: pin every Go object referenced there with `runtime.Pinner`, and unpin it only once C is done with it.

## Renderer surface and render-target choice

This section describes the `renderer` subset.

The selected renderer surface is deliberately close to Vulkan: consumers receive generated handle types, create-info structs, constants, result values, and dispatch-table function fields. That is enough for a compositor renderer to allocate host-visible staging buffers, copy pixels into images, create and destroy graphics pipelines, bind descriptors/buffers/pipelines, issue draw calls, and begin/end dynamic rendering.

Render targets should use dynamic rendering (`vkCmdBeginRendering` / `vkCmdEndRendering`, or the `KHR` aliases when that is the exposed path) instead of requiring classic render-pass/framebuffer objects in this binding milestone. Dynamic rendering fits imported images and compositor-owned render-target decisions better: the consumer can choose color/depth attachments at command-record time, while this package only exposes the raw structures and commands. `LoadDeviceDispatch` requires either the core dynamic-rendering symbols or their `KHR` aliases and returns an error when neither path is exposed, so consumers should filter devices by Vulkan version/extension support before creating renderer devices.

## v0.x exclusions

This package intentionally avoids high-level Vulkan ownership abstractions. It provides raw surface/swapchain bindings but does not provide swapchain management, render-pass builders, framebuffer builders, descriptor allocators, pipeline-cache policy, ray tracing pipelines, scene graphs, callback-heavy debug messenger surfaces, upload managers, render-graph abstractions, native window creation, or compositor-specific import policy. Those belong in consumer packages that can make product-specific trade-offs.

Classic render-pass/framebuffer commands and pipeline-cache commands are not part of the `renderer` target unless already needed as parameter types (for example, `PipelineCache` as a nullable handle passed to `vkCreateGraphicsPipelines`). Prefer `VK_NULL_HANDLE` / zero pipeline cache and dynamic rendering for the compositor path.

## Consumer integration checklist

- Depend on a tagged version; use a Go workspace (`go work`) to develop the bindings and a consumer together.
- Keep Vulkan binding code inside `purego-vulkan`.
- Keep rendering, import policy, and presentation in the consumer.
- Do not copy generated files into the consumer.
- Upload handoff: consumer chooses memory types, staging-buffer lifetime, flush/invalidate policy, and barriers; this package supplies buffer, memory-map, bind, copy, and synchronization command bindings.
- Pipeline handoff: consumer owns shader modules, pipeline layouts, descriptor layouts, graphics-pipeline create-info assembly, and destruction ordering; this package supplies the raw create/destroy commands and structs.
- Draw handoff: consumer records command buffers, binds pipelines/descriptors/vertex/index buffers, and issues draw calls through the device dispatch table.
- Render-target handoff: consumer imports or creates images, selects layouts/load-store ops/attachment formats, enables core/KHR dynamic rendering, and treats `LoadDeviceDispatch` failure as a device-capability rejection when dynamic-rendering symbols are unavailable.
- Run `make check` in this repository before tagging a release for consumers.

The `examples/enumerate` program is the smoke test for consumers: it initializes Vulkan, prints loader version, reports compositor-critical extension availability, creates an instance, and lists physical devices.
