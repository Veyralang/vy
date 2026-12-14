package parser

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/Veyralang/Veyra/bootstrap/internal/ast"
	"github.com/Veyralang/Veyra/bootstrap/internal/diag"
	"github.com/Veyralang/Veyra/bootstrap/internal/lexer"
)

// Parser parses a stream of tokens into a Veyra AST.
type Parser struct {
	file   string
	tokens []lexer.Token
	pos    int
	diags  *diag.Bag
}

// New creates a new Parser.
func New(file string, tokens []lexer.Token, diags *diag.Bag) *Parser {
	return &Parser{
		file:   file,
		tokens: tokens,
		pos:    0,
		diags:  diags,
	}
}

func (p *Parser) peek() lexer.Token {
	if p.pos >= len(p.tokens) {
		return lexer.Token{Kind: lexer.TokEOF}
	}
	return p.tokens[p.pos]
}

func (p *Parser) peekNext() lexer.Token {
	if p.pos+1 >= len(p.tokens) {
		return lexer.Token{Kind: lexer.TokEOF}
	}
	return p.tokens[p.pos+1]
}

func (p *Parser) advance() lexer.Token {
	tok := p.peek()
	if p.pos < len(p.tokens) {
		p.pos++
	}
	return tok
}

func (p *Parser) match(kind lexer.TokenKind) bool {
	if p.peek().Kind == kind {
		p.advance()
		return true
	}
	return false
}

func (p *Parser) expect(kind lexer.TokenKind, msg string) (lexer.Token, bool) {
	tok := p.peek()
	if tok.Kind == kind {
		p.advance()
		return tok, true
	}
	if p.diags != nil {
		p.diags.AddError("E0100", tok.Span, fmt.Sprintf("%s (got %s %q)", msg, tok.Kind, tok.Lexeme))
	}
	return tok, false
}

func (p *Parser) consumeDocComments() string {
	var lines []string
	for p.peek().Kind == lexer.TokDocComment {
		lines = append(lines, p.advance().Lexeme)
	}
	return strings.Join(lines, "\n")
}

func (p *Parser) skipOptionalSemi() {
	for p.peek().Kind == lexer.TokSemi {
		p.advance()
	}
}

func (p *Parser) synchronize() {
	for p.peek().Kind != lexer.TokEOF {
		switch p.peek().Kind {
		case lexer.TokFn, lexer.TokStruct, lexer.TokEnum, lexer.TokImpl,
			lexer.TokConst, lexer.TokExtern, lexer.TokImport, lexer.TokPub, lexer.TokTest:
			return
		}
		p.advance()
	}
}

// ParseProgram parses an entire .vy source file.
func (p *Parser) ParseProgram() *ast.Program {
	prog := &ast.Program{File: p.file}
	for p.peek().Kind != lexer.TokEOF {
		doc := p.consumeDocComments()
		if p.peek().Kind == lexer.TokEOF {
			break
		}
		if p.peek().Kind == lexer.TokImport {
			if imp := p.parseImport(); imp != nil {
				prog.Imports = append(prog.Imports, imp)
			}
			p.skipOptionalSemi()
			continue
		}
		decl := p.parseDecl(doc)
		if decl != nil {
			prog.Decls = append(prog.Decls, decl)
		} else {
			p.synchronize()
		}
		p.skipOptionalSemi()
	}
	return prog
}

func (p *Parser) parseImport() *ast.ImportDecl {
	start := p.advance() // import
	first, ok := p.expect(lexer.TokIdent, "expected module name after 'import'")
	if !ok {
		return nil
	}
	path := []string{first.Lexeme}
	for p.match(lexer.TokDot) || p.match(lexer.TokColonColon) {
		seg, ok := p.expect(lexer.TokIdent, "expected identifier in import path")
		if !ok {
			break
		}
		path = append(path, seg.Lexeme)
	}
	return &ast.ImportDecl{Span: start.Span, Path: path}
}

