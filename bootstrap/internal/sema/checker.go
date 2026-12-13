package sema

import (
	"fmt"

	"github.com/Veyralang/Veyra/bootstrap/internal/ast"
	"github.com/Veyralang/Veyra/bootstrap/internal/diag"
)

// Symbol represents a named declaration in a lexical scope.
type Symbol struct {
	Name    string
	Type    Type
	Mutable bool
	IsConst bool
	Span    diag.Span
}

// Scope represents a lexical scope with an optional parent.
type Scope struct {
	Parent  *Scope
	Symbols map[string]*Symbol
}

func NewScope(parent *Scope) *Scope {
	return &Scope{
		Parent:  parent,
		Symbols: make(map[string]*Symbol),
	}
}

func (s *Scope) Define(sym *Symbol) bool {
	if _, exists := s.Symbols[sym.Name]; exists {
		return false
	}
	s.Symbols[sym.Name] = sym
	return true
}

func (s *Scope) Lookup(name string) (*Symbol, bool) {
	for cur := s; cur != nil; cur = cur.Parent {
		if sym, ok := cur.Symbols[name]; ok {
			return sym, true
		}
	}
	return nil, false
}

// CallKind distinguishes how a CallExpr should be lowered.
type CallKind int

const (
	CallNormal CallKind = iota
	CallBuiltin
	CallMethod
	CallEnumVariant
	CallArrayMethod
	CallStringMethod
)

// CallInfo records semantic resolution for a CallExpr.
type CallInfo struct {
	Kind       CallKind
	TargetName string
	EnumType   *EnumType
	VariantIdx int
	StructType *StructType
	ReturnType Type
}

// Checker performs name resolution and static type checking across loaded modules.
type Checker struct {
	Diags       *diag.Bag
	Global      *Scope
	Types       map[string]Type
	ExprTypes   map[ast.Expr]Type
	CallInfos   map[*ast.CallExpr]*CallInfo
	CurrentFn   *FnType
	LoopDepth   int
	TypeParams  map[string]*TypeParam
	ConstValues map[string]ast.Expr
}

// NewChecker initializes a Checker with built-in types and core functions.
func NewChecker(diags *diag.Bag) *Checker {
	c := &Checker{
		Diags:       diags,
		Global:      NewScope(nil),
		Types:       make(map[string]Type),
		ExprTypes:   make(map[ast.Expr]Type),
		CallInfos:   make(map[*ast.CallExpr]*CallInfo),
		TypeParams:  make(map[string]*TypeParam),
		ConstValues: make(map[string]ast.Expr),
	}
	c.registerBuiltins()
	return c
}

func (c *Checker) registerBuiltins() {
	prims := map[string]Type{
		"Int":    TyInt,
		"I8":     TyI8,
		"I16":    TyI16,
		"I32":    TyI32,
		"I64":    TyI64,
		"UInt":   TyUInt,
		"U8":     TyU8,
		"U16":    TyU16,
		"U32":    TyU32,
		"U64":    TyU64,
		"Float":  TyFloat,
		"F32":    TyF32,
		"F64":    TyF64,
		"Bool":   TyBool,
		"Char":   TyChar,
		"String": TyString,
		"Void":   TyVoid,
		"Ptr":    TyPtr,
	}
	for name, ty := range prims {
		c.Types[name] = ty
	}

	builtins := []struct {
		name string
		fn   *FnType
	}{
		{"print", &FnType{Params: []Type{TyUnknown}, Return: TyVoid}},
		{"println", &FnType{Params: []Type{TyUnknown}, Return: TyVoid}},
		{"assert", &FnType{Params: []Type{TyBool, TyString}, Return: TyVoid}},
		{"panic", &FnType{Params: []Type{TyString}, Return: TyVoid}},
		{"len", &FnType{Params: []Type{TyUnknown}, Return: TyInt}},
		{"cstr", &FnType{Params: []Type{TyString}, Return: TyPtr}},
		{"to_string", &FnType{Params: []Type{TyUnknown}, Return: TyString}},
	}
	for _, b := range builtins {
		c.Global.Define(&Symbol{Name: b.name, Type: b.fn})
	}
}

