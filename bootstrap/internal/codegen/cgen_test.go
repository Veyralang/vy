package codegen

import (
	"strings"
	"testing"

	"github.com/Veyralang/Veyra/bootstrap/internal/diag"
	"github.com/Veyralang/Veyra/bootstrap/internal/ir"
	"github.com/Veyralang/Veyra/bootstrap/internal/lexer"
	"github.com/Veyralang/Veyra/bootstrap/internal/parser"
	"github.com/Veyralang/Veyra/bootstrap/internal/sema"
)

func TestCGenHelloAndGenerics(t *testing.T) {
	src := `
fn identity<T>(v: T) -> T {
    return v
}
fn main() -> Int {
    let msg = identity("Hello from Veyra!")
    print(msg)
    return 0
}`
	bag := &diag.Bag{}
	toks := lexer.New("hello.vy", src, bag).Tokenize()
	prog := parser.New("hello.vy", toks, bag).ParseProgram()
	mod := &sema.LoadedModule{Path: "hello.vy", Program: prog}
	checker := sema.NewChecker(bag)
	checker.CheckModules([]*sema.LoadedModule{mod})
	if bag.HasErrors() {
		t.Fatalf("sema errors: %+v", bag.Items)
	}
	irProg := ir.Lower([]*sema.LoadedModule{mod}, checker)
	if err := ir.Validate(irProg, false); err != nil {
		t.Fatalf("ir error: %v", err)
	}
	cCode := Generate(irProg, checker, false)
	if !strings.Contains(cCode, "vy_fn_identity__String") {
		t.Errorf("expected monomorphized generic function vy_fn_identity__String in C output")
	}
	if !strings.Contains(cCode, "vy_println_str") {
		t.Errorf("expected vy_println_str in C output")
	}
}