func (p *Parser) parseDecl(doc string) ast.Decl {
	pub := p.match(lexer.TokPub)
	isAsync := p.match(lexer.TokAsync)

	switch p.peek().Kind {
	case lexer.TokFn:
		return p.parseFnDecl(pub, isAsync, doc)
	case lexer.TokStruct:
		return p.parseStructDecl(pub, doc)
	case lexer.TokEnum:
		return p.parseEnumDecl(pub, doc)
	case lexer.TokImpl:
		return p.parseImplDecl()
	case lexer.TokConst:
		return p.parseConstDecl(pub, doc)
	case lexer.TokExtern:
		return p.parseExternFnDecl(doc)
	case lexer.TokTest:
		return p.parseTestDecl()
	default:
		tok := p.peek()
		if p.diags != nil {
			p.diags.AddError("E0101", tok.Span, fmt.Sprintf("expected top-level declaration, got %s %q", tok.Kind, tok.Lexeme))
		}
		p.advance()
		return nil
	}
}

func (p *Parser) parseTypeParams() []string {
	if !p.match(lexer.TokLt) {
		return nil
	}
	var params []string
	for p.peek().Kind != lexer.TokGt && p.peek().Kind != lexer.TokEOF {
		tok, ok := p.expect(lexer.TokIdent, "expected generic type parameter name")
		if !ok {
			break
		}
		params = append(params, tok.Lexeme)
		if !p.match(lexer.TokComma) {
			break
		}
	}
	p.expect(lexer.TokGt, "expected '>' to close generic parameters")
	return params
}

func (p *Parser) parseParams() []ast.Param {
	p.expect(lexer.TokLParen, "expected '('")
	var params []ast.Param
	for p.peek().Kind != lexer.TokRParen && p.peek().Kind != lexer.TokEOF {
		nameTok, ok := p.expect(lexer.TokIdent, "expected parameter name")
		if !ok {
			break
		}
		var ty ast.TypeExpr
		if p.match(lexer.TokColon) {
			ty = p.parseType()
		} else if nameTok.Lexeme != "self" {
			if p.diags != nil {
				p.diags.AddError("E0102", nameTok.Span, fmt.Sprintf("parameter %q requires a type annotation", nameTok.Lexeme))
			}
		}
		params = append(params, ast.Param{
			Span: nameTok.Span,
			Name: nameTok.Lexeme,
			Type: ty,
		})
		if !p.match(lexer.TokComma) {
			break
		}
	}
	p.expect(lexer.TokRParen, "expected ')' after parameters")
	return params
}

func (p *Parser) parseFnDecl(pub, isAsync bool, doc string) *ast.FnDecl {
	fnTok := p.advance() // fn
	nameTok, ok := p.expect(lexer.TokIdent, "expected function name")
	if !ok {
		return nil
	}
	typeParams := p.parseTypeParams()
	params := p.parseParams()
	var retType ast.TypeExpr
	if p.match(lexer.TokArrow) {
		retType = p.parseType()
	} else if p.peek().Kind == lexer.TokIdent {
		tok := p.peek()
		if p.diags != nil {
			p.diags.AddError("E0100", tok.Span, fmt.Sprintf("expected '{' or '-> <ReturnType>' (got %s %q); return types in Veyra require '->' (e.g. 'fn %s() -> %s' or 'fn %s()')", tok.Kind, tok.Lexeme, nameTok.Lexeme, tok.Lexeme, nameTok.Lexeme))
		}
		p.synchronize()
		return nil
	}
	body := p.parseBlock()
	return &ast.FnDecl{
		Span:       fnTok.Span,
		Pub:        pub,
		Async:      isAsync,
		Doc:        doc,
		Name:       nameTok.Lexeme,
		TypeParams: typeParams,
		Params:     params,
		ReturnType: retType,
		Body:       body,
	}
}

