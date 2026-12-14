package ir

import (
	"github.com/Veyralang/Veyra/bootstrap/internal/ast"
	"github.com/Veyralang/Veyra/bootstrap/internal/diag"
	"github.com/Veyralang/Veyra/bootstrap/internal/sema"
)

// OptStats records the number of IR transformations applied.
type OptStats struct {
	FoldedExprs      int
	EliminatedDead   int
	SimplifiedBranch int
	InlinedHintFns   int
}

// Optimize runs IR optimization passes when optLevel != "O0".
func Optimize(prog *Program, checker *sema.Checker, optLevel string) OptStats {
	var stats OptStats
	if prog == nil || optLevel == "" || optLevel == "O0" {
		return stats
	}

	opt := &optimizer{
		checker: checker,
		stats:   &stats,
	}

	for _, c := range prog.Consts {
		c.Value = opt.optExpr(c.Value)
	}
	for _, fn := range prog.Functions {
		if fn.Body != nil {
			fn.Body = opt.optBlock(fn.Body)
			if fn.Name != "main" && !fn.IsGeneric && shouldInlineFn(fn) {
				fn.IsInline = true
				stats.InlinedHintFns++
			}
		}
	}
	for _, t := range prog.Tests {
		if t.Body != nil {
			t.Body = opt.optBlock(t.Body)
		}
	}
	return stats
}

type optimizer struct {
	checker *sema.Checker
	stats   *OptStats
}

func (o *optimizer) copyType(dst, src ast.Expr) {
	if o.checker == nil || o.checker.ExprTypes == nil || dst == nil || src == nil {
		return
	}
	if ty, ok := o.checker.ExprTypes[src]; ok {
		o.checker.ExprTypes[dst] = ty
	}
}

func (o *optimizer) optBlock(b *ast.BlockStmt) *ast.BlockStmt {
	if b == nil {
		return nil
	}
	out := make([]ast.Stmt, 0, len(b.Stmts))
	terminated := false
	for _, s := range b.Stmts {
		if terminated {
			o.stats.EliminatedDead++
			continue
		}
		optS := o.optStmt(s)
		if optS == nil {
			continue
		}
		if blk, ok := optS.(*ast.BlockStmt); ok {
			out = append(out, blk.Stmts...)
			continue
		}
		out = append(out, optS)
		switch optS.(type) {
		case *ast.ReturnStmt, *ast.BreakStmt, *ast.ContinueStmt:
			terminated = true
		}
	}
	b.Stmts = out
	return b
}

func (o *optimizer) optStmt(s ast.Stmt) ast.Stmt {
	switch st := s.(type) {
	case *ast.LetStmt:
		st.Init = o.optExpr(st.Init)
		return st
	case *ast.AssignStmt:
		st.Value = o.optExpr(st.Value)
		return st
	case *ast.ReturnStmt:
		if st.Value != nil {
			st.Value = o.optExpr(st.Value)
		}
		return st
	case *ast.ExprStmt:
		st.Expr = o.optExpr(st.Expr)
		return st
	case *ast.IfStmt:
		st.Cond = o.optExpr(st.Cond)
		st.Then = o.optBlock(st.Then)
		if st.Else != nil {
			switch eb := st.Else.(type) {
			case *ast.BlockStmt:
				st.Else = o.optBlock(eb)
			case *ast.IfStmt:
				st.Else = o.optStmt(eb)
			}
		}
		if bl, ok := st.Cond.(*ast.BoolLit); ok {
			o.stats.SimplifiedBranch++
			if bl.Value {
				return st.Then
			}
			if st.Else != nil {
				return st.Else
			}
			return nil
		}
		return st
	case *ast.WhileStmt:
		st.Cond = o.optExpr(st.Cond)
		if bl, ok := st.Cond.(*ast.BoolLit); ok && !bl.Value {
			o.stats.EliminatedDead++
			return nil
		}
		st.Body = o.optBlock(st.Body)
		return st
	case *ast.ForStmt:
		st.Iterable = o.optExpr(st.Iterable)
		if rng, ok := st.Iterable.(*ast.RangeExpr); ok {
			if sLit, ok1 := rng.Start.(*ast.IntLit); ok1 {
				if eLit, ok2 := rng.End.(*ast.IntLit); ok2 && sLit.Value >= eLit.Value {
					o.stats.EliminatedDead++
					return nil
				}
			}
		}
		st.Body = o.optBlock(st.Body)
		return st
	case *ast.MatchStmt:
		st.Subject = o.optExpr(st.Subject)
		for i := range st.Arms {
			st.Arms[i].Body = o.optBlock(st.Arms[i].Body)
		}
		return st
	}
	return s
}

