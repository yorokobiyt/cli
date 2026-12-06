package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestReadFileJSON(t *testing.T) {
	content := `{"key": "value", "num": 42}`
	tmpDir := t.TempDir()
	path := filepath.Join(tmpDir, "test.json")
	err := os.WriteFile(path, []byte(content), 0644)
	if err != nil {
		t.Fatal(err)
	}

	v, ext, err := ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile failed: %v", err)
	}
	if ext != ".json" {
		t.Errorf("expected .json, got %s", ext)
	}
	m := v.(map[string]interface{})
	if m["key"] != "value" || m["num"] != float64(42) {
		t.Errorf("unexpected content: %v", m)
	}
}

func TestReadFileYAML(t *testing.T) {
	content := `key: value
num: 42`
	tmpDir := t.TempDir()
	path := filepath.Join(tmpDir, "test.yaml")
	err := os.WriteFile(path, []byte(content), 0644)
	if err != nil {
		t.Fatal(err)
	}

	v, ext, err := ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile failed: %v", err)
	}
	if ext != ".yaml" {
		t.Errorf("expected .yaml, got %s", ext)
	}
	m := v.(map[string]interface{})
	if m["key"] != "value" {
		t.Errorf("unexpected key: %v", m["key"])
	}
	// YAML may parse 42 as int or float64
	num, ok := m["num"].(int)
	if !ok {
		numFloat, ok := m["num"].(float64)
		if !ok || numFloat != 42 {
			t.Errorf("unexpected num value: %v (type %T)", m["num"], m["num"])
		}
	} else if num != 42 {
		t.Errorf("unexpected num value: %d", num)
	}
}

func TestReadFileTOML(t *testing.T) {
	content := `key = "value"
num = 42`
	tmpDir := t.TempDir()
	path := filepath.Join(tmpDir, "test.toml")
	err := os.WriteFile(path, []byte(content), 0644)
	if err != nil {
		t.Fatal(err)
	}

	v, ext, err := ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile failed: %v", err)
	}
	if ext != ".toml" {
		t.Errorf("expected .toml, got %s", ext)
	}
	m := v.(map[string]interface{})
	if m["key"] != "value" || m["num"] != int64(42) {
		t.Errorf("unexpected content: %v", m)
	}
}

func TestReadFileUnsupported(t *testing.T) {
	content := `module github.com/test
go 1.22`
	tmpDir := t.TempDir()
	path := filepath.Join(tmpDir, "go.mod")
	err := os.WriteFile(path, []byte(content), 0644)
	if err != nil {
		t.Fatal(err)
	}

	_, _, err = ReadFile(path)
	if err == nil {
		t.Fatal("expected error for unsupported format")
	}
	errMsg := err.Error()
	if errMsg != "unsupported format: .mod (supported: .json, .yaml, .yml, .toml)" {
		t.Errorf("unexpected error message: %s", errMsg)
	}
}

func TestValidate(t *testing.T) {
	content := `key: value`
	tmpDir := t.TempDir()
	path := filepath.Join(tmpDir, "test.yaml")
	err := os.WriteFile(path, []byte(content), 0644)
	if err != nil {
		t.Fatal(err)
	}

	err = Validate(path)
	if err != nil {
		t.Errorf("Validate failed: %v", err)
	}
}

func TestValidateInvalid(t *testing.T) {
	content := `invalid: yaml: :`
	tmpDir := t.TempDir()
	path := filepath.Join(tmpDir, "test.yaml")
	err := os.WriteFile(path, []byte(content), 0644)
	if err != nil {
		t.Fatal(err)
	}

	err = Validate(path)
	if err == nil {
		t.Fatal("expected error for invalid YAML")
	}
}

func TestFormatJSON(t *testing.T) {
	v := map[string]interface{}{"key": "value", "num": 42}
	out, err := FormatJSON(v, false)
	if err != nil {
		t.Fatalf("FormatJSON failed: %v", err)
	}
	if out == "" {
		t.Fatal("expected non-empty output")
	}
}

func TestConvert(t *testing.T) {
	v := map[string]interface{}{"key": "value"}
	
	jsonOut, err := Convert(v, "json")
	if err != nil {
		t.Fatalf("Convert to json failed: %v", err)
	}
	if jsonOut == "" {
		t.Fatal("expected non-empty json output")
	}
	
	yamlOut, err := Convert(v, "yaml")
	if err != nil {
		t.Fatalf("Convert to yaml failed: %v", err)
	}
	if yamlOut == "" {
		t.Fatal("expected non-empty yaml output")
	}
	
	_, err = Convert(v, "toml")
	if err == nil {
		t.Fatal("expected error for unsupported target")
	}
}