// CheckModules validates all loaded modules in order.
func (c *Checker) CheckModules(mods []*LoadedModule) {
	// Pass 1: register all type declarations (structs, enums)
	for _, m := range mods {
		for _, decl := range m.Program.Decls {
			switch d := decl.(type) {
			case *ast.StructDecl:
				if _, exists := c.Types[d.Name]; exists {
					c.Diags.AddError("E0300", d.Span, fmt.Sprintf("duplicate type declaration %q", d.Name))
					continue
				}
				c.Types[d.Name] = &StructType{
					Name:       d.Name,
					TypeParams: d.TypeParams,
					Methods:    make(map[string]*FnType),
				}
			case *ast.EnumDecl:
				if _, exists := c.Types[d.Name]; exists {
					c.Diags.AddError("E0300", d.Span, fmt.Sprintf("duplicate type declaration %q", d.Name))
					continue
				}
				c.Types[d.Name] = &EnumType{
					Name:       d.Name,
					TypeParams: d.TypeParams,
				}
			}
		}
	}

	// Pass 1b: resolve struct fields, enum variants, functions, externs, consts, impl signatures
	for _, m := range mods {
		for _, decl := range m.Program.Decls {
			switch d := decl.(type) {
			case *ast.StructDecl:
				st := c.Types[d.Name].(*StructType)
				c.pushTypeParams(d.TypeParams)
				seen := map[string]bool{}
				for _, f := range d.Fields {
					if seen[f.Name] {
						c.Diags.AddError("E0301", f.Span, fmt.Sprintf("duplicate field %q in struct %s", f.Name, d.Name))
						continue
					}
					seen[f.Name] = true
					st.Fields = append(st.Fields, StructField{
						Name: f.Name,
						Type: c.resolveTypeExpr(f.Type),
					})
				}
				c.popTypeParams()
			case *ast.EnumDecl:
				et := c.Types[d.Name].(*EnumType)
				c.pushTypeParams(d.TypeParams)
				seen := map[string]bool{}
				for _, v := range d.Variants {
					if seen[v.Name] {
						c.Diags.AddError("E0302", v.Span, fmt.Sprintf("duplicate variant %q in enum %s", v.Name, d.Name))
						continue
					}
					seen[v.Name] = true
					var payload []Type
					for _, pt := range v.Payload {
						payload = append(payload, c.resolveTypeExpr(pt))
					}
					et.Variants = append(et.Variants, EnumVariant{
						Name:    v.Name,
						Payload: payload,
					})
				}
				c.popTypeParams()
			case *ast.ConstDecl:
				var ty Type = TyUnknown
				if d.Type != nil {
					ty = c.resolveTypeExpr(d.Type)
				}
				if !c.Global.Define(&Symbol{Name: d.Name, Type: ty, IsConst: true, Span: d.Span}) {
					c.Diags.AddError("E0303", d.Span, fmt.Sprintf("duplicate declaration %q", d.Name))
				}
				c.ConstValues[d.Name] = d.Value
			case *ast.ExternFnDecl:
				fnTy := c.resolveExternFnSig(d)
				if !c.Global.Define(&Symbol{Name: d.Name, Type: fnTy, Span: d.Span}) {
					c.Diags.AddError("E0303", d.Span, fmt.Sprintf("duplicate function declaration %q", d.Name))
				}
			case *ast.FnDecl:
				fnTy := c.resolveFnSig(d, nil)
				if !c.Global.Define(&Symbol{Name: d.Name, Type: fnTy, Span: d.Span}) {
					c.Diags.AddError("E0303", d.Span, fmt.Sprintf("duplicate function declaration %q", d.Name))
				}
			case *ast.ImplDecl:
				ty, ok := c.Types[d.Target]
				if !ok {
					c.Diags.AddError("E0304", d.Span, fmt.Sprintf("impl target %q is not a defined type", d.Target))
					continue
				}
				st, ok := ty.(*StructType)
				if !ok {
					c.Diags.AddError("E0304", d.Span, fmt.Sprintf("impl target %q must be a struct", d.Target))
					continue
				}
				for _, mDecl := range d.Methods {
					fnTy := c.resolveFnSig(mDecl, st)
					if _, exists := st.Methods[mDecl.Name]; exists {
						c.Diags.AddError("E0303", mDecl.Span, fmt.Sprintf("duplicate method %q on %s", mDecl.Name, st.Name))
						continue
					}
					st.Methods[mDecl.Name] = fnTy
				}
			}
		}
	}

	// Pass 2: type-check consts, functions, impl methods, and tests
	for _, m := range mods {
		for _, decl := range m.Program.Decls {
			switch d := decl.(type) {
			case *ast.ConstDecl:
				valTy := c.checkExpr(d.Value, c.Global)
				sym, _ := c.Global.Lookup(d.Name)
				if d.Type == nil {
					sym.Type = valTy
				} else if !c.assignable(sym.Type, valTy) {
					c.Diags.AddError("E0310", d.Span, fmt.Sprintf("cannot assign %s to const %s of type %s", valTy, d.Name, sym.Type))
				}
			case *ast.FnDecl:
				c.checkFnDecl(d, nil)
			case *ast.ImplDecl:
				if ty, ok := c.Types[d.Target].(*StructType); ok {
					for _, mDecl := range d.Methods {
						c.checkFnDecl(mDecl, ty)
					}
				}
			case *ast.TestDecl:
				prevFn := c.CurrentFn
				c.CurrentFn = &FnType{Return: TyVoid}
				c.checkBlock(d.Body, NewScope(c.Global))
				c.CurrentFn = prevFn
			}
		}
	}
}

