package ast

import "github.com/Veyralang/Veyra/bootstrap/internal/diag"

// Node is the base interface for all AST nodes.
type Node interface {
	NodeSpan() diag.Span
}

// Program represents a parsed .vy source file.
type Program struct {
	File    string
	Imports []*ImportDecl
	Decls   []Decl
}

// Decl represents a top-level declaration.
type Decl interface {
	Node
	declNode()
}

// Stmt represents a statement.
type Stmt interface {
	Node
	stmtNode()
}

// Expr represents an expression.
type Expr interface {
	Node
	exprNode()
}

// TypeExpr represents a syntactic type annotation.
type TypeExpr interface {
	Node
	typeNode()
}

// ImportDecl represents `import a.b.c`.
type ImportDecl struct {
	Span diag.Span
	Path []string
}

func (d *ImportDecl) NodeSpan() diag.Span { return d.Span }

// Param represents a function parameter.
type Param struct {
	Span diag.Span
	Name string
	Type TypeExpr
}

// FieldDecl represents a struct field.
type FieldDecl struct {
	Span diag.Span
	Name string
	Type TypeExpr
}

// VariantDecl represents an enum variant.
type VariantDecl struct {
	Span    diag.Span
	Name    string
	Payload []TypeExpr
}

// ConstDecl represents `const NAME: Type = expr`.
type ConstDecl struct {
	Span  diag.Span
	Pub   bool
	Doc   string
	Name  string
	Type  TypeExpr
	Value Expr
}

func (d *ConstDecl) NodeSpan() diag.Span { return d.Span }
func (d *ConstDecl) declNode()           {}

// StructDecl represents `struct Name<T> { ... }`.
type StructDecl struct {
	Span       diag.Span
	Pub        bool
	Doc        string
	Name       string
	TypeParams []string
	Fields     []FieldDecl
}

func (d *StructDecl) NodeSpan() diag.Span { return d.Span }
func (d *StructDecl) declNode()           {}

// EnumDecl represents `enum Name<T> { ... }`.
type EnumDecl struct {
	Span       diag.Span
	Pub        bool
	Doc        string
	Name       string
	TypeParams []string
	Variants   []VariantDecl
}

func (d *EnumDecl) NodeSpan() diag.Span { return d.Span }
func (d *EnumDecl) declNode()           {}

// ImplDecl represents `impl Target { ... }`.
type ImplDecl struct {
	Span    diag.Span
	Target  string
	Methods []*FnDecl
}

func (d *ImplDecl) NodeSpan() diag.Span { return d.Span }
func (d *ImplDecl) declNode()           {}

// ExternFnDecl represents `extern "C" fn name(...) -> Ret`.
type ExternFnDecl struct {
	Span       diag.Span
	Doc        string
	ABI        string
	Name       string
	Params     []Param
	ReturnType TypeExpr
}

func (d *ExternFnDecl) NodeSpan() diag.Span { return d.Span }
func (d *ExternFnDecl) declNode()           {}

// FnDecl represents `fn name<T>(...) -> Ret { ... }`.
type FnDecl struct {
	Span       diag.Span
	Pub        bool
	Async      bool
	Doc        string
	Name       string
	TypeParams []string
	Params     []Param
	ReturnType TypeExpr
	Body       *BlockStmt
}

func (d *FnDecl) NodeSpan() diag.Span { return d.Span }
func (d *FnDecl) declNode()           {}

// TestDecl represents `test "name" { ... }`.
type TestDecl struct {
	Span diag.Span
	Name string
	Body *BlockStmt
}

func (d *TestDecl) NodeSpan() diag.Span { return d.Span }
func (d *TestDecl) declNode()           {}

// --- TypeExprs ---

// NamedType represents `Int`, `String`, `Box<Int>`, `std.io.File`.
type NamedType struct {
	Span     diag.Span
	Name     string
	TypeArgs []TypeExpr
}

