package loader

import "syscall"

// Windows has no open mode; the value passed to PuregoOpen is ignored.
const defaultOpenMode = 0

// PuregoOpen opens a DLL with LoadLibrary.
func PuregoOpen(path string, _ int) (uintptr, error) {
	handle, err := syscall.LoadLibrary(path)
	return uintptr(handle), err
}

// PuregoLookup resolves a DLL symbol with GetProcAddress.
func PuregoLookup(handle uintptr, symbol string) (uintptr, error) {
	return syscall.GetProcAddress(syscall.Handle(handle), symbol)
}

// PuregoClose closes a DLL with FreeLibrary.
func PuregoClose(handle uintptr) error {
	return syscall.FreeLibrary(syscall.Handle(handle))
}
