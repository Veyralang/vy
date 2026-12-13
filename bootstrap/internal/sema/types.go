package sema

import (
	"fmt"
	"strings"
)

// Type represents a resolved static type in Veyra.
type Type interface {
	String() string
	Equals(other Type) bool
}

// PrimKind enumerates primitive Veyra types.
type PrimKind int

const (
	PrimUnknown PrimKind = iota
	PrimVoid
	PrimBool
	PrimChar
	PrimInt
	PrimI8
	PrimI16
	PrimI32
	PrimI64
	PrimUInt
	PrimU8
	PrimU16
	PrimU32
	PrimU64
	PrimFloat
	PrimF32
	PrimF64
	PrimString
	PrimPtr
	PrimNone // literal `none` before contextual unification
)

type PrimType struct {
	Kind PrimKind
}

func (p *PrimType) String() string {
	switch p.Kind {
	case PrimVoid:
		return "Void"
	case PrimBool:
		return "Bool"
	case PrimChar:
		return "Char"
	case PrimInt:
		return "Int"
	case PrimI8:
		return "I8"
	case PrimI16:
		return "I16"
	case PrimI32:
		return "I32"
	case PrimI64:
		return "I64"
	case PrimUInt:
		return "UInt"
	case PrimU8:
		return "U8"
	case PrimU16:
		return "U16"
	case PrimU32:
		return "U32"
	case PrimU64:
		return "U64"
	case PrimFloat:
		return "Float"
	case PrimF32:
		return "F32"
	case PrimF64:
		return "F64"
	case PrimString:
		return "String"
	case PrimPtr:
		return "Ptr"
	case PrimNone:
		return "none"
	default:
		return "Unknown"
	}
}

func (p *PrimType) Equals(other Type) bool {
	if o, ok := other.(*PrimType); ok {
		if p.Kind == PrimInt && o.Kind == PrimI64 || p.Kind == PrimI64 && o.Kind == PrimInt {
			return true
		}
		if p.Kind == PrimUInt && o.Kind == PrimU64 || p.Kind == PrimU64 && o.Kind == PrimUInt {
			return true
		}
		if p.Kind == PrimFloat && o.Kind == PrimF64 || p.Kind == PrimF64 && o.Kind == PrimFloat {
			return true
		}
		return p.Kind == o.Kind
	}
	return false
}

var (
	TyUnknown = &PrimType{Kind: PrimUnknown}
	TyVoid    = &PrimType{Kind: PrimVoid}
	TyBool    = &PrimType{Kind: PrimBool}
	TyChar    = &PrimType{Kind: PrimChar}
	TyInt     = &PrimType{Kind: PrimInt}
	TyI8      = &PrimType{Kind: PrimI8}
	TyI16     = &PrimType{Kind: PrimI16}
	TyI32     = &PrimType{Kind: PrimI32}
	TyI64     = &PrimType{Kind: PrimI64}
	TyUInt    = &PrimType{Kind: PrimUInt}
	TyU8      = &PrimType{Kind: PrimU8}
	TyU16     = &PrimType{Kind: PrimU16}
	TyU32     = &PrimType{Kind: PrimU32}
	TyU64     = &PrimType{Kind: PrimU64}
	TyFloat   = &PrimType{Kind: PrimFloat}
	TyF32     = &PrimType{Kind: PrimF32}
	TyF64     = &PrimType{Kind: PrimF64}
	TyString  = &PrimType{Kind: PrimString}
	TyPtr     = &PrimType{Kind: PrimPtr}
	TyNone    = &PrimType{Kind: PrimNone}
)

func IsIntType(t Type) bool {
	p, ok := t.(*PrimType)
	if !ok {
		return false
	}
	switch p.Kind {
	case PrimInt, PrimI8, PrimI16, PrimI32, PrimI64, PrimUInt, PrimU8, PrimU16, PrimU32, PrimU64:
		return true
	}
	return false
}

func IsFloatType(t Type) bool {
	p, ok := t.(*PrimType)
	if !ok {
		return false
	}
	return p.Kind == PrimFloat || p.Kind == PrimF32 || p.Kind == PrimF64
}

func IsNumericType(t Type) bool {
	return IsIntType(t) || IsFloatType(t)
}

type ArrayType struct {
	Elem Type
}

func (a *ArrayType) String() string { return "[" + a.Elem.String() + "]" }
func (a *ArrayType) Equals(other Type) bool {
	if o, ok := other.(*ArrayType); ok {
		return a.Elem.Equals(o.Elem)
	}
	return false
}

type OptionalType struct {
	Elem Type
}

func (o *OptionalType) String() string { return o.Elem.String() + "?" }
func (o *OptionalType) Equals(other Type) bool {
	if ot, ok := other.(*OptionalType); ok {
		return o.Elem.Equals(ot.Elem)
	}
	return false
}

type StructField struct {
	Name string
	Type Type
}

type StructType struct {
	Name       string
	TypeParams []string
	Fields     []StructField
	Methods    map[string]*FnType
}

func (s *StructType) String() string { return s.Name }
func (s *StructType) Equals(other Type) bool {
	if o, ok := other.(*StructType); ok {
		return s.Name == o.Name
	}
	return false
}

func (s *StructType) FieldType(name string) (Type, bool) {
	for _, f := range s.Fields {
		if f.Name == name {
			return f.Type, true
		}
	}
	return nil, false
}

type EnumVariant struct {
	Name    string
	Payload []Type
}

type EnumType struct {
	Name       string
	TypeParams []string
	Variants   []EnumVariant
}

func (e *EnumType) String() string { return e.Name }
func (e *EnumType) Equals(other Type) bool {
	if o, ok := other.(*EnumType); ok {
		return e.Name == o.Name
	}
	return false
}

func (e *EnumType) FindVariant(name string) (EnumVariant, bool) {
	for _, v := range e.Variants {
		if v.Name == name {
			return v, true
		}
	}
	return EnumVariant{}, false
}

type FnType struct {
	TypeParams []string
	Params     []Type
	Return     Type
}

func (f *FnType) String() string {
	parts := make([]string, len(f.Params))
	for i, p := range f.Params {
		parts[i] = p.String()
	}
	return fmt.Sprintf("fn(%s) -> %s", strings.Join(parts, ", "), f.Return.String())
}

func (f *FnType) Equals(other Type) bool {
	o, ok := other.(*FnType)
	if !ok || len(f.Params) != len(o.Params) {
		return false
	}
	for i := range f.Params {
		if !f.Params[i].Equals(o.Params[i]) {
			return false
		}
	}
	return f.Return.Equals(o.Return)
}

type TypeParam struct {
	Name string
}

func (tp *TypeParam) String() string { return tp.Name }
func (tp *TypeParam) Equals(other Type) bool {
	if o, ok := other.(*TypeParam); ok {
		return tp.Name == o.Name
	}
	return false
}

type ModuleType struct {
	Name string
}

func (m *ModuleType) String() string { return "module " + m.Name }
func (m *ModuleType) Equals(other Type) bool {
	if o, ok := other.(*ModuleType); ok {
		return m.Name == o.Name
	}
	return false
}
