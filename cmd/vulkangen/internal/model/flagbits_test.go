package model_test

import (
	"testing"

	"bnema.dev/purego-vulkan/cmd/vulkangen/internal/model"
)

func TestSelectSizesFlagBitsByEnumBitWidth(t *testing.T) {
	reg := &model.Registry{
		Types: []model.TypeDecl{
			{Name: "VkWideFlagBits2", Category: "enum"},
			{Name: "VkWideFlagBits2KHR", Category: "enum", Alias: "VkWideFlagBits2"},
			{Name: "VkNarrowFlagBits", Category: "enum"},
		},
		EnumGroups: []model.EnumGroup{
			{Name: "VkWideFlagBits2", Type: "bitmask", BitWidth: "64"},
			{Name: "VkNarrowFlagBits", Type: "bitmask"},
		},
	}
	sel, err := model.Select(reg, model.SelectionConfig{RootTypes: []string{"VkWideFlagBits2", "VkWideFlagBits2KHR", "VkNarrowFlagBits"}})
	if err != nil {
		t.Fatalf("Select() error = %v", err)
	}
	for name, want := range map[string]string{"VkWideFlagBits2": "uint64", "VkWideFlagBits2KHR": "uint64", "VkNarrowFlagBits": "int32"} {
		if got := sel.TypeByName(name).GoType; got != want {
			t.Errorf("%s Go type = %s, want %s", name, got, want)
		}
	}
}
