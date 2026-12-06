package inspect

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type Result struct {
	Path        string   `json:"path"`
	Languages   []string `json:"languages"`
	Manifests   []string `json:"manifests"`
	Missing     []string `json:"missing"`
	Artifacts   []string `json:"artifacts"`
	Notes       []string `json:"notes"`
}

var skipDirs = map[string]bool{
	"node_modules": true, "vendor": true, "bin": true, "obj": true,
	"build": true, "dist": true, ".git": true, "target": true,
}

var manifestFiles = []string{
	"package.json", "go.mod", "Cargo.toml", "pyproject.toml",
	"requirements.txt", "composer.json", "pom.xml", "build.gradle",
}

func Run(dir string, deep bool) (Result, error) {
	r := Result{Path: dir}
	_ = filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			if skipDirs[d.Name()] {
				return filepath.SkipDir
			}
			return nil
		}
		base := d.Name()
		rel, _ := filepath.Rel(dir, path)
		for _, m := range manifestFiles {
			if base == m {
				r.Manifests = append(r.Manifests, rel)
			}
		}
		// artifacts
		if strings.HasSuffix(base, ".exe") || base == "node_modules" {
			r.Artifacts = append(r.Artifacts, rel)
		}
		// language detection by extension
		ext := strings.ToLower(filepath.Ext(base))
		lang := langForExt(ext)
		if lang != "" && !contains(r.Languages, lang) {
			r.Languages = append(r.Languages, lang)
		}
		if !deep {
			// limit depth
		}
		return nil
	})
	// missing conventional files
	for _, f := range []string{"README.md", "LICENSE", ".gitignore"} {
		if _, err := os.Stat(filepath.Join(dir, f)); err != nil {
			r.Missing = append(r.Missing, f)
		}
	}
	return r, nil
}

func langForExt(ext string) string {
	switch ext {
	case ".go":
		return "Go"
	case ".js", ".ts", ".jsx", ".tsx":
		return "JavaScript/TypeScript"
	case ".py":
		return "Python"
	case ".rs":
		return "Rust"
	case ".java":
		return "Java"
	case ".cs":
		return "C#"
	case ".rb":
		return "Ruby"
	case ".php":
		return "PHP"
	}
	return ""
}

func contains(s []string, v string) bool {
	for _, x := range s {
		if x == v {
			return true
		}
	}
	return false
}

func (r Result) String() string {
	b, _ := json.MarshalIndent(r, "", "  ")
	return string(b)
}

func Format(r Result, asJSON bool) string {
	if asJSON {
		return r.String()
	}
	var sb strings.Builder
	sb.WriteString("Project: " + r.Path + "\n")
	sb.WriteString("Languages: " + strings.Join(r.Languages, ", ") + "\n")
	sb.WriteString("Manifests: " + strings.Join(r.Manifests, ", ") + "\n")
	if len(r.Missing) > 0 {
		sb.WriteString("Missing: " + strings.Join(r.Missing, ", ") + "\n")
	}
	if len(r.Artifacts) > 0 {
		sb.WriteString("Artifacts: " + strings.Join(r.Artifacts, ", ") + "\n")
	}
	return sb.String()
}

func RunAndPrint(dir string, deep, asJSON bool) {
	r, err := Run(dir, deep)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return
	}
	fmt.Print(Format(r, asJSON))
}
