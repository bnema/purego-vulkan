package model_test

import (
	"slices"
	"testing"

	"bnema.dev/purego-vulkan/cmd/vulkangen/internal/model"
)

// Aliases are collected from a map; their order must not leak into the output.
func TestSelectOrdersAliasConstantsDeterministically(t *testing.T) {
	enums := []model.EnumDecl{{Name: "VK_KIND_BASE", Value: "1"}}
	want := []string{"VK_KIND_BASE"}
	for _, suffix := range []string{"A", "B", "C", "D", "E", "F"} {
		enums = append(enums, model.EnumDecl{Name: "VK_KIND_ALIAS_" + suffix, Alias: "VK_KIND_BASE"})
		want = append(want, "VK_KIND_ALIAS_"+suffix)
	}
	reg := &model.Registry{
		Types:    []model.TypeDecl{{Name: "VkThing", Category: "struct", Members: []model.MemberDecl{{Name: "sType", Type: "uint32_t", Values: "VK_KIND_BASE"}}}},
		Features: []model.FeatureDecl{{Name: "VK_VERSION_1_0", Requires: []model.RequireDecl{{Enums: enums}}}},
	}
	for range 20 {
		sel, err := model.Select(reg, model.SelectionConfig{RootTypes: []string{"VkThing"}})
		if err != nil {
			t.Fatalf("Select() error = %v", err)
		}
		var got []string
		for _, c := range sel.Constants {
			got = append(got, c.Name)
		}
		if !slices.Equal(got, want) {
			t.Fatalf("constants = %q, want %q", got, want)
		}
	}
}
