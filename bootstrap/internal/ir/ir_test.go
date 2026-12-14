package ir

import (
	"testing"

	"github.com/Veyralang/Veyra/bootstrap/internal/diag"
	"github.com/Veyralang/Veyra/bootstrap/internal/lexer"
	"github.com/Veyralang/Veyra/bootstrap/internal/parser"
	"github.com/Veyralang/Veyra/bootstrap/internal/sema"
)

func TestIRLowerAndValidate(t *testing.T) {
	src := `
struct Point { x: Int, y: Int }
impl Point {
    fn sum(self) -> Int {
        return self.x + self.y
    }
}
fn main() -> Int {
    let p = Point { x: 3, y: 4 }
    return p.sum()
}`
	bag := &diag.Bag{}
	toks := lexer.New("ir.vy", src, bag).Tokenize()
	prog := parser.New("ir.vy", toks, bag).ParseProgram()
	mod := &sema.LoadedModule{Path: "ir.vy", Program: prog}
	checker := sema.NewChecker(bag)
	checker.CheckModules([]*sema.LoadedModule{mod})
	if bag.HasErrors() {
		t.Fatalf("unexpected sema errors: %+v", bag.Items)
	}
	irProg := Lower([]*sema.LoadedModule{mod}, checker)
	if err := Validate(irProg, false); err != nil {
		t.Fatalf("IR validation failed: %v", err)
	}
	if len(irProg.Functions) != 2 {
		t.Fatalf("expected 2 IR functions (Point__sum, main), got %d", len(irProg.Functions))
	}
}

func TestIROptimizePasses(t *testing.T) {
	src := `
fn helper(x: Int) -> Int {
    return x + 0
}
fn main() -> Int {
    let a = 2 + 3 * 4
    if false {
        return 99
    }
    return helper(a)
    let dead = 100
}`
	bag := &diag.Bag{}
	toks := lexer.New("opt.vy", src, bag).Tokenize()
	prog := parser.New("opt.vy", toks, bag).ParseProgram()
	mod := &sema.LoadedModule{Path: "opt.vy", Program: prog}
	checker := sema.NewChecker(bag)
	checker.CheckModules([]*sema.LoadedModule{mod})
	if bag.HasErrors() {
		t.Fatalf("unexpected sema errors: %+v", bag.Items)
	}
	irProg := Lower([]*sema.LoadedModule{mod}, checker)
	stats := Optimize(irProg, checker, "O3")
	if stats.FoldedExprs < 3 {
		t.Fatalf("expected >= 3 folded expressions, got %+v", stats)
	}
	if stats.SimplifiedBranch < 1 {
		t.Fatalf("expected >= 1 simplified branch, got %+v", stats)
	}
	if stats.EliminatedDead < 1 {
		t.Fatalf("expected >= 1 eliminated dead statement, got %+v", stats)
	}
	if stats.InlinedHintFns < 1 || !irProg.Functions[0].IsInline {
		t.Fatalf("expected helper to be marked IsInline, got %+v", stats)
	}
}
