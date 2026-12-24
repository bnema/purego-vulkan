# purego-vulkan

Linux-first Vulkan bindings for Go without cgo, also loading on Windows.

`purego-vulkan` loads the system Vulkan loader (`libvulkan.so.1`, or `vulkan-1.dll` on Windows) without cgo and generates its raw Vulkan API surface from the pinned Khronos registry at `registry/vk.xml`.

The package is intentionally low-level. It exposes Vulkan ABI types, constants, command signatures, result helpers, and explicit global/instance/device dispatch tables for compositor, game and renderer code that owns its rendering architecture.

## Status

Only 64-bit targets are supported; the package does not compile for 32-bit ones.

Early v0.x implementation. The committed generated package uses the `game` coverage profile (213 commands). It covers buffer uploads and copies, graphics and compute pipelines, direct and indirect draws, dynamic state, dynamic rendering, timestamps, pipeline cache, buffer device addresses, acceleration structures, ray queries, Linux surface/swapchain bindings, and image readback. Enum values cover Vulkan 1.0 to 1.3 and the selected extensions.

Windows loading is checked under Wine, not on real Windows, and there is no Win32 surface binding: create the surface with a windowing library such as SDL3. Ray tracing pipelines, macOS, high-level rendering helpers, swapchain management policy, and scene abstractions are out of scope.

## Usage

```go
if err := vulkan.Init(); err != nil {
    return err
}

gd := vulkan.Global()
var version uint32
if gd.HasEnumerateInstanceVersion() {
    if err := vulkan.Check(gd.EnumerateInstanceVersion(&version)); err != nil {
        return err
    }
    fmt.Println(vulkan.FormatVersion(version))
}
```

Use `LoadInstanceDispatch(instance)` and `LoadDeviceDispatch(instanceDispatch, device)` after creating Vulkan handles. Dispatch commands are pointer-receiver methods; use `HasX()` (for example, `dd.HasGetMemoryFdKHR()`) before invoking optional commands, core or extension: one that did not resolve is nil, `HasX()` returns false, and calling it panics. Package-level `VkXxx` function variables remain available for compatibility.

Every command that `game` adds to `wsi` is optional, including core ones such as `vkCmdCopyBuffer`: loading succeeds without it. A driver without ray tracing still loads.

`HasX()` only says that the symbol resolved. Also check that the device supports the extension or feature the command belongs to, and enable it.

Consecutive C bitfields sharing a 32-bit word are one `uint32` field, the first bitfield in the low bits. `PackBits24_8` builds the 24/8 pairs:

```go
instance.InstanceCustomIndexAndMask = vulkan.PackBits24_8(customIndex, mask)
```

Run the smoke example on a Vulkan-capable machine:

```sh
go run ./examples/enumerate
```

The example prints the loader version, compositor-critical extension availability, and physical device names. On Windows the loader is `vulkan-1.dll`; The default name is loaded from System32 only; `WithLibraryPath` names another library, which is tried first with the usual DLL search.

## Development

Stable commands:

```sh
make generate
make test
make check
```

`make check` runs generation, tests, and `git diff --exit-code` to ensure generated files are fresh.

Optional hardware probes on real GPUs: DMA-BUF image and timeline semaphore FD export, and compute and ray queries on a discrete GPU.

```sh
PUREGO_VULKAN_HW_PROBE=1 PUREGO_VULKAN_REQUIRE_POSITIVE=1 go test ./integration -v -count=1
```

Without `PUREGO_VULKAN_REQUIRE_POSITIVE=1`, a machine with no capable device skips with `UNSUPPORTED`. To check a probe with the validation layer, add `VK_INSTANCE_LAYERS=VK_LAYER_KHRONOS_validation` and `VK_LAYER_VALIDATE_SYNC=1`, then read the output: validation errors do not fail the test.

The development target is raw Vulkan binding coverage, not framework code. Keep upload orchestration, swapchain ownership, pipeline policy, render-target ownership, and command-buffer recording in the consumer; this module supplies the low-level Vulkan commands and structs needed for CPU-visible staging/upload buffers, buffer/image copies, graphics and compute pipelines, draw calls, dynamic rendering, ray queries, and Linux WSI.

Coverage profiles:

```sh
go run ./cmd/vulkangen --profile renderer  # renderer-only subset
go run ./cmd/vulkangen --profile wsi       # renderer plus Linux WSI and readback
go run ./cmd/vulkangen --profile game      # default committed profile, extends wsi
go run ./cmd/vulkangen --profile complete  # broad pinned-registry audit profile
```

See `docs/binding-coverage.md` for current registry coverage counts and intentional exclusions.

## Generated files

Generated files are committed. To update them, modify `cmd/vulkangen`, `registry/vk.xml`, or overrides, then run:

```sh
go generate ./...
go test ./...
git diff --exit-code
```

## Consumer integration

```sh
go get bnema.dev/purego-vulkan@latest
```

To work on the bindings and a consumer together, use a Go workspace (`go work init . ../purego-vulkan`) instead of a `replace` directive. Rendering policy, image import and presentation belong in the consumer; do not copy generated files into it.

See `docs/design-notes.md` for dispatch design, selected extensions, exclusions, and the consumer handoff checklist.
