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
