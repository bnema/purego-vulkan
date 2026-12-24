package vulkan

import internalloader "bnema.dev/purego-vulkan/internal/loader"

// loaderOpenFunc opens the explicit path with the usual DLL search, and the
// default name from System32 only.
func loaderOpenFunc(explicit string) internalloader.OpenFunc {
	return func(path string, mode int) (uintptr, error) {
		if path == explicit {
			return internalloader.PuregoOpen(path, mode)
		}
		return internalloader.OpenSystem32(path, mode)
	}
}

func defaultLoaderCandidates() []string {
	return []string{"vulkan-1.dll"}
}