func (o *optimizer) optExpr(e ast.Expr) ast.Expr {
	if e == nil {
		return nil
	}
	switch ex := e.(type) {
	case *ast.UnaryExpr:
		ex.Operand = o.optExpr(ex.Operand)
		if ex.Op == "-" {
			if il, ok := ex.Operand.(*ast.IntLit); ok {
				res := &ast.IntLit{Span: ex.Span, Value: -il.Value}
				o.copyType(res, ex)
				o.stats.FoldedExprs++
				return res
			}
			if fl, ok := ex.Operand.(*ast.FloatLit); ok {
				res := &ast.FloatLit{Span: ex.Span, Value: -fl.Value}
				o.copyType(res, ex)
				o.stats.FoldedExprs++
				return res
			}
			if inner, ok := ex.Operand.(*ast.UnaryExpr); ok && inner.Op == "-" {
				o.stats.FoldedExprs++
				return inner.Operand
			}
		} else if ex.Op == "!" {
			if bl, ok := ex.Operand.(*ast.BoolLit); ok {
				res := &ast.BoolLit{Span: ex.Span, Value: !bl.Value}
				o.copyType(res, ex)
				o.stats.FoldedExprs++
				return res
			}
			if inner, ok := ex.Operand.(*ast.UnaryExpr); ok && inner.Op == "!" {
				o.stats.FoldedExprs++
				return inner.Operand
			}
		}
		return ex

	case *ast.BinaryExpr:
		ex.Left = o.optExpr(ex.Left)
		ex.Right = o.optExpr(ex.Right)

		if lInt, ok1 := ex.Left.(*ast.IntLit); ok1 {
			if rInt, ok2 := ex.Right.(*ast.IntLit); ok2 {
				if folded := foldIntBinary(ex.Span, ex.Op, lInt.Value, rInt.Value); folded != nil {
					o.copyType(folded, ex)
					o.stats.FoldedExprs++
					return folded
				}
			}
		}
		if lFlt, ok1 := ex.Left.(*ast.FloatLit); ok1 {
			if rFlt, ok2 := ex.Right.(*ast.FloatLit); ok2 {
				if folded := foldFloatBinary(ex.Span, ex.Op, lFlt.Value, rFlt.Value); folded != nil {
					o.copyType(folded, ex)
					o.stats.FoldedExprs++
					return folded
				}
			}
		}
		if lBool, ok1 := ex.Left.(*ast.BoolLit); ok1 {
			if rBool, ok2 := ex.Right.(*ast.BoolLit); ok2 {
				if folded := foldBoolBinary(ex.Span, ex.Op, lBool.Value, rBool.Value); folded != nil {
					o.copyType(folded, ex)
					o.stats.FoldedExprs++
					return folded
				}
			}
		}

		// Algebraic simplifications for Int expressions
		if rInt, ok := ex.Right.(*ast.IntLit); ok {
			switch {
			case (ex.Op == "+" || ex.Op == "-") && rInt.Value == 0:
				o.stats.FoldedExprs++
				return ex.Left
			case ex.Op == "*" && rInt.Value == 1:
				o.stats.FoldedExprs++
				return ex.Left
			case ex.Op == "*" && rInt.Value == 0 && isPureExpr(ex.Left):
				res := &ast.IntLit{Span: ex.Span, Value: 0}
				o.copyType(res, ex)
				o.stats.FoldedExprs++
				return res
			case ex.Op == "/" && rInt.Value == 1:
				o.stats.FoldedExprs++
				return ex.Left
			}
		}
		if lInt, ok := ex.Left.(*ast.IntLit); ok {
			switch {
			case ex.Op == "+" && lInt.Value == 0:
				o.stats.FoldedExprs++
				return ex.Right
			case ex.Op == "*" && lInt.Value == 1:
				o.stats.FoldedExprs++
				return ex.Right
			case ex.Op == "*" && lInt.Value == 0 && isPureExpr(ex.Right):
				res := &ast.IntLit{Span: ex.Span, Value: 0}
				o.copyType(res, ex)
				o.stats.FoldedExprs++
				return res
			}
		}
		return ex

	case *ast.CallExpr:
		for i := range ex.Args {
			ex.Args[i] = o.optExpr(ex.Args[i])
		}
		return ex
	case *ast.IndexExpr:
		ex.Array = o.optExpr(ex.Array)
		ex.Index = o.optExpr(ex.Index)
		return ex
	case *ast.MemberExpr:
		ex.Object = o.optExpr(ex.Object)
		return ex
	case *ast.ArrayLit:
		for i := range ex.Elems {
			ex.Elems[i] = o.optExpr(ex.Elems[i])
		}
		return ex
	case *ast.StructLit:
		for i := range ex.Fields {
			ex.Fields[i].Value = o.optExpr(ex.Fields[i].Value)
		}
		return ex
	case *ast.CastExpr:
		ex.Expr = o.optExpr(ex.Expr)
		return ex
	case *ast.RangeExpr:
		ex.Start = o.optExpr(ex.Start)
		ex.End = o.optExpr(ex.End)
		return ex
	case *ast.AwaitExpr:
		ex.Expr = o.optExpr(ex.Expr)
		return ex
	}
	return e
}

