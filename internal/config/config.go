package config

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"gopkg.in/yaml.v3"
	"github.com/BurntSushi/toml"
)

const supportedFormats = ".json, .yaml, .yml, .toml"

func ReadFile(path string) (interface{}, string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, "", err
	}
	ext := strings.ToLower(extOf(path))
	switch ext {
	case ".json":
		var v interface{}
		if err := json.Unmarshal(data, &v); err != nil {
			return nil, ext, err
		}
		return v, ext, nil
	case ".yaml", ".yml":
		var v interface{}
		if err := yaml.Unmarshal(data, &v); err != nil {
			return nil, ext, err
		}
		return v, ext, nil
	case ".toml":
		var v map[string]interface{}
		if err := toml.Unmarshal(data, &v); err != nil {
			return nil, ext, err
		}
		return v, ext, nil
	}
	return nil, ext, fmt.Errorf("unsupported format: %s (supported: %s)", ext, supportedFormats)
}

func extOf(p string) string {
	i := strings.LastIndex(p, ".")
	if i < 0 {
		return ""
	}
	return p[i:]
}

func FormatJSON(v interface{}, minify bool) (string, error) {
	var b []byte
	var err error
	if minify {
		b, err = json.Marshal(v)
	} else {
		b, err = json.MarshalIndent(v, "", "  ")
	}
	if err != nil {
		return "", err
	}
	return string(b) + "\n", nil
}

func Convert(v interface{}, to string) (string, error) {
	switch strings.ToLower(to) {
	case "json":
		return FormatJSON(v, false)
	case "yaml":
		b, err := yaml.Marshal(v)
		if err != nil {
			return "", err
		}
		return string(b), nil
	}
	return "", fmt.Errorf("unsupported target: %s", to)
}

func Validate(path string) error {
	_, _, err := ReadFile(path)
	return err
}