func (t *NamedType) NodeSpan() diag.Span { return t.Span }
func (t *NamedType) typeNode()           {}

// ArrayType represents `[T]`.
type ArrayType struct {
	Span diag.Span
	Elem TypeExpr
}

func (t *ArrayType) NodeSpan() diag.Span { return t.Span }
func (t *ArrayType) typeNode()           {}

// OptionalType represents `T?`.
type OptionalType struct {
	Span diag.Span
	Elem TypeExpr
}

func (t *OptionalType) NodeSpan() diag.Span { return t.Span }
func (t *OptionalType) typeNode()           {}

// FnType represents `fn(A, B) -> R`.
type FnType struct {
	Span       diag.Span
	Params     []TypeExpr
	ReturnType TypeExpr
}

func (t *FnType) NodeSpan() diag.Span { return t.Span }
func (t *FnType) typeNode()           {}

// --- Statements ---

type BlockStmt struct {
	Span  diag.Span
	Stmts []Stmt
}

func (s *BlockStmt) NodeSpan() diag.Span { return s.Span }
func (s *BlockStmt) stmtNode()           {}

type LetStmt struct {
	Span    diag.Span
	Mutable bool
	Name    string
	Type    TypeExpr // optional
	Init    Expr
}

func (s *LetStmt) NodeSpan() diag.Span { return s.Span }
func (s *LetStmt) stmtNode()           {}

type AssignStmt struct {
	Span   diag.Span
	Op     string // "=", "+=", "-=", "*=", "/="
	Target Expr
	Value  Expr
}

func (s *AssignStmt) NodeSpan() diag.Span { return s.Span }
func (s *AssignStmt) stmtNode()           {}

type ReturnStmt struct {
	Span  diag.Span
	Value Expr // optional
}

func (s *ReturnStmt) NodeSpan() diag.Span { return s.Span }
func (s *ReturnStmt) stmtNode()           {}

type IfStmt struct {
	Span diag.Span
	Cond Expr
	Then *BlockStmt
	Else Stmt // *BlockStmt or *IfStmt or nil
}

func (s *IfStmt) NodeSpan() diag.Span { return s.Span }
func (s *IfStmt) stmtNode()           {}

type WhileStmt struct {
	Span diag.Span
	Cond Expr
	Body *BlockStmt
}

func (s *WhileStmt) NodeSpan() diag.Span { return s.Span }
func (s *WhileStmt) stmtNode()           {}

type ForStmt struct {
	Span     diag.Span
	VarName  string
	Iterable Expr
	Body     *BlockStmt
}

func (s *ForStmt) NodeSpan() diag.Span { return s.Span }
func (s *ForStmt) stmtNode()           {}

// MatchArm represents `Pattern => { ... }` or `Pattern => expr`.
type MatchArm struct {
	Span        diag.Span
	EnumType    string // optional if inferred
	VariantName string // "_" for wildcard
	Bindings    []string
	Body        *BlockStmt
}

type MatchStmt struct {
	Span    diag.Span
	Subject Expr
	Arms    []MatchArm
}

func (s *MatchStmt) NodeSpan() diag.Span { return s.Span }
func (s *MatchStmt) stmtNode()           {}

type BreakStmt struct {
	Span diag.Span
}

func (s *BreakStmt) NodeSpan() diag.Span { return s.Span }
func (s *BreakStmt) stmtNode()           {}

type ContinueStmt struct {
	Span diag.Span
}

func (s *ContinueStmt) NodeSpan() diag.Span { return s.Span }
func (s *ContinueStmt) stmtNode()           {}

type ExprStmt struct {
	Span diag.Span
	Expr Expr
}

func (s *ExprStmt) NodeSpan() diag.Span { return s.Span }
func (s *ExprStmt) stmtNode()           {}

// --- Expressions ---

type IntLit struct {
	Span  diag.Span
	Raw   string
	Value int64
}