func (p *Parser) parseExternFnDecl(doc string) *ast.ExternFnDecl {
	extTok := p.advance() // extern
	abi := "C"
	if p.peek().Kind == lexer.TokString {
		abi = p.advance().Lexeme
	}
	p.expect(lexer.TokFn, "expected 'fn' after 'extern'")
	nameTok, ok := p.expect(lexer.TokIdent, "expected extern function name")
	if !ok {
		return nil
	}
	params := p.parseParams()
	var retType ast.TypeExpr
	if p.match(lexer.TokArrow) {
		retType = p.parseType()
	}
	return &ast.ExternFnDecl{
		Span:       extTok.Span,
		Doc:        doc,
		ABI:        abi,
		Name:       nameTok.Lexeme,
		Params:     params,
		ReturnType: retType,
	}
}

func (p *Parser) parseStructDecl(pub bool, doc string) *ast.StructDecl {
	stTok := p.advance() // struct
	nameTok, ok := p.expect(lexer.TokIdent, "expected struct name")
	if !ok {
		return nil
	}
	typeParams := p.parseTypeParams()
	p.expect(lexer.TokLBrace, "expected '{' after struct name")
	var fields []ast.FieldDecl
	for p.peek().Kind != lexer.TokRBrace && p.peek().Kind != lexer.TokEOF {
		p.consumeDocComments()
		if p.peek().Kind == lexer.TokRBrace {
			break
		}
		fName, ok := p.expect(lexer.TokIdent, "expected field name")
		if !ok {
			break
		}
		p.expect(lexer.TokColon, "expected ':' after field name")
		fType := p.parseType()
		fields = append(fields, ast.FieldDecl{
			Span: fName.Span,
			Name: fName.Lexeme,
			Type: fType,
		})
		if !p.match(lexer.TokComma) {
			p.skipOptionalSemi()
			if p.peek().Kind == lexer.TokRBrace {
				break
			}
		}
	}
	p.expect(lexer.TokRBrace, "expected '}' after struct fields")
	return &ast.StructDecl{
		Span:       stTok.Span,
		Pub:        pub,
		Doc:        doc,
		Name:       nameTok.Lexeme,
		TypeParams: typeParams,
		Fields:     fields,
	}
}

func (p *Parser) parseEnumDecl(pub bool, doc string) *ast.EnumDecl {
	enTok := p.advance() // enum
	nameTok, ok := p.expect(lexer.TokIdent, "expected enum name")
	if !ok {
		return nil
	}
	typeParams := p.parseTypeParams()
	p.expect(lexer.TokLBrace, "expected '{' after enum name")
	var variants []ast.VariantDecl
	for p.peek().Kind != lexer.TokRBrace && p.peek().Kind != lexer.TokEOF {
		vName, ok := p.expect(lexer.TokIdent, "expected enum variant name")
		if !ok {
			break
		}
		var payload []ast.TypeExpr
		if p.match(lexer.TokLParen) {
			for p.peek().Kind != lexer.TokRParen && p.peek().Kind != lexer.TokEOF {
				payload = append(payload, p.parseType())
				if !p.match(lexer.TokComma) {
					break
				}
			}
			p.expect(lexer.TokRParen, "expected ')' after variant payload")
		}
		variants = append(variants, ast.VariantDecl{
			Span:    vName.Span,
			Name:    vName.Lexeme,
			Payload: payload,
		})
		if !p.match(lexer.TokComma) {
			if p.peek().Kind == lexer.TokRBrace {
				break
			}
		}
	}
	p.expect(lexer.TokRBrace, "expected '}' after enum variants")
	return &ast.EnumDecl{
		Span:       enTok.Span,
		Pub:        pub,
		Doc:        doc,
		Name:       nameTok.Lexeme,
		TypeParams: typeParams,
		Variants:   variants,
	}
}

