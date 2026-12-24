package vulkan

import "testing"

// The expected words are what GCC produces for a {24, 8} bitfield pair.
func TestPackBits24_8(t *testing.T) {
	for _, tc := range []struct {
		low24, high8, want uint32
	}{
		{0x123456, 0xAB, 0xAB123456},
		{0x654321, 0x0C, 0x0C654321},
		{0xFF123456, 0xAB, 0xAB123456}, // bits above 24 are dropped
	} {
		if got := PackBits24_8(tc.low24, tc.high8); got != tc.want {
			t.Errorf("PackBits24_8(%#x, %#x) = %#x, want %#x", tc.low24, tc.high8, got, tc.want)
		}
	}
}
