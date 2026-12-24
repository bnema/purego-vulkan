package vulkan

import "unsafe"

// Only 64-bit targets are supported: non-dispatchable handles and DeviceSize
// are 64-bit and are passed to C through uintptr, which would truncate them.
// This constant is negative, and so fails to compile, on a 32-bit target.
const _ = unsafe.Sizeof(uintptr(0)) - 8
