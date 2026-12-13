package tools

import (
	"fmt"
	"strings"

	"github.com/Veyralang/Veyra/bootstrap/internal/ast"
	"github.com/Veyralang/Veyra/bootstrap/internal/diag"
)

// LintProgram runs static lint checks on a parsed Veyra AST.
func LintProgram(prog *ast.Program, bag *diag.Bag) {
	for _, decl := range prog.Decls {
		switch d := decl.(type) {
		case *ast.FnDecl:
			lintBlock(d.Body, bag)
		case *ast.ImplDecl:
			for _, m := range d.Methods {
				lintBlock(m.Body, bag)
			}
		case *ast.TestDecl:
			lintBlock(d.Body, bag)
		}
	}
}

func lintBlock(b *ast.BlockStmt, bag *diag.Bag) {
	if b == nil {
		return
	}
	declared := map[string]diag.Span{}
	used := map[string]bool{}

	for _, s := range b.Stmts {
		switch st := s.(type) {
		case *ast.LetStmt:
			if !strings.HasPrefix(st.Name, "_") {
				declared[st.Name] = st.Span
			}
			collectUsedExpr(st.Init, used)
		case *ast.AssignStmt:
			collectUsedExpr(st.Target, used)
			collectUsedExpr(st.Value, used)
		case *ast.ReturnStmt:
			collectUsedExpr(st.Value, used)
		case *ast.IfStmt:
			collectUsedExpr(st.Cond, used)
			lintBlock(st.Then, bag)
			if eb, ok := st.Else.(*ast.BlockStmt); ok {
				lintBlock(eb, bag)
			} else if ei, ok := st.Else.(*ast.IfStmt); ok {
				lintBlock(&ast.BlockStmt{Stmts: []ast.Stmt{ei}}, bag)
			}
		case *ast.WhileStmt:
			collectUsedExpr(st.Cond, used)
			lintBlock(st.Body, bag)
		case *ast.ForStmt:
			collectUsedExpr(st.Iterable, used)
			lintBlock(st.Body, bag)
		case *ast.MatchStmt:
			collectUsedExpr(st.Subject, used)
			for _, arm := range st.Arms {
				lintBlock(arm.Body, bag)
			}
		case *ast.ExprStmt:
			collectUsedExpr(st.Expr, used)
		}
	}

	for name, sp := range declared {
		if !used[name] {
			bag.AddWarning("W0001", sp, fmt.Sprintf("unused variable %q (prefix with '_' to ignore)", name))
		}
	}
}

func collectUsedExpr(e ast.Expr, used map[string]bool) {
	if e == nil {
		return
	}
	switch ex := e.(type) {
	case *ast.IdentExpr:
		used[ex.Name] = true
	case *ast.BinaryExpr:
		collectUsedExpr(ex.Left, used)
		collectUsedExpr(ex.Right, used)
	case *ast.UnaryExpr:
		collectUsedExpr(ex.Operand, used)
	case *ast.CallExpr:
		collectUsedExpr(ex.Callee, used)
		for _, a := range ex.Args {
			collectUsedExpr(a, used)
		}
	case *ast.MemberExpr:
		collectUsedExpr(ex.Object, used)
	case *ast.IndexExpr:
		collectUsedExpr(ex.Array, used)
		collectUsedExpr(ex.Index, used)
	case *ast.ArrayLit:
		for _, el := range ex.Elems {
			collectUsedExpr(el, used)
		}
	case *ast.StructLit:
		for _, f := range ex.Fields {
			collectUsedExpr(f.Value, used)
		}
	case *ast.CastExpr:
		collectUsedExpr(ex.Expr, used)
	case *ast.RangeExpr:
		collectUsedExpr(ex.Start, used)
		collectUsedExpr(ex.End, used)
	case *ast.AwaitExpr:
		collectUsedExpr(ex.Expr, used)
	}
}
