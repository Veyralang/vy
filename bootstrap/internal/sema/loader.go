package sema

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/Veyralang/Veyra/bootstrap/internal/ast"
	"github.com/Veyralang/Veyra/bootstrap/internal/diag"
	"github.com/Veyralang/Veyra/bootstrap/internal/lexer"
	"github.com/Veyralang/Veyra/bootstrap/internal/parser"
)

// LoadedModule holds a parsed .vy file and its raw source lines for diagnostics.
type LoadedModule struct {
	Path    string
	Program *ast.Program
	Lines   []string
}

// Loader loads .vy files and transitively resolves imports.
type Loader struct {
	StdDir  string
	RootDir string
	Visited map[string]bool
	Loading map[string]bool
	Modules []*LoadedModule
	Sources map[string][]string
	Diags   *diag.Bag
}

// NewLoader creates a module loader.
func NewLoader(rootDir, stdDir string, diags *diag.Bag) *Loader {
	return &Loader{
		RootDir: rootDir,
		StdDir:  stdDir,
		Visited: make(map[string]bool),
		Loading: make(map[string]bool),
		Sources: make(map[string][]string),
		Diags:   diags,
	}
}

// LoadEntry loads the entry .vy file and all imported modules in topological order.
func (l *Loader) LoadEntry(entryPath string) ([]*LoadedModule, error) {
	abs, err := filepath.Abs(entryPath)
	if err != nil {
		return nil, err
	}
	if err := l.loadFile(abs, diag.Span{File: entryPath, Line: 1, Col: 1}); err != nil {
		return nil, err
	}
	return l.Modules, nil
}

func (l *Loader) loadFile(absPath string, refSpan diag.Span) error {
	clean := filepath.Clean(absPath)
	if l.Visited[clean] {
		return nil
	}
	if l.Loading[clean] {
		l.Diags.AddError("E0200", refSpan, fmt.Sprintf("circular import involving %s", clean))
		return nil
	}
	l.Loading[clean] = true

	data, err := os.ReadFile(clean)
	if err != nil {
		l.Diags.AddError("E0201", refSpan, fmt.Sprintf("cannot read module %s: %v", clean, err))
		l.Loading[clean] = false
		return nil
	}
	src := string(data)
	l.Sources[clean] = strings.Split(src, "\n")

	toks := lexer.New(clean, src, l.Diags).Tokenize()
	prog := parser.New(clean, toks, l.Diags).ParseProgram()

	dir := filepath.Dir(clean)
	for _, imp := range prog.Imports {
		target := l.resolveImport(dir, imp.Path)
		if target == "" {
			l.Diags.AddError("E0202", imp.Span, fmt.Sprintf("cannot resolve import %q", strings.Join(imp.Path, ".")))
			continue
		}
		if err := l.loadFile(target, imp.Span); err != nil {
			return err
		}
	}

	l.Loading[clean] = false
	l.Visited[clean] = true
	l.Modules = append(l.Modules, &LoadedModule{
		Path:    clean,
		Program: prog,
		Lines:   l.Sources[clean],
	})
	return nil
}

func (l *Loader) resolveImport(currentDir string, parts []string) string {
	if len(parts) == 0 {
		return ""
	}
	rel := filepath.Join(parts...) + ".vy"

	// 1. Standard library: import std.foo -> <StdDir>/foo.vy or <StdDir>/foo/mod.vy
	if parts[0] == "std" && len(parts) >= 2 && l.StdDir != "" {
		sub := filepath.Join(parts[1:]...)
		candidates := []string{
			filepath.Join(l.StdDir, sub+".vy"),
			filepath.Join(l.StdDir, sub, "mod.vy"),
		}
		for _, c := range candidates {
			if _, err := os.Stat(c); err == nil {
				return c
			}
		}
	}

	// 2. Relative to current file
	localCandidates := []string{
		filepath.Join(currentDir, rel),
		filepath.Join(currentDir, filepath.Join(parts...), "mod.vy"),
	}
	if l.RootDir != "" {
		localCandidates = append(localCandidates,
			filepath.Join(l.RootDir, rel),
			filepath.Join(l.RootDir, "src", rel),
			filepath.Join(l.RootDir, "packages", rel),
		)
	}
	for _, c := range localCandidates {
		if _, err := os.Stat(c); err == nil {
			return c
		}
	}
	return ""
}