func (c *Checker) pushTypeParams(params []string) {
	c.TypeParams = make(map[string]*TypeParam)
	for _, p := range params {
		c.TypeParams[p] = &TypeParam{Name: p}
	}
}

func (c *Checker) popTypeParams() {
	c.TypeParams = make(map[string]*TypeParam)
}

func (c *Checker) resolveTypeExpr(te ast.TypeExpr) Type {
	if te == nil {
		return TyVoid
	}
	switch t := te.(type) {
	case *ast.NamedType:
		if tp, ok := c.TypeParams[t.Name]; ok {
			return tp
		}
		if ty, ok := c.Types[t.Name]; ok {
			return ty
		}
		c.Diags.AddError("E0305", t.Span, fmt.Sprintf("unknown type %q", t.Name))
		return TyUnknown
	case *ast.ArrayType:
		return &ArrayType{Elem: c.resolveTypeExpr(t.Elem)}
	case *ast.OptionalType:
		return &OptionalType{Elem: c.resolveTypeExpr(t.Elem)}
	case *ast.FnType:
		var params []Type
		for _, pt := range t.Params {
			params = append(params, c.resolveTypeExpr(pt))
		}
		return &FnType{Params: params, Return: c.resolveTypeExpr(t.ReturnType)}
	default:
		return TyUnknown
	}
}

func (c *Checker) resolveExternFnSig(d *ast.ExternFnDecl) *FnType {
	var params []Type
	for _, p := range d.Params {
		params = append(params, c.resolveTypeExpr(p.Type))
	}
	ret := c.resolveTypeExpr(d.ReturnType)
	return &FnType{Params: params, Return: ret}
}

func (c *Checker) resolveFnSig(d *ast.FnDecl, selfType *StructType) *FnType {
	c.pushTypeParams(d.TypeParams)
	defer c.popTypeParams()
	var params []Type
	for _, p := range d.Params {
		if p.Name == "self" && p.Type == nil && selfType != nil {
			params = append(params, selfType)
		} else {
			params = append(params, c.resolveTypeExpr(p.Type))
		}
	}
	ret := c.resolveTypeExpr(d.ReturnType)
	return &FnType{TypeParams: d.TypeParams, Params: params, Return: ret}
}

func (c *Checker) checkFnDecl(d *ast.FnDecl, selfType *StructType) {
	c.pushTypeParams(d.TypeParams)
	defer c.popTypeParams()

	var fnTy *FnType
	if selfType != nil {
		fnTy = selfType.Methods[d.Name]
	} else {
		sym, _ := c.Global.Lookup(d.Name)
		fnTy = sym.Type.(*FnType)
	}

	prevFn := c.CurrentFn
	c.CurrentFn = fnTy
	scope := NewScope(c.Global)
	for i, p := range d.Params {
		pTy := fnTy.Params[i]
		if !scope.Define(&Symbol{Name: p.Name, Type: pTy, Mutable: false, Span: p.Span}) {
			c.Diags.AddError("E0306", p.Span, fmt.Sprintf("duplicate parameter %q", p.Name))
		}
	}

	c.checkBlock(d.Body, scope)

	if !fnTy.Return.Equals(TyVoid) && !blockAlwaysReturns(d.Body) {
		c.Diags.AddError("E0307", d.Span, fmt.Sprintf("function %q has return type %s but does not return a value on all paths", d.Name, fnTy.Return))
	}
	c.CurrentFn = prevFn
}

