package tools

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Manifest represents a parsed veyra.toml project manifest.
type Manifest struct {
	Name         string
	Version      string
	Entry        string
	Target       string
	Optimization string
	Dependencies map[string]string
}

// ParseManifest parses and validates a veyra.toml file.
func ParseManifest(path string) (*Manifest, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	m := &Manifest{
		Entry:        "src/main.vy",
		Target:       "native",
		Optimization: "debug",
		Dependencies: make(map[string]string),
	}
	section := ""
	lines := strings.Split(string(data), "\n")
	for i, raw := range lines {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			section = strings.TrimSpace(line[1 : len(line)-1])
			continue
		}
		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			return nil, fmt.Errorf("veyra.toml:%d: invalid key-value syntax", i+1)
		}
		key := strings.TrimSpace(parts[0])
		val := strings.TrimSpace(parts[1])
		val = strings.Trim(val, `"`)

		switch section {
		case "package":
			switch key {
			case "name":
				m.Name = val
			case "version":
				m.Version = val
			case "entry":
				m.Entry = val
			}
		case "build":
			switch key {
			case "target":
				m.Target = val
			case "optimization":
				m.Optimization = val
			}
		case "dependencies":
			m.Dependencies[key] = val
		}
	}
	if m.Name == "" {
		return nil, fmt.Errorf("veyra.toml: missing required [package].name")
	}
	if m.Version == "" {
		return nil, fmt.Errorf("veyra.toml: missing required [package].version")
	}
	return m, nil
}

// WriteManifest serializes a Manifest back to veyra.toml.
func WriteManifest(path string, m *Manifest) error {
	var sb strings.Builder
	fmt.Fprintf(&sb, "[package]\nname = %q\nversion = %q\nentry = %q\n\n", m.Name, m.Version, m.Entry)
	fmt.Fprintf(&sb, "[build]\ntarget = %q\noptimization = %q\n", m.Target, m.Optimization)
	if len(m.Dependencies) > 0 {
		sb.WriteString("\n[dependencies]\n")
		keys := make([]string, 0, len(m.Dependencies))
		for k := range m.Dependencies {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			fmt.Fprintf(&sb, "%s = %q\n", k, m.Dependencies[k])
		}
	}
	return os.WriteFile(path, []byte(sb.String()), 0644)
}

// WriteLockfile generates veyra.lock with SHA-256 integrity hashes for dependencies.
func WriteLockfile(dir string, m *Manifest) error {
	var sb strings.Builder
	sb.WriteString("# Veyra Lockfile (veyra.lock) - auto-generated\n\n")
	keys := make([]string, 0, len(m.Dependencies))
	for k := range m.Dependencies {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		spec := m.Dependencies[k]
		sum := sha256.Sum256([]byte(k + "=" + spec))
		hash := hex.EncodeToString(sum[:])
		// If local path exists, hash its manifest or main.vy
		if strings.HasPrefix(spec, "path:") {
			localPath := strings.TrimPrefix(spec, "path:")
			if data, err := os.ReadFile(filepath.Join(dir, localPath, "veyra.toml")); err == nil {
				s := sha256.Sum256(data)
				hash = hex.EncodeToString(s[:])
			}
		}
		fmt.Fprintf(&sb, "[[package]]\nname = %q\nspec = %q\nsha256 = %q\n\n", k, spec, hash)
	}
	return os.WriteFile(filepath.Join(dir, "veyra.lock"), []byte(sb.String()), 0644)
}

// ScaffoldProject creates a new Veyra project directory.
func ScaffoldProject(dir, name string) error {
	if err := os.MkdirAll(filepath.Join(dir, "src"), 0755); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Join(dir, "tests"), 0755); err != nil {
		return err
	}
	m := &Manifest{
		Name:         name,
		Version:      "0.1.0",
		Entry:        "src/main.vy",
		Target:       "native",
		Optimization: "debug",
	}
	if err := WriteManifest(filepath.Join(dir, "veyra.toml"), m); err != nil {
		return err
	}
	mainVy := fmt.Sprintf(`/// Entry point for %s
fn main() -> Int {
    print("Hello from Veyra!")
    return 0
}
`, name)
	if err := os.WriteFile(filepath.Join(dir, "src", "main.vy"), []byte(mainVy), 0644); err != nil {
		return err
	}
	testVy := `test "basic math" {
    assert(2 + 2 == 4, "2 + 2 should equal 4")
}
`
	return os.WriteFile(filepath.Join(dir, "tests", "basic_test.vy"), []byte(testVy), 0644)
}
