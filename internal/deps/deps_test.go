package deps

import (
	"os"
	"path/filepath"
	"testing"
)

func TestParseGoMod(t *testing.T) {
	content := `module github.com/test/project

go 1.22

require (
	github.com/spf13/cobra v1.8.1
	github.com/spf13/viper v1.19.0
	github.com/BurntSushi/toml v1.4.0 // indirect
	gopkg.in/yaml.v3 v3.0.1 // indirect
)
`

	tmpDir := t.TempDir()
	modPath := filepath.Join(tmpDir, "go.mod")
	err := os.WriteFile(modPath, []byte(content), 0644)
	if err != nil {
		t.Fatal(err)
	}

	result, err := ParseGoMod(modPath)
	if err != nil {
		t.Fatalf("ParseGoMod failed: %v", err)
	}

	if len(result.Direct) != 2 {
		t.Errorf("expected 2 direct deps, got %d", len(result.Direct))
	}
	if len(result.Indirect) != 2 {
		t.Errorf("expected 2 indirect deps, got %d", len(result.Indirect))
	}

	// Check specific dependencies
	foundCobra := false
	foundViper := false
	foundToml := false
	foundYaml := false

	for _, d := range result.Direct {
		if d.Module == "github.com/spf13/cobra" && d.Version == "v1.8.1" {
			foundCobra = true
		}
		if d.Module == "github.com/spf13/viper" && d.Version == "v1.19.0" {
			foundViper = true
		}
	}
	for _, d := range result.Indirect {
		if d.Module == "github.com/BurntSushi/toml" && d.Version == "v1.4.0" {
			foundToml = true
		}
		if d.Module == "gopkg.in/yaml.v3" && d.Version == "v3.0.1" {
			foundYaml = true
		}
	}

	if !foundCobra {
		t.Error("expected github.com/spf13/cobra v1.8.1 in direct")
	}
	if !foundViper {
		t.Error("expected github.com/spf13/viper v1.19.0 in direct")
	}
	if !foundToml {
		t.Error("expected github.com/BurntSushi/toml v1.4.0 in indirect")
	}
	if !foundYaml {
		t.Error("expected gopkg.in/yaml.v3 v3.0.1 in indirect")
	}
}

func TestParseGoModEmpty(t *testing.T) {
	content := `module github.com/test/empty

go 1.22
`

	tmpDir := t.TempDir()
	modPath := filepath.Join(tmpDir, "go.mod")
	err := os.WriteFile(modPath, []byte(content), 0644)
	if err != nil {
		t.Fatal(err)
	}

	result, err := ParseGoMod(modPath)
	if err != nil {
		t.Fatalf("ParseGoMod failed: %v", err)
	}

	if len(result.Direct) != 0 || len(result.Indirect) != 0 {
		t.Errorf("expected no deps, got direct=%d indirect=%d", len(result.Direct), len(result.Indirect))
	}
}

func TestDetectManifest(t *testing.T) {
	tmpDir := t.TempDir()
	
	// Test go.mod
	err := os.WriteFile(filepath.Join(tmpDir, "go.mod"), []byte("module test"), 0644)
	if err != nil {
		t.Fatal(err)
	}
	
	manifest := DetectManifest(tmpDir)
	if manifest != "go.mod" {
		t.Errorf("expected go.mod, got %s", manifest)
	}
	
	// Test no manifest
	emptyDir := t.TempDir()
	manifest = DetectManifest(emptyDir)
	if manifest != "" {
		t.Errorf("expected empty, got %s", manifest)
	}
}