func blockAlwaysReturns(b *ast.BlockStmt) bool {
	if b == nil {
		return false
	}
	for _, s := range b.Stmts {
		switch st := s.(type) {
		case *ast.ReturnStmt:
			return true
		case *ast.IfStmt:
			if st.Else != nil {
				thenRet := blockAlwaysReturns(st.Then)
				var elseRet bool
				switch eb := st.Else.(type) {
				case *ast.BlockStmt:
					elseRet = blockAlwaysReturns(eb)
				case *ast.IfStmt:
					elseRet = blockAlwaysReturns(&ast.BlockStmt{Stmts: []ast.Stmt{eb}})
				}
				if thenRet && elseRet {
					return true
				}
			}
		}
	}
	return false
}

func (c *Checker) checkBlock(b *ast.BlockStmt, scope *Scope) {
	if b == nil {
		return
	}
	for _, s := range b.Stmts {
		c.checkStmt(s, scope)
	}
}

func (c *Checker) checkStmt(s ast.Stmt, scope *Scope) {
	switch st := s.(type) {
	case *ast.LetStmt:
		initTy := c.checkExpr(st.Init, scope)
		var declTy Type
		if st.Type != nil {
			declTy = c.resolveTypeExpr(st.Type)
			if !c.assignable(declTy, initTy) {
				c.Diags.AddError("E0310", st.Span, fmt.Sprintf("cannot assign %s to variable %q of type %s", initTy, st.Name, declTy))
			}
		} else {
			if initTy.Equals(TyNone) {
				c.Diags.AddError("E0311", st.Span, fmt.Sprintf("cannot infer type of %q from 'none'; add an explicit type annotation", st.Name))
				declTy = TyUnknown
			} else {
				declTy = initTy
			}
		}
		if !scope.Define(&Symbol{Name: st.Name, Type: declTy, Mutable: st.Mutable, Span: st.Span}) {
			c.Diags.AddError("E0308", st.Span, fmt.Sprintf("variable %q already declared in this scope", st.Name))
		}
	case *ast.AssignStmt:
		targetTy := c.checkExpr(st.Target, scope)
		valTy := c.checkExpr(st.Value, scope)
		if id, ok := st.Target.(*ast.IdentExpr); ok {
			if sym, found := scope.Lookup(id.Name); found && !sym.Mutable {
				c.Diags.AddError("E0312", st.Span, fmt.Sprintf("cannot assign to immutable variable %q (use 'var' to declare mutable variables)", id.Name))
			}
		}
		if st.Op != "=" {
			if !IsNumericType(targetTy) || !c.assignable(targetTy, valTy) {
				c.Diags.AddError("E0313", st.Span, fmt.Sprintf("invalid compound assignment %s between %s and %s", st.Op, targetTy, valTy))
			}
		} else if !c.assignable(targetTy, valTy) {
			c.Diags.AddError("E0310", st.Span, fmt.Sprintf("cannot assign %s to %s", valTy, targetTy))
		}
	case *ast.ReturnStmt:
		if st.Value == nil {
			if c.CurrentFn != nil && !c.CurrentFn.Return.Equals(TyVoid) {
				c.Diags.AddError("E0314", st.Span, fmt.Sprintf("missing return value (expected %s)", c.CurrentFn.Return))
			}
		} else {
			valTy := c.checkExpr(st.Value, scope)
			if c.CurrentFn != nil && !c.assignable(c.CurrentFn.Return, valTy) {
				c.Diags.AddError("E0315", st.Span, fmt.Sprintf("return type mismatch: expected %s, got %s", c.CurrentFn.Return, valTy))
			}
		}
	case *ast.IfStmt:
		condTy := c.checkExpr(st.Cond, scope)
		if !condTy.Equals(TyBool) && !condTy.Equals(TyUnknown) {
			c.Diags.AddError("E0316", st.Cond.NodeSpan(), fmt.Sprintf("if condition must be Bool, got %s", condTy))
		}
		c.checkBlock(st.Then, NewScope(scope))
		if st.Else != nil {
			switch eb := st.Else.(type) {
			case *ast.BlockStmt:
				c.checkBlock(eb, NewScope(scope))
			case *ast.IfStmt:
				c.checkStmt(eb, scope)
			}
		}
	case *ast.WhileStmt:
		condTy := c.checkExpr(st.Cond, scope)
		if !condTy.Equals(TyBool) && !condTy.Equals(TyUnknown) {
			c.Diags.AddError("E0316", st.Cond.NodeSpan(), fmt.Sprintf("while condition must be Bool, got %s", condTy))
		}
		c.LoopDepth++
		c.checkBlock(st.Body, NewScope(scope))
		c.LoopDepth--
	case *ast.ForStmt:
		iterTy := c.checkExpr(st.Iterable, scope)
		var elemTy Type = TyInt
		if _, ok := st.Iterable.(*ast.RangeExpr); ok {
			elemTy = TyInt
		} else if arr, ok := iterTy.(*ArrayType); ok {
			elemTy = arr.Elem
		} else if !iterTy.Equals(TyUnknown) {
			c.Diags.AddError("E0317", st.Iterable.NodeSpan(), fmt.Sprintf("for loop expects range or array, got %s", iterTy))
		}
		loopScope := NewScope(scope)
		loopScope.Define(&Symbol{Name: st.VarName, Type: elemTy, Mutable: false, Span: st.Span})
		c.LoopDepth++
		c.checkBlock(st.Body, loopScope)
		c.LoopDepth--
	case *ast.MatchStmt:
		subjTy := c.checkExpr(st.Subject, scope)
		enumTy, isEnum := subjTy.(*EnumType)
		for _, arm := range st.Arms {
			armScope := NewScope(scope)
			if arm.VariantName != "_" && isEnum {
				v, ok := enumTy.FindVariant(arm.VariantName)
				if !ok {
					c.Diags.AddError("E0318", arm.Span, fmt.Sprintf("enum %s has no variant %q", enumTy.Name, arm.VariantName))
				} else {
					if len(arm.Bindings) > len(v.Payload) {
						c.Diags.AddError("E0319", arm.Span, fmt.Sprintf("too many bindings for variant %s.%s", enumTy.Name, v.Name))
					}
					for i, b := range arm.Bindings {
						if i < len(v.Payload) {
							armScope.Define(&Symbol{Name: b, Type: v.Payload[i], Span: arm.Span})
						}
					}
				}
			}
			c.checkBlock(arm.Body, armScope)
		}
	case *ast.BreakStmt, *ast.ContinueStmt:
		if c.LoopDepth == 0 {
			c.Diags.AddError("E0320", st.NodeSpan(), "break/continue used outside of a loop")
		}
	case *ast.ExprStmt:
		c.checkExpr(st.Expr, scope)
	}
}

