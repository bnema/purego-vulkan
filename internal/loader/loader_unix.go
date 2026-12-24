//go:build !windows

package loader

import "bnema.dev/purego"

const defaultOpenMode = purego.RTLD_NOW | purego.RTLD_GLOBAL

// PuregoOpen opens a shared library through bnema.dev/purego.
func PuregoOpen(path string, mode int) (uintptr, error) {
	return purego.Dlopen(path, mode)
}

// PuregoLookup resolves a shared library symbol through bnema.dev/purego.
func PuregoLookup(handle uintptr, symbol string) (uintptr, error) {
	return purego.Dlsym(handle, symbol)
}

// PuregoClose closes a shared library through bnema.dev/purego.
func PuregoClose(handle uintptr) error {
	return purego.Dlclose(handle)
}
