package sema

import (
	"testing"

	"github.com/Veyralang/Veyra/bootstrap/internal/diag"
	"github.com/Veyralang/Veyra/bootstrap/internal/lexer"
	"github.com/Veyralang/Veyra/bootstrap/internal/parser"
)

func checkSource(t *testing.T, src string) *diag.Bag {
	t.Helper()
	bag := &diag.Bag{}
	toks := lexer.New("test.vy", src, bag).Tokenize()
	prog := parser.New("test.vy", toks, bag).ParseProgram()
	if bag.HasErrors() {
		return bag
	}
	mod := &LoadedModule{Path: "test.vy", Program: prog}
	checker := NewChecker(bag)
	checker.CheckModules([]*LoadedModule{mod})
	return bag
}

func TestSemaValidProgram(t *testing.T) {
	src := `
struct User {
    name: String,
    age: Int
}

enum OpResult {
    Ok(Int),
    Err(String)
}

fn identity<T>(val: T) -> T {
    return val
}

fn main() -> Int {
    let u = User { name: "Veyra", age: 1 }
    var x = identity(42)
    x += 1
    let r = OpResult.Ok(x)
    match r {
        OpResult.Ok(v) => {
            print(v)
        }
        OpResult.Err(msg) => {
            print(msg)
        }
    }
    print(u.name)
    return 0
}`
	bag := checkSource(t, src)
	if bag.HasErrors() {
		t.Fatalf("unexpected sema errors: %+v", bag.Items)
	}
}

func TestSemaImmutableAssignError(t *testing.T) {
	src := `
fn main() -> Int {
    let x = 10
    x = 20
    return 0
}`
	bag := checkSource(t, src)
	if !bag.HasErrors() {
		t.Fatal("expected error when assigning to immutable 'let' variable")
	}
}

func TestSemaMissingReturnError(t *testing.T) {
	src := `
fn compute(x: Int) -> Int {
    if x > 0 {
        return x
    }
}`
	bag := checkSource(t, src)
	if !bag.HasErrors() {
		t.Fatal("expected missing return error")
	}
}

func TestSemaTypeMismatch(t *testing.T) {
	src := `
fn add(a: Int, b: Int) -> Int {
    return a + b
}
fn main() -> Int {
    return add(1, "bad")
}`
	bag := checkSource(t, src)
	if !bag.HasErrors() {
		t.Fatal("expected type mismatch error")
	}
}