func (c *Checker) checkExpr(e ast.Expr, scope *Scope) Type {
	if e == nil {
		return TyVoid
	}
	ty := c.checkExprInner(e, scope)
	c.ExprTypes[e] = ty
	return ty
}

func (c *Checker) checkExprInner(e ast.Expr, scope *Scope) Type {
	switch ex := e.(type) {
	case *ast.IntLit:
		return TyInt
	case *ast.FloatLit:
		return TyFloat
	case *ast.StringLit:
		return TyString
	case *ast.CharLit:
		return TyChar
	case *ast.BoolLit:
		return TyBool
	case *ast.NoneLit:
		return TyNone
	case *ast.IdentExpr:
		if sym, ok := scope.Lookup(ex.Name); ok {
			return sym.Type
		}
		if ty, ok := c.Types[ex.Name]; ok {
			return ty
		}
		c.Diags.AddError("E0321", ex.Span, fmt.Sprintf("undefined identifier %q", ex.Name))
		return TyUnknown
	case *ast.RangeExpr:
		sTy := c.checkExpr(ex.Start, scope)
		eTy := c.checkExpr(ex.End, scope)
		if !IsIntType(sTy) && !sTy.Equals(TyUnknown) {
			c.Diags.AddError("E0322", ex.Start.NodeSpan(), "range start must be an integer")
		}
		if !IsIntType(eTy) && !eTy.Equals(TyUnknown) {
			c.Diags.AddError("E0322", ex.End.NodeSpan(), "range end must be an integer")
		}
		return &ArrayType{Elem: TyInt}
	case *ast.ArrayLit:
		if len(ex.Elems) == 0 {
			return &ArrayType{Elem: TyUnknown}
		}
		firstTy := c.checkExpr(ex.Elems[0], scope)
		for i := 1; i < len(ex.Elems); i++ {
			t := c.checkExpr(ex.Elems[i], scope)
			if !c.assignable(firstTy, t) {
				c.Diags.AddError("E0323", ex.Elems[i].NodeSpan(), fmt.Sprintf("array element type mismatch: expected %s, got %s", firstTy, t))
			}
		}
		return &ArrayType{Elem: firstTy}
	case *ast.StructLit:
		ty, ok := c.Types[ex.TypeName]
		if !ok {
			c.Diags.AddError("E0324", ex.Span, fmt.Sprintf("unknown struct %q", ex.TypeName))
			return TyUnknown
		}
		st, ok := ty.(*StructType)
		if !ok {
			c.Diags.AddError("E0324", ex.Span, fmt.Sprintf("%q is not a struct", ex.TypeName))
			return TyUnknown
		}
		provided := map[string]bool{}
		for _, f := range ex.Fields {
			provided[f.Name] = true
			valTy := c.checkExpr(f.Value, scope)
			expected, found := st.FieldType(f.Name)
			if !found {
				c.Diags.AddError("E0325", f.Span, fmt.Sprintf("struct %s has no field %q", st.Name, f.Name))
				continue
			}
			if !c.assignable(expected, valTy) {
				c.Diags.AddError("E0326", f.Span, fmt.Sprintf("field %s.%s expects %s, got %s", st.Name, f.Name, expected, valTy))
			}
		}
		for _, sf := range st.Fields {
			if !provided[sf.Name] {
				c.Diags.AddError("E0327", ex.Span, fmt.Sprintf("missing field %q in %s literal", sf.Name, st.Name))
			}
		}
		return st
	case *ast.MemberExpr:
		objTy := c.checkExpr(ex.Object, scope)
		switch ot := objTy.(type) {
		case *StructType:
			if ft, ok := ot.FieldType(ex.Field); ok {
				return ft
			}
			if mt, ok := ot.Methods[ex.Field]; ok {
				return mt
			}
			c.Diags.AddError("E0328", ex.Span, fmt.Sprintf("struct %s has no field or method %q", ot.Name, ex.Field))
			return TyUnknown
		case *EnumType:
			if v, ok := ot.FindVariant(ex.Field); ok {
				if len(v.Payload) == 0 {
					return ot
				}
				return &FnType{Params: v.Payload, Return: ot}
			}
			c.Diags.AddError("E0328", ex.Span, fmt.Sprintf("enum %s has no variant %q", ot.Name, ex.Field))
			return TyUnknown
		case *ArrayType:
			if ex.Field == "len" || ex.Field == "push" {
				return TyUnknown
			}
		case *PrimType:
			if ot.Kind == PrimString && (ex.Field == "len" || ex.Field == "contains") {
				return TyUnknown
			}
		}
		return TyUnknown
	case *ast.IndexExpr:
		arrTy := c.checkExpr(ex.Array, scope)
		idxTy := c.checkExpr(ex.Index, scope)
		if !IsIntType(idxTy) && !idxTy.Equals(TyUnknown) {
			c.Diags.AddError("E0329", ex.Index.NodeSpan(), fmt.Sprintf("array index must be an integer, got %s", idxTy))
		}
		if at, ok := arrTy.(*ArrayType); ok {
			return at.Elem
		}
		if arrTy.Equals(TyString) {
			return TyChar
		}
		if !arrTy.Equals(TyUnknown) {
			c.Diags.AddError("E0330", ex.Array.NodeSpan(), fmt.Sprintf("cannot index type %s", arrTy))
		}
		return TyUnknown
	case *ast.UnaryExpr:
		opTy := c.checkExpr(ex.Operand, scope)
		switch ex.Op {
		case "-":
			if !IsNumericType(opTy) && !opTy.Equals(TyUnknown) {
				c.Diags.AddError("E0331", ex.Span, fmt.Sprintf("unary '-' requires numeric operand, got %s", opTy))
			}
			return opTy
		case "!":
			if !opTy.Equals(TyBool) && !opTy.Equals(TyUnknown) {
				c.Diags.AddError("E0331", ex.Span, fmt.Sprintf("unary '!' requires Bool operand, got %s", opTy))
			}
			return TyBool
		}
		return opTy
	case *ast.BinaryExpr:
		lTy := c.checkExpr(ex.Left, scope)
		rTy := c.checkExpr(ex.Right, scope)
		switch ex.Op {
		case "+", "-", "*", "/", "%":
			if ex.Op == "+" && lTy.Equals(TyString) && rTy.Equals(TyString) {
				return TyString
			}
			if !IsNumericType(lTy) && !lTy.Equals(TyUnknown) {
				c.Diags.AddError("E0332", ex.Span, fmt.Sprintf("operator %s requires numeric operands, got %s and %s", ex.Op, lTy, rTy))
				return TyUnknown
			}
			if !lTy.Equals(rTy) && !lTy.Equals(TyUnknown) && !rTy.Equals(TyUnknown) {
				c.Diags.AddError("E0332", ex.Span, fmt.Sprintf("type mismatch in %s: %s vs %s", ex.Op, lTy, rTy))
			}
			return lTy
		case "==", "!=":
			if !c.assignable(lTy, rTy) && !c.assignable(rTy, lTy) {
				c.Diags.AddError("E0332", ex.Span, fmt.Sprintf("cannot compare %s and %s", lTy, rTy))
			}
			return TyBool
		case "<", "<=", ">", ">=":
			if !IsNumericType(lTy) && !lTy.Equals(TyChar) && !lTy.Equals(TyUnknown) {
				c.Diags.AddError("E0332", ex.Span, fmt.Sprintf("comparison %s requires numeric or Char operands, got %s", ex.Op, lTy))
			}
			return TyBool
		case "&&", "||":
			if (!lTy.Equals(TyBool) && !lTy.Equals(TyUnknown)) || (!rTy.Equals(TyBool) && !rTy.Equals(TyUnknown)) {
				c.Diags.AddError("E0332", ex.Span, fmt.Sprintf("logical %s requires Bool operands", ex.Op))
			}
			return TyBool
		}
		return TyUnknown
	case *ast.CastExpr:
		c.checkExpr(ex.Expr, scope)
		return c.resolveTypeExpr(ex.Target)
	case *ast.AwaitExpr:
		return c.checkExpr(ex.Expr, scope)
	case *ast.FnExpr:
		var params []Type
		fnScope := NewScope(scope)
		for _, p := range ex.Params {
			pt := c.resolveTypeExpr(p.Type)
			params = append(params, pt)
			fnScope.Define(&Symbol{Name: p.Name, Type: pt, Span: p.Span})
		}
		ret := c.resolveTypeExpr(ex.ReturnType)
		prev := c.CurrentFn
		c.CurrentFn = &FnType{Params: params, Return: ret}
		c.checkBlock(ex.Body, fnScope)
		c.CurrentFn = prev
		return &FnType{Params: params, Return: ret}
	case *ast.CallExpr:
		return c.checkCallExpr(ex, scope)
	}
	return TyUnknown
}

