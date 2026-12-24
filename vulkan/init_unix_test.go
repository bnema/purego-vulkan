//go:build !windows

package vulkan

import (
	"slices"
	"testing"
)

func TestVulkanLoaderCandidates(t *testing.T) {
	tests := []struct {
		name     string
		sdk      string
		explicit string
		want     []string
	}{
		{
			name: "defaults",
			want: []string{"libvulkan.so.1", "libvulkan.so"},
		},
		{
			name:     "explicit path first",
			explicit: "/custom/libvulkan.so.1",
			want:     []string{"/custom/libvulkan.so.1", "libvulkan.so.1", "libvulkan.so"},
		},
		{
			name: "SDK before system",
			sdk:  "/sdk",
			want: []string{"/sdk/lib/libvulkan.so.1", "/sdk/lib/libvulkan.so", "libvulkan.so.1", "libvulkan.so"},
		},
		{
			name:     "explicit path before SDK",
			sdk:      "/sdk",
			explicit: "/custom/libvulkan.so.1",
			want:     []string{"/custom/libvulkan.so.1", "/sdk/lib/libvulkan.so.1", "/sdk/lib/libvulkan.so", "libvulkan.so.1", "libvulkan.so"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("VULKAN_SDK", tt.sdk)
			if got := vulkanLoaderCandidates(tt.explicit); !slices.Equal(got, tt.want) {
				t.Fatalf("vulkanLoaderCandidates(%q) = %#v, want %#v", tt.explicit, got, tt.want)
			}
		})
	}
}
