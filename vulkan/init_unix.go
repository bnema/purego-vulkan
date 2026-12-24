//go:build !windows

package vulkan

import (
	"os"
	"path/filepath"

	internalloader "bnema.dev/purego-vulkan/internal/loader"
)

// loaderOpenFunc opens every candidate, explicit or not, the same way.
func loaderOpenFunc(string) internalloader.OpenFunc {
	return internalloader.PuregoOpen
}

func defaultLoaderCandidates() []string {
	var candidates []string
	if sdk := os.Getenv("VULKAN_SDK"); sdk != "" {
		candidates = append(candidates,
			filepath.Join(sdk, "lib", "libvulkan.so.1"),
			filepath.Join(sdk, "lib", "libvulkan.so"),
		)
	}
	return append(candidates, "libvulkan.so.1", "libvulkan.so")
}
