package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"bnema.dev/purego-vulkan/cmd/vulkangen/internal/overrides"
)

func TestGenerationProfilesEmitCompilablePackages(t *testing.T) {
	tests := []struct {
		name    string
		profile string
	}{
		{name: "empty-selects-renderer", profile: ""},
		{name: string(overrides.ProfileRenderer), profile: string(overrides.ProfileRenderer)},
		{name: string(overrides.ProfileWSI), profile: string(overrides.ProfileWSI)},
		{name: string(overrides.ProfileGame), profile: string(overrides.ProfileGame)},
		{name: string(overrides.ProfileComplete), profile: string(overrides.ProfileComplete)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			outDir := t.TempDir()
			if err := run(config{
				registryPath: filepath.Join("..", "..", "registry", "vk.xml"),
				outDir:       outDir,
				profile:      tt.profile,
			}); err != nil {
				t.Fatalf("run(%s) error = %v", tt.name, err)
			}
			writeGeneratedCompileHarness(t, outDir)
			tidy := exec.Command("go", "mod", "tidy")
			tidy.Dir = outDir
			if out, err := tidy.CombinedOutput(); err != nil {
				t.Fatalf("tidy generated module: %v: %s", err, out)
			}
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
			defer cancel()
			cmd := exec.CommandContext(ctx, "go", "test", "./...")
			cmd.Dir = outDir
			out, err := cmd.CombinedOutput()
			if err != nil {
				t.Fatalf("generated %s profile did not compile: %v\n%s", tt.name, err, out)
			}
		})
	}
}

// Map iteration order must not reach the output. Ten runs make an unordered pair
// of entries very unlikely to come out the same way every time.
func TestGenerationIsDeterministic(t *testing.T) {
	generate := func() map[string]string {
		outDir := t.TempDir()
		if err := run(config{
			registryPath: filepath.Join("..", "..", "registry", "vk.xml"),
			outDir:       outDir,
			profile:      string(overrides.ProfileGame),
		}); err != nil {
			t.Fatalf("run(game) error = %v", err)
		}
		files := map[string]string{}
		for _, pattern := range []string{"vulkan/*_gen.go", "internal/capi/*_gen.go"} {
			paths, err := filepath.Glob(filepath.Join(outDir, pattern))
			if err != nil {
				t.Fatal(err)
			}
			for _, path := range paths {
				data, err := os.ReadFile(path)
				if err != nil {
					t.Fatal(err)
				}
				name, err := filepath.Rel(outDir, path)
				if err != nil {
					t.Fatal(err)
				}
				files[name] = string(data)
			}
		}
		if len(files) == 0 {
			t.Fatal("no generated files")
		}
		return files
	}
	first := generate()
	for range 9 {
		for name, content := range generate() {
			if content != first[name] {
				t.Fatalf("%s differs between runs", name)
			}
		}
	}
}

func writeGeneratedCompileHarness(t *testing.T, outDir string) {
	t.Helper()
	cmd := exec.Command("go", "mod", "edit", "-json")
	cmd.Dir = filepath.Join("..", "..")
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("read repository go.mod: %v", err)
	}
	var mod struct {
		Go      string
		Require []struct{ Path, Version string }
	}
	if err := json.Unmarshal(out, &mod); err != nil {
		t.Fatalf("parse repository go.mod: %v", err)
	}
	var version string
	for _, req := range mod.Require {
		if req.Path == "bnema.dev/purego" {
			version = req.Version
		}
	}
	if version == "" {
		t.Fatal("repository go.mod has no bnema.dev/purego requirement")
	}
	contents := fmt.Sprintf("module generatedprofile\n\ngo %s\n\nrequire bnema.dev/purego %s\n", mod.Go, version)
	if err := os.WriteFile(filepath.Join(outDir, "go.mod"), []byte(contents), 0o644); err != nil {
		t.Fatalf("write generated go.mod: %v", err)
	}
	registerPath := filepath.Join(outDir, "internal", "capi", "register.go")
	if err := os.MkdirAll(filepath.Dir(registerPath), 0o750); err != nil {
		t.Fatalf("create capi dir: %v", err)
	}
	if err := os.WriteFile(registerPath, []byte("package capi\n\nfunc RegisterFunc(any, uintptr) {}\n"), 0o644); err != nil {
		t.Fatalf("write capi register stub: %v", err)
	}
}