func (c *Checker) checkCallExpr(ex *ast.CallExpr, scope *Scope) Type {
	// Check for MemberExpr calls: enum variant, struct method, array/string method
	if mem, ok := ex.Callee.(*ast.MemberExpr); ok {
		objTy := c.checkExpr(mem.Object, scope)
		if et, ok := objTy.(*EnumType); ok {
			v, found := et.FindVariant(mem.Field)
			if !found {
				c.Diags.AddError("E0328", ex.Span, fmt.Sprintf("enum %s has no variant %q", et.Name, mem.Field))
				return TyUnknown
			}
			if len(ex.Args) != len(v.Payload) {
				c.Diags.AddError("E0333", ex.Span, fmt.Sprintf("variant %s.%s expects %d args, got %d", et.Name, v.Name, len(v.Payload), len(ex.Args)))
			}
			for i, arg := range ex.Args {
				argTy := c.checkExpr(arg, scope)
				if i < len(v.Payload) && !c.assignable(v.Payload[i], argTy) {
					c.Diags.AddError("E0334", arg.NodeSpan(), fmt.Sprintf("argument %d expects %s, got %s", i+1, v.Payload[i], argTy))
				}
			}
			vIdx := 0
			for i, vv := range et.Variants {
				if vv.Name == v.Name {
					vIdx = i
					break
				}
			}
			c.CallInfos[ex] = &CallInfo{
				Kind:       CallEnumVariant,
				TargetName: v.Name,
				EnumType:   et,
				VariantIdx: vIdx,
				ReturnType: et,
			}
			return et
		}

		if st, ok := objTy.(*StructType); ok {
			if mt, ok := st.Methods[mem.Field]; ok {
				hasSelf := len(mt.Params) > 0 && mt.Params[0].Equals(st)
				expectedArgs := mt.Params
				if hasSelf {
					expectedArgs = mt.Params[1:]
				}
				if len(ex.Args) != len(expectedArgs) {
					c.Diags.AddError("E0333", ex.Span, fmt.Sprintf("method %s.%s expects %d args, got %d", st.Name, mem.Field, len(expectedArgs), len(ex.Args)))
				}
				for i, arg := range ex.Args {
					argTy := c.checkExpr(arg, scope)
					if i < len(expectedArgs) && !c.assignable(expectedArgs[i], argTy) {
						c.Diags.AddError("E0334", arg.NodeSpan(), fmt.Sprintf("argument %d expects %s, got %s", i+1, expectedArgs[i], argTy))
					}
				}
				c.CallInfos[ex] = &CallInfo{
					Kind:       CallMethod,
					TargetName: mem.Field,
					StructType: st,
					ReturnType: mt.Return,
				}
				return mt.Return
			}
		}

		if at, ok := objTy.(*ArrayType); ok {
			if mem.Field == "len" {
				c.CallInfos[ex] = &CallInfo{Kind: CallArrayMethod, TargetName: "len", ReturnType: TyInt}
				return TyInt
			}
			if mem.Field == "push" {
				if len(ex.Args) != 1 {
					c.Diags.AddError("E0333", ex.Span, "array.push expects 1 argument")
				} else {
					argTy := c.checkExpr(ex.Args[0], scope)
					if !c.assignable(at.Elem, argTy) {
						c.Diags.AddError("E0334", ex.Args[0].NodeSpan(), fmt.Sprintf("array.push expects %s, got %s", at.Elem, argTy))
					}
				}
				c.CallInfos[ex] = &CallInfo{Kind: CallArrayMethod, TargetName: "push", ReturnType: TyVoid}
				return TyVoid
			}
		}

		if objTy.Equals(TyString) && mem.Field == "len" {
			c.CallInfos[ex] = &CallInfo{Kind: CallStringMethod, TargetName: "len", ReturnType: TyInt}
			return TyInt
		}
	}

	// Normal or builtin function call
	if id, ok := ex.Callee.(*ast.IdentExpr); ok {
		sym, found := scope.Lookup(id.Name)
		if !found {
			c.Diags.AddError("E0335", id.Span, fmt.Sprintf("undefined function %q", id.Name))
			for _, arg := range ex.Args {
				c.checkExpr(arg, scope)
			}
			return TyUnknown
		}
		fnTy, ok := sym.Type.(*FnType)
		if !ok {
			c.Diags.AddError("E0336", id.Span, fmt.Sprintf("%q is not a function", id.Name))
			return TyUnknown
		}
		if len(ex.Args) != len(fnTy.Params) {
			c.Diags.AddError("E0333", ex.Span, fmt.Sprintf("function %q expects %d arguments, got %d", id.Name, len(fnTy.Params), len(ex.Args)))
		}

		// Generic type parameter unification
		subst := map[string]Type{}
		for i, arg := range ex.Args {
			argTy := c.checkExpr(arg, scope)
			if i < len(fnTy.Params) {
				paramTy := fnTy.Params[i]
				if tp, isTP := paramTy.(*TypeParam); isTP {
					if bound, exists := subst[tp.Name]; exists {
						if !c.assignable(bound, argTy) {
							c.Diags.AddError("E0334", arg.NodeSpan(), fmt.Sprintf("generic type parameter %s bound to %s, got %s", tp.Name, bound, argTy))
						}
					} else {
						subst[tp.Name] = argTy
					}
				} else if !paramTy.Equals(TyUnknown) && !c.assignable(paramTy, argTy) {
					c.Diags.AddError("E0334", arg.NodeSpan(), fmt.Sprintf("argument %d of %q expects %s, got %s", i+1, id.Name, paramTy, argTy))
				}
			}
		}

		retTy := fnTy.Return
		if tp, isTP := retTy.(*TypeParam); isTP {
			if bound, exists := subst[tp.Name]; exists {
				retTy = bound
			}
		}
		kind := CallNormal
		if id.Name == "print" || id.Name == "println" || id.Name == "assert" || id.Name == "panic" || id.Name == "len" || id.Name == "cstr" || id.Name == "to_string" {
			kind = CallBuiltin
		}
		c.CallInfos[ex] = &CallInfo{
			Kind:       kind,
			TargetName: id.Name,
			ReturnType: retTy,
		}
		return retTy
	}

	calleeTy := c.checkExpr(ex.Callee, scope)
	for _, arg := range ex.Args {
		c.checkExpr(arg, scope)
	}
	if fnTy, ok := calleeTy.(*FnType); ok {
		return fnTy.Return
	}
	return TyUnknown
}

func (c *Checker) assignable(target, value Type) bool {
	if target == nil || value == nil {
		return false
	}
	if target.Equals(TyUnknown) || value.Equals(TyUnknown) {
		return true
	}
	if _, ok := target.(*TypeParam); ok {
		return true
	}
	if opt, ok := target.(*OptionalType); ok {
		if value.Equals(TyNone) {
			return true
		}
		if c.assignable(opt.Elem, value) {
			return true
		}
	}
	if tArr, ok := target.(*ArrayType); ok {
		if vArr, ok := value.(*ArrayType); ok && vArr.Elem.Equals(TyUnknown) {
			return true
		}
		_ = tArr
	}
	return target.Equals(value)
}
