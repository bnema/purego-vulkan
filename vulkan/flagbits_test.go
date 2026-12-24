package vulkan

import "testing"

// 64-bit flag bits have the width of their Flags2 type and hold bits above 31.
func TestFlagBits2Are64Bit(t *testing.T) {
	stage := PipelineStageFlagBits2(PipelineStage2CopyBit)
	if got := PipelineStageFlags2(stage); got != 1<<32 {
		t.Errorf("PipelineStage2CopyBit = %#x, want %#x", got, uint64(1)<<32)
	}
	access := AccessFlagBits2(Access2ShaderSampledReadBit)
	if got := AccessFlags2(access); got != 1<<32 {
		t.Errorf("Access2ShaderSampledReadBit = %#x, want %#x", got, uint64(1)<<32)
	}
	feature := FormatFeatureFlagBits2(FormatFeature2StorageReadWithoutFormatBit)
	if got := FormatFeatureFlags2(feature); got != 1<<31 {
		t.Errorf("FormatFeature2StorageReadWithoutFormatBit = %#x, want %#x", got, uint64(1)<<31)
	}
}
