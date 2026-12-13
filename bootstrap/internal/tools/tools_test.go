package tools

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/Veyralang/Veyra/bootstrap/internal/diag"
	"github.com/Veyralang/Veyra/bootstrap/internal/lexer"
	"github.com/Veyralang/Veyra/bootstrap/internal/parser"
)

func TestFormatterIdempotence(t *testing.T) {
	input := "fn main() -> Int {\nlet x=1\nif x>0{\nprint(x)\n}\nreturn 0\n}\n"
	once := FormatSource(input)
	twice := FormatSource(once)
	if once != twice {
		t.Fatalf("formatter is not idempotent:\nonce:\n%s\ntwice:\n%s", once, twice)
	}
}

func TestLinterUnusedVar(t *testing.T) {
	src := `fn main() -> Int {
    let unused_x = 10
    return 0
}`
	bag := &diag.Bag{}
	toks := lexer.New("lint.vy", src, bag).Tokenize()
	prog := parser.New("lint.vy", toks, bag).ParseProgram()
	LintProgram(prog, bag)
	if len(bag.Items) == 0 {
		t.Fatal("expected unused variable warning")
	}
}

func TestScaffoldAndManifest(t *testing.T) {
	tmp := t.TempDir()
	projDir := filepath.Join(tmp, "hello_world")
	if err := ScaffoldProject(projDir, "hello_world"); err != nil {
		t.Fatalf("scaffold failed: %v", err)
	}
	m, err := ParseManifest(filepath.Join(projDir, "veyra.toml"))
	if err != nil {
		t.Fatalf("parse manifest failed: %v", err)
	}
	if m.Name != "hello_world" || m.Version != "0.1.0" {
		t.Fatalf("unexpected manifest: %+v", m)
	}
	if _, err := os.Stat(filepath.Join(projDir, "src", "main.vy")); err != nil {
		t.Fatalf("expected src/main.vy: %v", err)
	}
}
