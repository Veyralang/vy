package tools

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/Veyralang/Veyra/bootstrap/internal/ast"
)

// GenerateModuleDoc renders Markdown API documentation from a parsed .vy AST.
func GenerateModuleDoc(prog *ast.Program) string {
	var sb strings.Builder
	base := filepath.Base(prog.File)
	fmt.Fprintf(&sb, "# Module `%s`\n\n", base)

	for _, decl := range prog.Decls {
		switch d := decl.(type) {
		case *ast.StructDecl:
			fmt.Fprintf(&sb, "## `struct %s`\n\n", d.Name)
			if d.Doc != "" {
				sb.WriteString(d.Doc + "\n\n")
			}
			if len(d.Fields) > 0 {
				sb.WriteString("| Field | Type |\n|---|---|\n")
				for _, f := range d.Fields {
					fmt.Fprintf(&sb, "| `%s` | `%s` |\n", f.Name, formatTypeExpr(f.Type))
				}
				sb.WriteString("\n")
			}
		case *ast.EnumDecl:
			fmt.Fprintf(&sb, "## `enum %s`\n\n", d.Name)
			if d.Doc != "" {
				sb.WriteString(d.Doc + "\n\n")
			}
			for _, v := range d.Variants {
				fmt.Fprintf(&sb, "- `%s`\n", v.Name)
			}
			sb.WriteString("\n")
		case *ast.FnDecl:
			if !d.Pub && d.Doc == "" {
				continue
			}
			var params []string
			for _, p := range d.Params {
				params = append(params, fmt.Sprintf("%s: %s", p.Name, formatTypeExpr(p.Type)))
			}
			ret := formatTypeExpr(d.ReturnType)
			fmt.Fprintf(&sb, "## `fn %s(%s) -> %s`\n\n", d.Name, strings.Join(params, ", "), ret)
			if d.Doc != "" {
				sb.WriteString(d.Doc + "\n\n")
			}
		case *ast.ConstDecl:
			fmt.Fprintf(&sb, "## `const %s: %s`\n\n", d.Name, formatTypeExpr(d.Type))
			if d.Doc != "" {
				sb.WriteString(d.Doc + "\n\n")
			}
		}
	}
	return sb.String()
}

func formatTypeExpr(te ast.TypeExpr) string {
	if te == nil {
		return "Void"
	}
	switch t := te.(type) {
	case *ast.NamedType:
		return t.Name
	case *ast.ArrayType:
		return "[" + formatTypeExpr(t.Elem) + "]"
	case *ast.OptionalType:
		return formatTypeExpr(t.Elem) + "?"
	case *ast.FnType:
		return "fn(...) -> " + formatTypeExpr(t.ReturnType)
	default:
		return "Unknown"
	}
}
