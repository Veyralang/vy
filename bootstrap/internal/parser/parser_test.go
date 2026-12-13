package parser

import (
	"testing"

	"github.com/Veyralang/Veyra/bootstrap/internal/ast"
	"github.com/Veyralang/Veyra/bootstrap/internal/diag"
	"github.com/Veyralang/Veyra/bootstrap/internal/lexer"
)

func TestParserDeclsAndExpressions(t *testing.T) {
	src := `import std.io

struct User {
    name: String,
    age: Int
}

enum OperationResult {
    Success(Int),
    Failure(String)
}

fn add(a: Int, b: Int) -> Int {
    return a + b * 2
}

fn main() -> Int {
    let user = User { name: "Veyra", age: 1 }
    if user.age > 0 {
        print(user.name)
    }
    return 0
}`
	bag := &diag.Bag{}
	toks := lexer.New("test.vy", src, bag).Tokenize()
	prog := New("test.vy", toks, bag).ParseProgram()
	if bag.HasErrors() {
		t.Fatalf("unexpected parse errors: %+v", bag.Items)
	}
	if len(prog.Imports) != 1 || prog.Imports[0].Path[0] != "std" || prog.Imports[0].Path[1] != "io" {
		t.Fatalf("unexpected imports: %+v", prog.Imports)
	}
	if len(prog.Decls) != 4 {
		t.Fatalf("expected 4 decls, got %d", len(prog.Decls))
	}
	addFn := prog.Decls[2].(*ast.FnDecl)
	ret := addFn.Body.Stmts[0].(*ast.ReturnStmt)
	bin := ret.Value.(*ast.BinaryExpr)
	if bin.Op != "+" {
		t.Fatalf("expected '+' at root of 'a + b * 2', got %q", bin.Op)
	}
	mul := bin.Right.(*ast.BinaryExpr)
	if mul.Op != "*" {
		t.Fatalf("expected '*' on right of '+', got %q", mul.Op)
	}
}