func (p *Parser) parseImplDecl() *ast.ImplDecl {
	implTok := p.advance() // impl
	targetTok, ok := p.expect(lexer.TokIdent, "expected type name after 'impl'")
	if !ok {
		return nil
	}
	p.expect(lexer.TokLBrace, "expected '{' after impl target")
	var methods []*ast.FnDecl
	for p.peek().Kind != lexer.TokRBrace && p.peek().Kind != lexer.TokEOF {
		doc := p.consumeDocComments()
		if p.peek().Kind == lexer.TokRBrace {
			break
		}
		pub := p.match(lexer.TokPub)
		isAsync := p.match(lexer.TokAsync)
		if p.peek().Kind != lexer.TokFn {
			p.diags.AddError("E0103", p.peek().Span, "expected 'fn' inside impl block")
			p.advance()
			continue
		}
		fn := p.parseFnDecl(pub, isAsync, doc)
		if fn != nil {
			methods = append(methods, fn)
		}
	}
	p.expect(lexer.TokRBrace, "expected '}' to close impl block")
	return &ast.ImplDecl{
		Span:    implTok.Span,
		Target:  targetTok.Lexeme,
		Methods: methods,
	}
}

func (p *Parser) parseConstDecl(pub bool, doc string) *ast.ConstDecl {
	cTok := p.advance() // const
	nameTok, ok := p.expect(lexer.TokIdent, "expected constant name")
	if !ok {
		return nil
	}
	var ty ast.TypeExpr
	if p.match(lexer.TokColon) {
		ty = p.parseType()
	}
	p.expect(lexer.TokAssign, "expected '=' in const declaration")
	val := p.parseExpr(true)
	return &ast.ConstDecl{
		Span:  cTok.Span,
		Pub:   pub,
		Doc:   doc,
		Name:  nameTok.Lexeme,
		Type:  ty,
		Value: val,
	}
}

func (p *Parser) parseTestDecl() *ast.TestDecl {
	tTok := p.advance() // test
	nameTok, ok := p.expect(lexer.TokString, "expected test name string")
	if !ok {
		return nil
	}
	body := p.parseBlock()
	return &ast.TestDecl{
		Span: tTok.Span,
		Name: nameTok.Lexeme,
		Body: body,
	}
}

func (p *Parser) parseType() ast.TypeExpr {
	tok := p.peek()
	var base ast.TypeExpr

	switch tok.Kind {
	case lexer.TokLBracket:
		p.advance()
		elem := p.parseType()
		p.expect(lexer.TokRBracket, "expected ']' in array type")
		base = &ast.ArrayType{Span: tok.Span, Elem: elem}
	case lexer.TokFn:
		p.advance()
		p.expect(lexer.TokLParen, "expected '(' in function type")
		var params []ast.TypeExpr
		for p.peek().Kind != lexer.TokRParen && p.peek().Kind != lexer.TokEOF {
			params = append(params, p.parseType())
			if !p.match(lexer.TokComma) {
				break
			}
		}
		p.expect(lexer.TokRParen, "expected ')' in function type")
		var ret ast.TypeExpr
		if p.match(lexer.TokArrow) {
			ret = p.parseType()
		}
		base = &ast.FnType{Span: tok.Span, Params: params, ReturnType: ret}
	case lexer.TokIdent:
		p.advance()
		name := tok.Lexeme
		for p.peek().Kind == lexer.TokDot || p.peek().Kind == lexer.TokColonColon {
			p.advance()
			seg, ok := p.expect(lexer.TokIdent, "expected type segment")
			if !ok {
				break
			}
			name += "." + seg.Lexeme
		}
		var typeArgs []ast.TypeExpr
		if p.match(lexer.TokLt) {
			for p.peek().Kind != lexer.TokGt && p.peek().Kind != lexer.TokEOF {
				typeArgs = append(typeArgs, p.parseType())
				if !p.match(lexer.TokComma) {
					break
				}
			}
			p.expect(lexer.TokGt, "expected '>' after type arguments")
		}
		base = &ast.NamedType{Span: tok.Span, Name: name, TypeArgs: typeArgs}
	default:
		if p.diags != nil {
			p.diags.AddError("E0104", tok.Span, fmt.Sprintf("expected type, got %s %q", tok.Kind, tok.Lexeme))
		}
		p.advance()
		return &ast.NamedType{Span: tok.Span, Name: "Unknown"}
	}

	for p.match(lexer.TokQuestion) {
		base = &ast.OptionalType{Span: tok.Span, Elem: base}
	}
	return base
}

