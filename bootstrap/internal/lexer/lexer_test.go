package lexer

import (
	"testing"

	"github.com/Veyralang/Veyra/bootstrap/internal/diag"
)

func TestLexerBasicTokens(t *testing.T) {
	src := `/// Main entry
fn main() -> Int {
    let name: String = "Veyra\n"
    var count = 42
    return count + 0xff
}`
	bag := &diag.Bag{}
	l := New("test.vy", src, bag)
	toks := l.Tokenize()
	if bag.HasErrors() {
		t.Fatalf("unexpected lexer errors: %+v", bag.Items)
	}

	expected := []TokenKind{
		TokDocComment,
		TokFn, TokIdent, TokLParen, TokRParen, TokArrow, TokIdent, TokLBrace,
		TokLet, TokIdent, TokColon, TokIdent, TokAssign, TokString,
		TokVar, TokIdent, TokAssign, TokInt,
		TokReturn, TokIdent, TokPlus, TokInt,
		TokRBrace,
		TokEOF,
	}

	if len(toks) != len(expected) {
		t.Fatalf("expected %d tokens, got %d", len(expected), len(toks))
	}
	for i, kind := range expected {
		if toks[i].Kind != kind {
			t.Errorf("token %d: expected %v, got %v (%q)", i, kind, toks[i].Kind, toks[i].Lexeme)
		}
	}
	if toks[0].Lexeme != "Main entry" {
		t.Errorf("expected doc comment 'Main entry', got %q", toks[0].Lexeme)
	}
	if toks[13].Lexeme != "Veyra\n" {
		t.Errorf("expected unescaped string 'Veyra\\n', got %q", toks[13].Lexeme)
	}
}

func TestLexerOperatorsAndFloats(t *testing.T) {
	src := `3.14 1.0e-5 == != <= >= && || += -= -> => :: .. ?`
	bag := &diag.Bag{}
	toks := New("ops.vy", src, bag).Tokenize()
	if bag.HasErrors() {
		t.Fatalf("unexpected errors: %+v", bag.Items)
	}
	expected := []TokenKind{
		TokFloat, TokFloat, TokEq, TokNeq, TokLte, TokGte,
		TokAnd, TokOr, TokPlusEq, TokMinusEq, TokArrow, TokFatArrow,
		TokColonColon, TokDotDot, TokQuestion, TokEOF,
	}
	if len(toks) != len(expected) {
		t.Fatalf("expected %d tokens, got %d", len(expected), len(toks))
	}
	for i, kind := range expected {
		if toks[i].Kind != kind {
			t.Errorf("token %d: expected %v, got %v", i, kind, toks[i].Kind)
		}
	}
}

func TestLexerErrors(t *testing.T) {
	src := `"unterminated`
	bag := &diag.Bag{}
	New("err.vy", src, bag).Tokenize()
	if !bag.HasErrors() {
		t.Fatal("expected error for unterminated string")
	}
}
