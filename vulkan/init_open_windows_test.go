package vulkan

import (
	"os"
	"path/filepath"
	"testing"

	internalloader "bnema.dev/purego-vulkan/internal/loader"
)

// A DLL present only beside the executable stands for a planted vulkan-1.dll.
func TestLoaderOpenFuncSearchesSystem32ForDefaultName(t *testing.T) {
	const name = "purego-vulkan-decoy.dll"
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	dll, err := os.ReadFile(filepath.Join(os.Getenv("SystemRoot"), "System32", "version.dll"))
	if err != nil {
		t.Fatal(err)
	}
	decoy := filepath.Join(filepath.Dir(executable), name)
	if err := os.WriteFile(decoy, dll, 0o600); err != nil {
		t.Fatal(err)
	}
	// The loaded DLL stays locked until FreeLibrary, which the test does first.
	t.Cleanup(func() {
		if err := os.Remove(decoy); err != nil {
			t.Error(err)
		}
	})

	if handle, err := loaderOpenFunc("")(name, 0); err == nil {
		_ = internalloader.PuregoClose(handle)
		t.Fatal("default name loaded from the executable directory")
	}
	handle, err := loaderOpenFunc(name)(name, 0)
	if err != nil {
		t.Fatalf("explicit path: %v", err)
	}
	if err := internalloader.PuregoClose(handle); err != nil {
		t.Fatal(err)
	}
	system, err := loaderOpenFunc("")("version.dll", 0)
	if err != nil {
		t.Fatalf("System32 DLL: %v", err)
	}
	if err := internalloader.PuregoClose(system); err != nil {
		t.Fatal(err)
	}
}
