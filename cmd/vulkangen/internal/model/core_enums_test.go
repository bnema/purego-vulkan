package model_test

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"bnema.dev/purego-vulkan/cmd/vulkangen/internal/model"
	"bnema.dev/purego-vulkan/cmd/vulkangen/internal/overrides"
	"bnema.dev/purego-vulkan/cmd/vulkangen/internal/parser"
)

const coreEnumRegistry = `<registry>
<types>
	<type category="enum" name="VkColor"/>
	<type category="enum" name="VkUnused"/>
	<type category="enum" name="VkResult"/>
</types>
<enums name="VkColor" type="enum"><enum value="0" name="VK_COLOR_RED"/></enums>
<enums name="VkUnused" type="enum"/>
<enums name="VkResult" type="enum"><enum value="0" name="VK_SUCCESS"/></enums>
<feature api="vulkan" name="VK_INTERNAL_1_0" number="1.0"><require>
	<enum extends="VkColor" value="1" name="VK_COLOR_INTERNAL_1_0"/>
</require></feature>
<feature api="vulkan" name="VK_VERSION_1_0" number="1.0" depends="VK_INTERNAL_1_0"/>
<feature api="vulkan" name="VK_INTERNAL_1_1" number="1.1"><require>
	<enum extends="VkColor" bitpos="17" name="VK_COLOR_BIT_POSITION"/>
	<enum extends="VkColor" offset="2" extnumber="3" name="VK_COLOR_OFFSET"/>
	<enum extends="VkResult" offset="1" extnumber="3" dir="-" name="VK_ERROR_NEGATIVE"/>
	<enum extends="VkColor" name="VK_COLOR_ALIAS" alias="VK_COLOR_BIT_POSITION"/>
	<enum extends="VkColor" name="VK_COLOR_PROMOTED_EXT" alias="VK_COLOR_OFFSET"/>
	<enum extends="VkUnused" value="9" name="VK_UNUSED_VALUE"/>
</require></feature>
<feature api="vulkan" name="VK_INTERNAL_PLUS" number="1.1"><require>
	<enum extends="VkColor" value="11" name="VK_COLOR_PLUS_DEPENDENCY"/>
</require></feature>
<feature api="vulkan" name="VK_VERSION_1_1" number="1.1" depends="VK_VERSION_1_0,VK_INTERNAL_1_1+VK_INTERNAL_PLUS"/>
<feature api="vulkan" name="VK_VERSION_1_2" number="1.2" depends="VK_VERSION_1_1"><require>
	<enum extends="VkColor" value="12" name="VK_COLOR_TOO_NEW"/>
</require></feature>
<feature api="vulkansc" name="VKSC_VERSION_1_0" number="1.0"><require>
	<enum extends="VkColor" value="13" name="VK_COLOR_SAFETY_CRITICAL"/>
</require></feature>
<extensions><extension name="VK_EXT_color" number="3" supported="vulkan"><require>
	<enum extends="VkColor" offset="2" name="VK_COLOR_PROMOTED_EXT"/>
</require></extension></extensions>
</registry>`

func TestSelectAddsCoreEnumValuesOfDeclaredTypes(t *testing.T) {
	path := filepath.Join(t.TempDir(), "vk.xml")
	if err := os.WriteFile(path, []byte(coreEnumRegistry), 0o600); err != nil {
		t.Fatal(err)
	}
	reg, err := parser.ParseFile(path)
	if err != nil {
		t.Fatalf("ParseFile() error = %v", err)
	}
	sel, err := model.Select(reg, model.SelectionConfig{
		RootTypes:    []string{"VkColor", "VkResult"},
		Extensions:   []string{"VK_EXT_color"},
		CoreVersions: []string{"VK_VERSION_1_0", "VK_VERSION_1_1"},
	})
	if err != nil {
		t.Fatalf("Select() error = %v", err)
	}

	got := map[string]string{}
	for _, c := range sel.Constants {
		if _, ok := got[c.Name]; ok {
			t.Errorf("constant %s selected twice", c.Name)
		}
		got[c.Name] = c.Value
		if c.Value == "" {
			got[c.Name] = "bit " + c.Source.Bitpos
		}
	}
	want := map[string]string{
		"VK_SUCCESS":               "0",
		"VK_COLOR_RED":             "0",
		"VK_COLOR_INTERNAL_1_0":    "1",
		"VK_COLOR_PLUS_DEPENDENCY": "11",
		"VK_COLOR_BIT_POSITION":    "bit 17",
		"VK_COLOR_OFFSET":          "1000002002",
		"VK_ERROR_NEGATIVE":        "-1000002001",
		"VK_COLOR_ALIAS":           "bit 17",
		"VK_COLOR_PROMOTED_EXT":    "1000002002",
	}
	for name, value := range want {
		if got[name] != value {
			t.Errorf("%s = %q, want %q", name, got[name], value)
		}
	}
	for name := range got {
		if _, ok := want[name]; !ok {
			t.Errorf("unexpected constant %s", name)
		}
	}
}

