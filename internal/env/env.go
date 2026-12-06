package env

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strings"
)

type EnvMap map[string]string

func ParseFile(path string) (EnvMap, []string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, nil, err
	}
	defer f.Close()
	m := EnvMap{}
	var dups []string
	seen := map[string]bool{}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.SplitN(line, "=", 2)
		if len(parts) < 2 {
			continue
		}
		key := strings.TrimSpace(parts[0])
		if seen[key] {
			dups = append(dups, key)
		}
		seen[key] = true
		m[key] = parts[1]
	}
	return m, dups, sc.Err()
}

func Compare(a, b EnvMap) (missing, extra []string) {
	for k := range a {
		if _, ok := b[k]; !ok {
			missing = append(missing, k)
		}
	}
	for k := range b {
		if _, ok := a[k]; !ok {
			extra = append(extra, k)
		}
	}
	sort.Strings(missing)
	sort.Strings(extra)
	return
}

func GenerateExample(m EnvMap) string {
	var keys []string
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var sb strings.Builder
	for _, k := range keys {
		sb.WriteString(k + "=\n")
	}
	return sb.String()
}

func ValidateNaming(m EnvMap) []string {
	var errs []string
	for k := range m {
		if k != strings.ToUpper(k) {
			errs = append(errs, "lowercase key: "+k)
		}
	}
	return errs
}

func Check(dir string) string {
	m, dups, err := ParseFile(dir + "/.env")
	if err != nil {
		return fmt.Sprintf("error: %v", err)
	}
	ex, _, _ := ParseFile(dir + "/.env.example")
	missing, extra := Compare(ex, m)
	var sb strings.Builder
	if len(missing) > 0 {
		sb.WriteString("Missing: " + strings.Join(missing, ", ") + "\n")
	}
	if len(extra) > 0 {
		sb.WriteString("Extra: " + strings.Join(extra, ", ") + "\n")
	}
	if len(dups) > 0 {
		sb.WriteString("Duplicates: " + strings.Join(dups, ", ") + "\n")
	}
	for _, e := range ValidateNaming(m) {
		sb.WriteString(e + "\n")
	}
	if sb.Len() == 0 {
		sb.WriteString("OK\n")
	}
	return sb.String()
}