func (e *IntLit) NodeSpan() diag.Span { return e.Span }
func (e *IntLit) exprNode()           {}

type FloatLit struct {
	Span  diag.Span
	Raw   string
	Value float64
}

func (e *FloatLit) NodeSpan() diag.Span { return e.Span }
func (e *FloatLit) exprNode()           {}

type StringLit struct {
	Span  diag.Span
	Value string
}

func (e *StringLit) NodeSpan() diag.Span { return e.Span }
func (e *StringLit) exprNode()           {}

type CharLit struct {
	Span  diag.Span
	Value rune
}

func (e *CharLit) NodeSpan() diag.Span { return e.Span }
func (e *CharLit) exprNode()           {}

type BoolLit struct {
	Span  diag.Span
	Value bool
}

func (e *BoolLit) NodeSpan() diag.Span { return e.Span }
func (e *BoolLit) exprNode()           {}

type NoneLit struct {
	Span diag.Span
}

func (e *NoneLit) NodeSpan() diag.Span { return e.Span }
func (e *NoneLit) exprNode()           {}

type IdentExpr struct {
	Span diag.Span
	Name string
}

func (e *IdentExpr) NodeSpan() diag.Span { return e.Span }
func (e *IdentExpr) exprNode()           {}

type BinaryExpr struct {
	Span  diag.Span
	Op    string
	Left  Expr
	Right Expr
}

func (e *BinaryExpr) NodeSpan() diag.Span { return e.Span }
func (e *BinaryExpr) exprNode()           {}

type UnaryExpr struct {
	Span    diag.Span
	Op      string
	Operand Expr
}

func (e *UnaryExpr) NodeSpan() diag.Span { return e.Span }
func (e *UnaryExpr) exprNode()           {}

type CallExpr struct {
	Span     diag.Span
	Callee   Expr
	TypeArgs []TypeExpr
	Args     []Expr
}

func (e *CallExpr) NodeSpan() diag.Span { return e.Span }
func (e *CallExpr) exprNode()           {}

type MemberExpr struct {
	Span   diag.Span
	Object Expr
	Field  string
}

func (e *MemberExpr) NodeSpan() diag.Span { return e.Span }
func (e *MemberExpr) exprNode()           {}

type IndexExpr struct {
	Span  diag.Span
	Array Expr
	Index Expr
}

func (e *IndexExpr) NodeSpan() diag.Span { return e.Span }
func (e *IndexExpr) exprNode()           {}

type ArrayLit struct {
	Span  diag.Span
	Elems []Expr
}

func (e *ArrayLit) NodeSpan() diag.Span { return e.Span }
func (e *ArrayLit) exprNode()           {}

type StructFieldInit struct {
	Span  diag.Span
	Name  string
	Value Expr
}

type StructLit struct {
	Span     diag.Span
	TypeName string
	Fields   []StructFieldInit
}

func (e *StructLit) NodeSpan() diag.Span { return e.Span }
func (e *StructLit) exprNode()           {}

type CastExpr struct {
	Span   diag.Span
	Expr   Expr
	Target TypeExpr
}

func (e *CastExpr) NodeSpan() diag.Span { return e.Span }
func (e *CastExpr) exprNode()           {}

type RangeExpr struct {
	Span  diag.Span
	Start Expr
	End   Expr
}

func (e *RangeExpr) NodeSpan() diag.Span { return e.Span }
func (e *RangeExpr) exprNode()           {}

type AwaitExpr struct {
	Span diag.Span
	Expr Expr
}

func (e *AwaitExpr) NodeSpan() diag.Span { return e.Span }
func (e *AwaitExpr) exprNode()           {}

type FnExpr struct {
	Span       diag.Span
	Params     []Param
	ReturnType TypeExpr
	Body       *BlockStmt
}

func (e *FnExpr) NodeSpan() diag.Span { return e.Span }
func (e *FnExpr) exprNode()           {}