func (p *Parser) parseBlock() *ast.BlockStmt {
	openTok, ok := p.expect(lexer.TokLBrace, "expected '{'")
	if !ok {
		return &ast.BlockStmt{Span: openTok.Span}
	}
	var stmts []ast.Stmt
	for p.peek().Kind != lexer.TokRBrace && p.peek().Kind != lexer.TokEOF {
		p.consumeDocComments()
		if p.peek().Kind == lexer.TokRBrace {
			break
		}
		stmt := p.parseStmt()
		if stmt != nil {
			stmts = append(stmts, stmt)
		}
		p.skipOptionalSemi()
	}
	p.expect(lexer.TokRBrace, "expected '}'")
	return &ast.BlockStmt{Span: openTok.Span, Stmts: stmts}
}

func (p *Parser) parseStmt() ast.Stmt {
	tok := p.peek()
	switch tok.Kind {
	case lexer.TokLet, lexer.TokVar:
		return p.parseLetStmt()
	case lexer.TokReturn:
		return p.parseReturnStmt()
	case lexer.TokIf:
		return p.parseIfStmt()
	case lexer.TokWhile:
		return p.parseWhileStmt()
	case lexer.TokFor:
		return p.parseForStmt()
	case lexer.TokMatch:
		return p.parseMatchStmt()
	case lexer.TokBreak:
		p.advance()
		return &ast.BreakStmt{Span: tok.Span}
	case lexer.TokContinue:
		p.advance()
		return &ast.ContinueStmt{Span: tok.Span}
	default:
		expr := p.parseExpr(true)
		switch p.peek().Kind {
		case lexer.TokAssign, lexer.TokPlusEq, lexer.TokMinusEq, lexer.TokStarEq, lexer.TokSlashEq:
			opTok := p.advance()
			val := p.parseExpr(true)
			return &ast.AssignStmt{
				Span:   opTok.Span,
				Op:     opTok.Lexeme,
				Target: expr,
				Value:  val,
			}
		}
		return &ast.ExprStmt{Span: tok.Span, Expr: expr}
	}
}

func (p *Parser) parseLetStmt() *ast.LetStmt {
	kw := p.advance()
	mutable := kw.Kind == lexer.TokVar
	nameTok, ok := p.expect(lexer.TokIdent, "expected variable name")
	if !ok {
		return nil
	}
	var ty ast.TypeExpr
	if p.match(lexer.TokColon) {
		ty = p.parseType()
	}
	p.expect(lexer.TokAssign, "expected '=' in variable declaration")
	initExpr := p.parseExpr(true)
	return &ast.LetStmt{
		Span:    kw.Span,
		Mutable: mutable,
		Name:    nameTok.Lexeme,
		Type:    ty,
		Init:    initExpr,
	}
}

func (p *Parser) parseReturnStmt() *ast.ReturnStmt {
	kw := p.advance()
	if p.peek().Kind == lexer.TokRBrace || p.peek().Kind == lexer.TokSemi || p.peek().Kind == lexer.TokEOF {
		return &ast.ReturnStmt{Span: kw.Span}
	}
	val := p.parseExpr(true)
	return &ast.ReturnStmt{Span: kw.Span, Value: val}
}

func (p *Parser) parseIfStmt() *ast.IfStmt {
	kw := p.advance()
	cond := p.parseExpr(false)
	thenBlock := p.parseBlock()
	var elseStmt ast.Stmt
	if p.match(lexer.TokElse) {
		if p.peek().Kind == lexer.TokIf {
			elseStmt = p.parseIfStmt()
		} else {
			elseStmt = p.parseBlock()
		}
	}
	return &ast.IfStmt{
		Span: kw.Span,
		Cond: cond,
		Then: thenBlock,
		Else: elseStmt,
	}
}

func (p *Parser) parseWhileStmt() *ast.WhileStmt {
	kw := p.advance()
	cond := p.parseExpr(false)
	body := p.parseBlock()
	return &ast.WhileStmt{Span: kw.Span, Cond: cond, Body: body}
}

