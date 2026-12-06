package deps

import (
	"bufio"
	"fmt"
	"os"
	"regexp"
	"strings"
)

type Dependency struct {
	Module   string
	Version  string
	Indirect bool
}

type DepsResult struct {
	Manifest string
	Direct   []Dependency
	Indirect []Dependency
}

func ParseGoMod(path string) (DepsResult, error) {
	f, err := os.Open(path)
	if err != nil {
		return DepsResult{}, err
	}
	defer f.Close()

	result := DepsResult{Manifest: path}
	scanner := bufio.NewScanner(f)

	// Pattern for: module/path version [// indirect]
	depRegex := regexp.MustCompile(`^\s+([^\s]+)\s+([^\s]+)(?:\s+//\s*indirect)?\s*$`)

	inRequire := false
	for scanner.Scan() {
		line := scanner.Text()
		
		if strings.HasPrefix(strings.TrimSpace(line), "require (") {
			inRequire = true
			continue
		}
		if inRequire && strings.HasPrefix(strings.TrimSpace(line), ")") {
			inRequire = false
			continue
		}
		if inRequire {
			if m := depRegex.FindStringSubmatch(line); m != nil {
				isIndirect := strings.Contains(line, "// indirect")
				if isIndirect {
					result.Indirect = append(result.Indirect, Dependency{
						Module:  m[1],
						Version: m[2],
						Indirect: true,
					})
				} else {
					result.Direct = append(result.Direct, Dependency{
						Module:  m[1],
						Version: m[2],
						Indirect: false,
					})
				}
			}
		}
	}

	if err := scanner.Err(); err != nil {
		return DepsResult{}, err
	}
	return result, nil
}

func ParsePackageJson(path string) (DepsResult, error) {
	return DepsResult{}, fmt.Errorf("not implemented")
}

func ParseCargoToml(path string) (DepsResult, error) {
	return DepsResult{}, fmt.Errorf("not implemented")
}

func ParseRequirementsTxt(path string) (DepsResult, error) {
	return DepsResult{}, fmt.Errorf("not implemented")
}

func ParseComposerJson(path string) (DepsResult, error) {
	return DepsResult{}, fmt.Errorf("not implemented")
}

func DetectManifest(dir string) string {
	manifests := []string{"go.mod", "package.json", "Cargo.toml", "requirements.txt", "composer.json"}
	for _, m := range manifests {
		if _, err := os.Stat(dir + "/" + m); err == nil {
			return m
		}
	}
	return ""
}

func ParseManifest(dir, manifest string) (DepsResult, error) {
	switch manifest {
	case "go.mod":
		return ParseGoMod(dir + "/" + manifest)
	case "package.json":
		return ParsePackageJson(dir + "/" + manifest)
	case "Cargo.toml":
		return ParseCargoToml(dir + "/" + manifest)
	case "requirements.txt":
		return ParseRequirementsTxt(dir + "/" + manifest)
	case "composer.json":
		return ParseComposerJson(dir + "/" + manifest)
	}
	return DepsResult{}, fmt.Errorf("unsupported manifest: %s", manifest)
}

func FormatResult(r DepsResult) string {
	var sb strings.Builder
	sb.WriteString("Manifest: " + r.Manifest + "\n")
	
	if len(r.Direct) > 0 {
		sb.WriteString("Direct dependencies:\n")
		for _, d := range r.Direct {
			sb.WriteString(fmt.Sprintf("  %s %s\n", d.Module, d.Version))
		}
	}
	
	if len(r.Indirect) > 0 {
		sb.WriteString("Indirect dependencies:\n")
		for _, d := range r.Indirect {
			sb.WriteString(fmt.Sprintf("  %s %s (indirect)\n", d.Module, d.Version))
		}
	}
	
	if len(r.Direct) == 0 && len(r.Indirect) == 0 {
		sb.WriteString("No dependencies found\n")
	}
	
	return sb.String()
}