func TestSelectReportsUnknownFeatureNames(t *testing.T) {
	reg := &model.Registry{Features: []model.FeatureDecl{{Name: "VK_VERSION_1_0", Depends: "VK_MISSING_AND+VK_MISSING_OR,VK_MISSING_LAST"}}}
	_, err := model.Select(reg, model.SelectionConfig{CoreVersions: []string{"VK_VERSION_1_0", "VK_VERSION_9_9"}})
	if err == nil {
		t.Fatal("Select() error = nil")
	}
	for _, name := range []string{"VK_MISSING_AND", "VK_MISSING_OR", "VK_MISSING_LAST", "VK_VERSION_9_9"} {
		if !strings.Contains(err.Error(), name) {
			t.Errorf("Select() error = %q, want it to name %s", err, name)
		}
	}
}

// Every value the pinned registry gives a declared type, through its enum group,
// a targeted core version or a selected extension, must be selected.
func TestPinnedRegistryProfilesHaveNoMissingEnumValue(t *testing.T) {
	reg, err := parser.ParseFile(filepath.Join("..", "..", "..", "..", "registry", "vk.xml"))
	if err != nil {
		t.Fatalf("ParseFile() error = %v", err)
	}
	for _, profile := range []overrides.Profile{overrides.ProfileRenderer, overrides.ProfileWSI, overrides.ProfileGame, overrides.ProfileComplete} {
		t.Run(string(profile), func(t *testing.T) {
			cfg, err := overrides.SelectionForProfile(reg, profile)
			if err != nil {
				t.Fatal(err)
			}
			sel, err := model.Select(reg, cfg)
			if err != nil {
				t.Fatal(err)
			}
			selected := map[string]bool{}
			for _, c := range sel.Constants {
				selected[c.Name] = true
			}
			check := func(source string, enum model.EnumDecl, extends string) {
				if extends != "" && sel.TypeByName(extends) != nil && !selected[enum.Name] {
					t.Errorf("%s: %s of %s is missing", source, enum.Name, extends)
				}
			}
			for _, group := range reg.EnumGroups {
				for _, enum := range group.Enums {
					check("enum group", enum, group.Name)
				}
			}

			// Dependencies of a core version are versions themselves.
			versions := slices.Clone(cfg.CoreVersions)
			for i := 0; i < len(versions); i++ {
				known := false
				for _, feature := range reg.Features {
					if feature.Name != versions[i] {
						continue
					}
					known = true
					for _, dep := range strings.FieldsFunc(feature.Depends, func(r rune) bool { return strings.ContainsRune(",+()", r) }) {
						if !slices.Contains(versions, dep) {
							versions = append(versions, dep)
						}
					}
				}
				if !known {
					t.Fatalf("unknown feature %s", versions[i])
				}
			}
			for _, feature := range reg.Features {
				if !slices.Contains(versions, feature.Name) {
					continue
				}
				for _, require := range feature.Requires {
					for _, enum := range require.Enums {
						check(feature.Name, enum, enum.Extends)
					}
				}
			}

			enabled := func(name string) bool {
				return slices.Contains(versions, name) || sel.ExtensionByName(name) != nil || strings.Contains(name, "::")
			}
			for _, extension := range sel.Extensions {
				for _, require := range extension.Source.Requires {
					if !dependsSatisfied(require.Depends, enabled) {
						continue
					}
					for _, enum := range require.Enums {
						check(extension.Name, enum, enum.Extends)
					}
				}
			}
		})
	}
}

// dependsSatisfied evaluates a registry dependency expression, in which ","
// means or and "+" means and, without operator precedence.
func dependsSatisfied(expr string, enabled func(string) bool) bool {
	var parse func() bool
	pos := 0
	term := func() bool {
		if expr[pos] == '(' {
			pos++
			value := parse()
			pos++
			return value
		}
		start := pos
		for pos < len(expr) && !strings.ContainsRune(",+()", rune(expr[pos])) {
			pos++
		}
		return enabled(expr[start:pos])
	}
	parse = func() bool {
		value := term()
		for pos < len(expr) && expr[pos] != ')' {
			op := expr[pos]
			pos++
			next := term()
			if op == '+' {
				value = value && next
			} else {
				value = value || next
			}
		}
		return value
	}
	return expr == "" || parse()
}