func (p *Parser) parseForStmt() *ast.ForStmt {
	kw := p.advance()
	varTok, ok := p.expect(lexer.TokIdent, "expected loop variable name")
	if !ok {
		return nil
	}
	p.expect(lexer.TokIn, "expected 'in' in for loop")
	iter := p.parseExpr(false)
	body := p.parseBlock()
	return &ast.ForStmt{
		Span:     kw.Span,
		VarName:  varTok.Lexeme,
		Iterable: iter,
		Body:     body,
	}
}

func (p *Parser) parseMatchStmt() *ast.MatchStmt {
	kw := p.advance()
	subject := p.parseExpr(false)
	p.expect(lexer.TokLBrace, "expected '{' after match subject")
	var arms []ast.MatchArm
	for p.peek().Kind != lexer.TokRBrace && p.peek().Kind != lexer.TokEOF {
		armStart := p.peek().Span
		var enumType, variantName string
		var bindings []string

		first, ok := p.expect(lexer.TokIdent, "expected pattern in match arm")
		if !ok {
			p.advance()
			continue
		}
		if first.Lexeme == "_" {
			variantName = "_"
		} else if p.match(lexer.TokDot) || p.match(lexer.TokColonColon) {
			enumType = first.Lexeme
			vTok, ok := p.expect(lexer.TokIdent, "expected variant name")
			if ok {
				variantName = vTok.Lexeme
			}
		} else {
			variantName = first.Lexeme
		}

		if p.match(lexer.TokLParen) {
			for p.peek().Kind != lexer.TokRParen && p.peek().Kind != lexer.TokEOF {
				bTok, ok := p.expect(lexer.TokIdent, "expected binding name in pattern")
				if !ok {
					break
				}
				bindings = append(bindings, bTok.Lexeme)
				if !p.match(lexer.TokComma) {
					break
				}
			}
			p.expect(lexer.TokRParen, "expected ')' after pattern bindings")
		}

		p.expect(lexer.TokFatArrow, "expected '=>' after match pattern")
		var body *ast.BlockStmt
		if p.peek().Kind == lexer.TokLBrace {
			body = p.parseBlock()
		} else {
			stmt := p.parseStmt()
			body = &ast.BlockStmt{Span: armStart, Stmts: []ast.Stmt{stmt}}
		}
		p.match(lexer.TokComma)
		arms = append(arms, ast.MatchArm{
			Span:        armStart,
			EnumType:    enumType,
			VariantName: variantName,
			Bindings:    bindings,
			Body:        body,
		})
	}
	p.expect(lexer.TokRBrace, "expected '}' to close match statement")
	return &ast.MatchStmt{Span: kw.Span, Subject: subject, Arms: arms}
}

// --- Expressions (precedence climbing) ---

func (p *Parser) parseExpr(allowStructLit bool) ast.Expr {
	return p.parseRange(allowStructLit)
}

func (p *Parser) parseRange(allowStructLit bool) ast.Expr {
	left := p.parseOr(allowStructLit)
	if p.match(lexer.TokDotDot) {
		right := p.parseOr(allowStructLit)
		return &ast.RangeExpr{Span: left.NodeSpan(), Start: left, End: right}
	}
	return left
}

func (p *Parser) parseOr(allowStructLit bool) ast.Expr {
	left := p.parseAnd(allowStructLit)
	for p.peek().Kind == lexer.TokOr {
		op := p.advance()
		right := p.parseAnd(allowStructLit)
		left = &ast.BinaryExpr{Span: op.Span, Op: "||", Left: left, Right: right}
	}
	return left
}

func (p *Parser) parseAnd(allowStructLit bool) ast.Expr {
	left := p.parseEquality(allowStructLit)
	for p.peek().Kind == lexer.TokAnd {
		op := p.advance()
		right := p.parseEquality(allowStructLit)
		left = &ast.BinaryExpr{Span: op.Span, Op: "&&", Left: left, Right: right}
	}
	return left
}