func foldIntBinary(span diag.Span, op string, a, b int64) ast.Expr {
	switch op {
	case "+":
		return &ast.IntLit{Span: span, Value: a + b}
	case "-":
		return &ast.IntLit{Span: span, Value: a - b}
	case "*":
		return &ast.IntLit{Span: span, Value: a * b}
	case "/":
		if b == 0 {
			return nil
		}
		return &ast.IntLit{Span: span, Value: a / b}
	case "%":
		if b == 0 {
			return nil
		}
		return &ast.IntLit{Span: span, Value: a % b}
	case "==":
		return &ast.BoolLit{Span: span, Value: a == b}
	case "!=":
		return &ast.BoolLit{Span: span, Value: a != b}
	case "<":
		return &ast.BoolLit{Span: span, Value: a < b}
	case "<=":
		return &ast.BoolLit{Span: span, Value: a <= b}
	case ">":
		return &ast.BoolLit{Span: span, Value: a > b}
	case ">=":
		return &ast.BoolLit{Span: span, Value: a >= b}
	}
	return nil
}

func foldFloatBinary(span diag.Span, op string, a, b float64) ast.Expr {
	switch op {
	case "+":
		return &ast.FloatLit{Span: span, Value: a + b}
	case "-":
		return &ast.FloatLit{Span: span, Value: a - b}
	case "*":
		return &ast.FloatLit{Span: span, Value: a * b}
	case "/":
		if b == 0 {
			return nil
		}
		return &ast.FloatLit{Span: span, Value: a / b}
	case "==":
		return &ast.BoolLit{Span: span, Value: a == b}
	case "!=":
		return &ast.BoolLit{Span: span, Value: a != b}
	case "<":
		return &ast.BoolLit{Span: span, Value: a < b}
	case "<=":
		return &ast.BoolLit{Span: span, Value: a <= b}
	case ">":
		return &ast.BoolLit{Span: span, Value: a > b}
	case ">=":
		return &ast.BoolLit{Span: span, Value: a >= b}
	}
	return nil
}

func foldBoolBinary(span diag.Span, op string, a, b bool) ast.Expr {
	switch op {
	case "&&":
		return &ast.BoolLit{Span: span, Value: a && b}
	case "||":
		return &ast.BoolLit{Span: span, Value: a || b}
	case "==":
		return &ast.BoolLit{Span: span, Value: a == b}
	case "!=":
		return &ast.BoolLit{Span: span, Value: a != b}
	}
	return nil
}

func isPureExpr(e ast.Expr) bool {
	switch ex := e.(type) {
	case *ast.IntLit, *ast.FloatLit, *ast.BoolLit, *ast.CharLit, *ast.StringLit, *ast.IdentExpr:
		return true
	case *ast.UnaryExpr:
		return isPureExpr(ex.Operand)
	case *ast.BinaryExpr:
		return isPureExpr(ex.Left) && isPureExpr(ex.Right)
	case *ast.CastExpr:
		return isPureExpr(ex.Expr)
	default:
		return false
	}
}

func shouldInlineFn(fn *FuncItem) bool {
	if fn.Body == nil || len(fn.Body.Stmts) > 12 {
		return false
	}
	// Do not mark self-recursive functions inline
	return !blockCallsFn(fn.Body, fn.Name)
}

func blockCallsFn(b *ast.BlockStmt, name string) bool {
	if b == nil {
		return false
	}
	for _, s := range b.Stmts {
		if stmtCallsFn(s, name) {
			return true
		}
	}
	return false
}

func stmtCallsFn(s ast.Stmt, name string) bool {
	switch st := s.(type) {
	case *ast.LetStmt:
		return exprCallsFn(st.Init, name)
	case *ast.AssignStmt:
		return exprCallsFn(st.Value, name)
	case *ast.ReturnStmt:
		return exprCallsFn(st.Value, name)
	case *ast.ExprStmt:
		return exprCallsFn(st.Expr, name)
	case *ast.IfStmt:
		if exprCallsFn(st.Cond, name) || blockCallsFn(st.Then, name) {
			return true
		}
		if blk, ok := st.Else.(*ast.BlockStmt); ok {
			return blockCallsFn(blk, name)
		}
		if ifs, ok := st.Else.(*ast.IfStmt); ok {
			return stmtCallsFn(ifs, name)
		}
	case *ast.WhileStmt:
		return exprCallsFn(st.Cond, name) || blockCallsFn(st.Body, name)
	case *ast.ForStmt:
		return exprCallsFn(st.Iterable, name) || blockCallsFn(st.Body, name)
	}
	return false
}

func exprCallsFn(e ast.Expr, name string) bool {
	if e == nil {
		return false
	}
	switch ex := e.(type) {
	case *ast.CallExpr:
		if id, ok := ex.Callee.(*ast.IdentExpr); ok && id.Name == name {
			return true
		}
		for _, a := range ex.Args {
			if exprCallsFn(a, name) {
				return true
			}
		}
	case *ast.BinaryExpr:
		return exprCallsFn(ex.Left, name) || exprCallsFn(ex.Right, name)
	case *ast.UnaryExpr:
		return exprCallsFn(ex.Operand, name)
	case *ast.IndexExpr:
		return exprCallsFn(ex.Array, name) || exprCallsFn(ex.Index, name)
	case *ast.MemberExpr:
		return exprCallsFn(ex.Object, name)
	case *ast.CastExpr:
		return exprCallsFn(ex.Expr, name)
	}
	return false
}
