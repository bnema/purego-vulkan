package loader

import (
	"syscall"
	"unsafe"
)

// loadLibrarySearchSystem32 is LOAD_LIBRARY_SEARCH_SYSTEM32.
const loadLibrarySearchSystem32 = 0x00000800

var procLoadLibraryExW = syscall.NewLazyDLL("kernel32.dll").NewProc("LoadLibraryExW")

// Windows has no open mode; the value passed to PuregoOpen is ignored.
const defaultOpenMode = 0

// PuregoOpen opens a DLL with LoadLibrary.
func PuregoOpen(path string, _ int) (uintptr, error) {
	handle, err := syscall.LoadLibrary(path)
	return uintptr(handle), err
}

// OpenSystem32 opens a DLL from the System32 directory only, so that a file of
// the same name beside the executable or in the working directory is not loaded.
func OpenSystem32(name string, _ int) (uintptr, error) {
	namePtr, err := syscall.UTF16PtrFromString(name)
	if err != nil {
		return 0, err
	}
	handle, _, err := procLoadLibraryExW.Call(uintptr(unsafe.Pointer(namePtr)), 0, loadLibrarySearchSystem32)
	if handle == 0 {
		return 0, err
	}
	return handle, nil
}

// PuregoLookup resolves a DLL symbol with GetProcAddress.
func PuregoLookup(handle uintptr, symbol string) (uintptr, error) {
	return syscall.GetProcAddress(syscall.Handle(handle), symbol)
}

// PuregoClose closes a DLL with FreeLibrary.
func PuregoClose(handle uintptr) error {
	return syscall.FreeLibrary(syscall.Handle(handle))
}