func (p *Parser) parseEquality(allowStructLit bool) ast.Expr {
	left := p.parseComparison(allowStructLit)
	for p.peek().Kind == lexer.TokEq || p.peek().Kind == lexer.TokNeq {
		op := p.advance()
		right := p.parseComparison(allowStructLit)
		left = &ast.BinaryExpr{Span: op.Span, Op: op.Lexeme, Left: left, Right: right}
	}
	return left
}

func (p *Parser) parseComparison(allowStructLit bool) ast.Expr {
	left := p.parseTerm(allowStructLit)
	for p.peek().Kind == lexer.TokLt || p.peek().Kind == lexer.TokLte ||
		p.peek().Kind == lexer.TokGt || p.peek().Kind == lexer.TokGte {
		op := p.advance()
		right := p.parseTerm(allowStructLit)
		left = &ast.BinaryExpr{Span: op.Span, Op: op.Lexeme, Left: left, Right: right}
	}
	return left
}

func (p *Parser) parseTerm(allowStructLit bool) ast.Expr {
	left := p.parseFactor(allowStructLit)
	for p.peek().Kind == lexer.TokPlus || p.peek().Kind == lexer.TokMinus {
		op := p.advance()
		right := p.parseFactor(allowStructLit)
		left = &ast.BinaryExpr{Span: op.Span, Op: op.Lexeme, Left: left, Right: right}
	}
	return left
}

func (p *Parser) parseFactor(allowStructLit bool) ast.Expr {
	left := p.parseCast(allowStructLit)
	for p.peek().Kind == lexer.TokStar || p.peek().Kind == lexer.TokSlash || p.peek().Kind == lexer.TokPercent {
		op := p.advance()
		right := p.parseCast(allowStructLit)
		left = &ast.BinaryExpr{Span: op.Span, Op: op.Lexeme, Left: left, Right: right}
	}
	return left
}

func (p *Parser) parseCast(allowStructLit bool) ast.Expr {
	expr := p.parseUnary(allowStructLit)
	for p.match(lexer.TokAs) {
		target := p.parseType()
		expr = &ast.CastExpr{Span: expr.NodeSpan(), Expr: expr, Target: target}
	}
	return expr
}

func (p *Parser) parseUnary(allowStructLit bool) ast.Expr {
	if p.peek().Kind == lexer.TokMinus || p.peek().Kind == lexer.TokNot {
		op := p.advance()
		operand := p.parseUnary(allowStructLit)
		return &ast.UnaryExpr{Span: op.Span, Op: op.Lexeme, Operand: operand}
	}
	if p.peek().Kind == lexer.TokAwait {
		kw := p.advance()
		operand := p.parseUnary(allowStructLit)
		return &ast.AwaitExpr{Span: kw.Span, Expr: operand}
	}
	return p.parsePostfix(allowStructLit)
}

func (p *Parser) parsePostfix(allowStructLit bool) ast.Expr {
	expr := p.parsePrimary(allowStructLit)
	for {
		switch p.peek().Kind {
		case lexer.TokLParen:
			openTok := p.advance()
			var args []ast.Expr
			for p.peek().Kind != lexer.TokRParen && p.peek().Kind != lexer.TokEOF {
				args = append(args, p.parseExpr(true))
				if !p.match(lexer.TokComma) {
					break
				}
			}
			p.expect(lexer.TokRParen, "expected ')' after call arguments")
			expr = &ast.CallExpr{Span: openTok.Span, Callee: expr, Args: args}
		case lexer.TokDot, lexer.TokColonColon:
			dotTok := p.advance()
			fieldTok, ok := p.expect(lexer.TokIdent, "expected field or method name")
			if !ok {
				return expr
			}
			expr = &ast.MemberExpr{Span: dotTok.Span, Object: expr, Field: fieldTok.Lexeme}
		case lexer.TokLBracket:
			openTok := p.advance()
			idx := p.parseExpr(true)
			p.expect(lexer.TokRBracket, "expected ']' after index")
			expr = &ast.IndexExpr{Span: openTok.Span, Array: expr, Index: idx}
		default:
			return expr
		}
	}
}

