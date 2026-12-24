//go:build !windows

package vulkan

import (
	"os"
	"path/filepath"
)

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
