package vulkan

import (
	"slices"
	"testing"
)

func TestVulkanLoaderCandidates(t *testing.T) {
	tests := []struct {
		name     string
		explicit string
		want     []string
	}{
		{
			name: "defaults",
			want: []string{"vulkan-1.dll"},
		},
		{
			name:     "explicit path first",
			explicit: `C:\custom\vulkan-1.dll`,
			want:     []string{`C:\custom\vulkan-1.dll`, "vulkan-1.dll"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// VULKAN_SDK does not change the Windows candidates.
			t.Setenv("VULKAN_SDK", `C:\sdk`)
			if got := vulkanLoaderCandidates(tt.explicit); !slices.Equal(got, tt.want) {
				t.Fatalf("vulkanLoaderCandidates(%q) = %#v, want %#v", tt.explicit, got, tt.want)
			}
		})
	}
}
