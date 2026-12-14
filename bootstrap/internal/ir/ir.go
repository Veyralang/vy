package ir

import (
	"fmt"

	"github.com/Veyralang/Veyra/bootstrap/internal/ast"
	"github.com/Veyralang/Veyra/bootstrap/internal/sema"
)

// Program is the lowered, validated Intermediate Representation of a Veyra build.
type Program struct {
	Structs   []*sema.StructType
	Enums     []*sema.EnumType
	Externs   []*ast.ExternFnDecl
	Consts    []*ConstItem
	Functions []*FuncItem
	Tests     []*TestItem
}

type ConstItem struct {
	Name  string
	Type  sema.Type
	Value ast.Expr
}

type FuncItem struct {
	Name       string
	Params     []ast.Param
	ParamTypes []sema.Type
	ReturnType sema.Type
	Body       *ast.BlockStmt
	IsGeneric  bool
	IsInline   bool
	TypeParams []string
}

type TestItem struct {
	Name   string
	FnName string
	Body   *ast.BlockStmt
}

// Lower transforms checked AST modules into a unified IR Program.
func Lower(mods []*sema.LoadedModule, checker *sema.Checker) *Program {
	prog := &Program{}
	seenStruct := map[string]bool{}
	seenEnum := map[string]bool{}
	seenExtern := map[string]bool{}
	seenConst := map[string]bool{}
	seenFn := map[string]bool{}
	testIdx := 0

	for _, m := range mods {
		for _, decl := range m.Program.Decls {
			switch d := decl.(type) {
			case *ast.StructDecl:
				if !seenStruct[d.Name] {
					seenStruct[d.Name] = true
					if st, ok := checker.Types[d.Name].(*sema.StructType); ok {
						prog.Structs = append(prog.Structs, st)
					}
				}
			case *ast.EnumDecl:
				if !seenEnum[d.Name] {
					seenEnum[d.Name] = true
					if et, ok := checker.Types[d.Name].(*sema.EnumType); ok {
						prog.Enums = append(prog.Enums, et)
					}
				}
			case *ast.ExternFnDecl:
				if !seenExtern[d.Name] {
					seenExtern[d.Name] = true
					prog.Externs = append(prog.Externs, d)
				}
			case *ast.ConstDecl:
				if !seenConst[d.Name] {
					seenConst[d.Name] = true
					sym, _ := checker.Global.Lookup(d.Name)
					prog.Consts = append(prog.Consts, &ConstItem{
						Name:  d.Name,
						Type:  sym.Type,
						Value: d.Value,
					})
				}
			case *ast.FnDecl:
				if !seenFn[d.Name] {
					seenFn[d.Name] = true
					sym, _ := checker.Global.Lookup(d.Name)
					fnTy := sym.Type.(*sema.FnType)
					prog.Functions = append(prog.Functions, &FuncItem{
						Name:       d.Name,
						Params:     d.Params,
						ParamTypes: fnTy.Params,
						ReturnType: fnTy.Return,
						Body:       d.Body,
						IsGeneric:  len(d.TypeParams) > 0,
						TypeParams: d.TypeParams,
					})
				}
			case *ast.ImplDecl:
				if st, ok := checker.Types[d.Target].(*sema.StructType); ok {
					for _, mDecl := range d.Methods {
						mangled := fmt.Sprintf("%s__%s", st.Name, mDecl.Name)
						if !seenFn[mangled] {
							seenFn[mangled] = true
							fnTy := st.Methods[mDecl.Name]
							prog.Functions = append(prog.Functions, &FuncItem{
								Name:       mangled,
								Params:     mDecl.Params,
								ParamTypes: fnTy.Params,
								ReturnType: fnTy.Return,
								Body:       mDecl.Body,
							})
						}
					}
				}
			case *ast.TestDecl:
				fnName := fmt.Sprintf("__veyra_test_%d", testIdx)
				testIdx++
				prog.Tests = append(prog.Tests, &TestItem{
					Name:   d.Name,
					FnName: fnName,
					Body:   d.Body,
				})
			}
		}
	}
	return prog
}

// Validate verifies structural invariants of the IR before code generation.
func Validate(prog *Program, testMode bool) error {
	if prog == nil {
		return fmt.Errorf("IR program is nil")
	}
	hasMain := false
	for _, fn := range prog.Functions {
		if fn.Name == "" {
			return fmt.Errorf("IR function has empty name")
		}
		if fn.ReturnType == nil {
			return fmt.Errorf("IR function %q has nil return type", fn.Name)
		}
		if fn.Body == nil {
			return fmt.Errorf("IR function %q has nil body", fn.Name)
		}
		if fn.Name == "main" {
			hasMain = true
		}
	}
	if !testMode && !hasMain {
		return fmt.Errorf("no 'main' function found in program")
	}
	return nil
}