func (p *Parser) parsePrimary(allowStructLit bool) ast.Expr {
	tok := p.peek()
	switch tok.Kind {
	case lexer.TokInt:
		p.advance()
		val, err := strconv.ParseInt(tok.Lexeme, 0, 64)
		if err != nil && p.diags != nil {
			p.diags.AddError("E0105", tok.Span, fmt.Sprintf("invalid integer literal %q", tok.Lexeme))
		}
		return &ast.IntLit{Span: tok.Span, Raw: tok.Lexeme, Value: val}
	case lexer.TokFloat:
		p.advance()
		val, err := strconv.ParseFloat(tok.Lexeme, 64)
		if err != nil && p.diags != nil {
			p.diags.AddError("E0106", tok.Span, fmt.Sprintf("invalid float literal %q", tok.Lexeme))
		}
		return &ast.FloatLit{Span: tok.Span, Raw: tok.Lexeme, Value: val}
	case lexer.TokString:
		p.advance()
		return &ast.StringLit{Span: tok.Span, Value: tok.Lexeme}
	case lexer.TokChar:
		p.advance()
		var r rune
		for _, ch := range tok.Lexeme {
			r = ch
			break
		}
		return &ast.CharLit{Span: tok.Span, Value: r}
	case lexer.TokTrue:
		p.advance()
		return &ast.BoolLit{Span: tok.Span, Value: true}
	case lexer.TokFalse:
		p.advance()
		return &ast.BoolLit{Span: tok.Span, Value: false}
	case lexer.TokNone:
		p.advance()
		return &ast.NoneLit{Span: tok.Span}
	case lexer.TokIdent:
		p.advance()
		if allowStructLit && p.peek().Kind == lexer.TokLBrace {
			return p.parseStructLit(tok)
		}
		return &ast.IdentExpr{Span: tok.Span, Name: tok.Lexeme}
	case lexer.TokLParen:
		p.advance()
		inner := p.parseExpr(true)
		p.expect(lexer.TokRParen, "expected ')'")
		return inner
	case lexer.TokLBracket:
		p.advance()
		var elems []ast.Expr
		for p.peek().Kind != lexer.TokRBracket && p.peek().Kind != lexer.TokEOF {
			elems = append(elems, p.parseExpr(true))
			if !p.match(lexer.TokComma) {
				break
			}
		}
		p.expect(lexer.TokRBracket, "expected ']'")
		return &ast.ArrayLit{Span: tok.Span, Elems: elems}
	case lexer.TokFn:
		p.advance()
		params := p.parseParams()
		var ret ast.TypeExpr
		if p.match(lexer.TokArrow) {
			ret = p.parseType()
		}
		body := p.parseBlock()
		return &ast.FnExpr{Span: tok.Span, Params: params, ReturnType: ret, Body: body}
	default:
		if p.diags != nil {
			p.diags.AddError("E0107", tok.Span, fmt.Sprintf("unexpected token %s %q in expression", tok.Kind, tok.Lexeme))
		}
		p.advance()
		return &ast.IntLit{Span: tok.Span, Value: 0}
	}
}

func (p *Parser) parseStructLit(nameTok lexer.Token) *ast.StructLit {
	p.advance() // '{'
	var fields []ast.StructFieldInit
	for p.peek().Kind != lexer.TokRBrace && p.peek().Kind != lexer.TokEOF {
		fName, ok := p.expect(lexer.TokIdent, "expected field name in struct literal")
		if !ok {
			break
		}
		p.expect(lexer.TokColon, "expected ':' after field name")
		val := p.parseExpr(true)
		fields = append(fields, ast.StructFieldInit{
			Span:  fName.Span,
			Name:  fName.Lexeme,
			Value: val,
		})
		if !p.match(lexer.TokComma) {
			break
		}
	}
	p.expect(lexer.TokRBrace, "expected '}' after struct literal")
	return &ast.StructLit{
		Span:     nameTok.Span,
		TypeName: nameTok.Lexeme,
		Fields:   fields,
	}
}
