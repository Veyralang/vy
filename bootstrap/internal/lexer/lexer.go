package lexer

import (
	"fmt"
	"strings"
	"unicode"

	"github.com/Veyralang/Veyra/bootstrap/internal/diag"
)

// Lexer tokenizes Veyra (.vy) source code.
type Lexer struct {
	file string
	src  []rune
	pos  int
	line int
	col  int
	diags *diag.Bag
}

// New creates a new Lexer for the given file and source text.
func New(file, source string, diags *diag.Bag) *Lexer {
	return &Lexer{
		file:  file,
		src:   []rune(source),
		pos:   0,
		line:  1,
		col:   1,
		diags: diags,
	}
}

// Tokenize scans the entire source and returns all tokens (ending with TokEOF).
func (l *Lexer) Tokenize() []Token {
	var tokens []Token
	for {
		tok := l.nextToken()
		tokens = append(tokens, tok)
		if tok.Kind == TokEOF {
			break
		}
	}
	return tokens
}

func (l *Lexer) eof() bool {
	return l.pos >= len(l.src)
}

func (l *Lexer) peek() rune {
	if l.eof() {
		return 0
	}
	return l.src[l.pos]
}

func (l *Lexer) peekNext() rune {
	if l.pos+1 >= len(l.src) {
		return 0
	}
	return l.src[l.pos+1]
}

func (l *Lexer) advance() rune {
	if l.eof() {
		return 0
	}
	ch := l.src[l.pos]
	l.pos++
	if ch == '\n' {
		l.line++
		l.col = 1
	} else {
		l.col++
	}
	return ch
}

func (l *Lexer) skipWhitespace() {
	for !l.eof() {
		ch := l.peek()
		if ch == ' ' || ch == '\t' || ch == '\r' || ch == '\n' {
			l.advance()
		} else {
			break
		}
	}
}

func (l *Lexer) makeSpan(line, col, endCol int) diag.Span {
	return diag.Span{
		File:   l.file,
		Line:   line,
		Col:    col,
		EndCol: endCol,
	}
}

func (l *Lexer) nextToken() Token {
	for {
		l.skipWhitespace()
		if l.eof() {
			return Token{Kind: TokEOF, Span: l.makeSpan(l.line, l.col, l.col)}
		}

		startLine := l.line
		startCol := l.col
		ch := l.peek()

		// Comments
		if ch == '/' && l.peekNext() == '/' {
			l.advance() // '/'
			l.advance() // '/'
			if l.peek() == '/' {
				// Doc comment ///
				l.advance()
				if l.peek() == ' ' {
					l.advance()
				}
				var sb strings.Builder
				for !l.eof() && l.peek() != '\n' {
					sb.WriteRune(l.advance())
				}
				return Token{
					Kind:   TokDocComment,
					Lexeme: sb.String(),
					Span:   l.makeSpan(startLine, startCol, l.col),
				}
			}
			for !l.eof() && l.peek() != '\n' {
				l.advance()
			}
			continue
		}

		if ch == '/' && l.peekNext() == '*' {
			l.advance()
			l.advance()
			closed := false
			for !l.eof() {
				if l.peek() == '*' && l.peekNext() == '/' {
					l.advance()
					l.advance()
					closed = true
					break
				}
				l.advance()
			}
			if !closed && l.diags != nil {
				l.diags.AddError("E0001", l.makeSpan(startLine, startCol, startCol+2), "unterminated block comment")
			}
			continue
		}

		// Identifiers and keywords
		if isIdentStart(ch) {
			return l.lexIdent(startLine, startCol)
		}

		// Numbers
		if ch >= '0' && ch <= '9' {
			return l.lexNumber(startLine, startCol)
		}

		// String literals
		if ch == '"' {
			return l.lexString(startLine, startCol)
		}

		// Char literals
		if ch == '\'' {
			return l.lexChar(startLine, startCol)
		}

		// Two-character and single-character operators/delimiters
		l.advance()
		switch ch {
		case '+':
			if l.peek() == '=' {
				l.advance()
				return Token{Kind: TokPlusEq, Lexeme: "+=", Span: l.makeSpan(startLine, startCol, l.col)}
			}
			return Token{Kind: TokPlus, Lexeme: "+", Span: l.makeSpan(startLine, startCol, l.col)}
		case '-':
			if l.peek() == '>' {
				l.advance()
				return Token{Kind: TokArrow, Lexeme: "->", Span: l.makeSpan(startLine, startCol, l.col)}
			}
			if l.peek() == '=' {
				l.advance()
				return Token{Kind: TokMinusEq, Lexeme: "-=", Span: l.makeSpan(startLine, startCol, l.col)}
			}
			return Token{Kind: TokMinus, Lexeme: "-", Span: l.makeSpan(startLine, startCol, l.col)}
		case '*':
			if l.peek() == '=' {
				l.advance()
				return Token{Kind: TokStarEq, Lexeme: "*=", Span: l.makeSpan(startLine, startCol, l.col)}
			}
			return Token{Kind: TokStar, Lexeme: "*", Span: l.makeSpan(startLine, startCol, l.col)}
		case '/':
			if l.peek() == '=' {
				l.advance()
				return Token{Kind: TokSlashEq, Lexeme: "/=", Span: l.makeSpan(startLine, startCol, l.col)}
			}
			return Token{Kind: TokSlash, Lexeme: "/", Span: l.makeSpan(startLine, startCol, l.col)}
		case '%':
			return Token{Kind: TokPercent, Lexeme: "%", Span: l.makeSpan(startLine, startCol, l.col)}
		case '=':
			if l.peek() == '=' {
				l.advance()
				return Token{Kind: TokEq, Lexeme: "==", Span: l.makeSpan(startLine, startCol, l.col)}
			}
			if l.peek() == '>' {
				l.advance()
				return Token{Kind: TokFatArrow, Lexeme: "=>", Span: l.makeSpan(startLine, startCol, l.col)}
			}
			return Token{Kind: TokAssign, Lexeme: "=", Span: l.makeSpan(startLine, startCol, l.col)}
		case '!':
			if l.peek() == '=' {
				l.advance()
				return Token{Kind: TokNeq, Lexeme: "!=", Span: l.makeSpan(startLine, startCol, l.col)}
			}
			return Token{Kind: TokNot, Lexeme: "!", Span: l.makeSpan(startLine, startCol, l.col)}
		case '<':
			if l.peek() == '=' {
				l.advance()
				return Token{Kind: TokLte, Lexeme: "<=", Span: l.makeSpan(startLine, startCol, l.col)}
			}
			return Token{Kind: TokLt, Lexeme: "<", Span: l.makeSpan(startLine, startCol, l.col)}
		case '>':
			if l.peek() == '=' {
				l.advance()
				return Token{Kind: TokGte, Lexeme: ">=", Span: l.makeSpan(startLine, startCol, l.col)}
			}
			return Token{Kind: TokGt, Lexeme: ">", Span: l.makeSpan(startLine, startCol, l.col)}
		case '&':
			if l.peek() == '&' {
				l.advance()
				return Token{Kind: TokAnd, Lexeme: "&&", Span: l.makeSpan(startLine, startCol, l.col)}
			}
			return Token{Kind: TokAmp, Lexeme: "&", Span: l.makeSpan(startLine, startCol, l.col)}
		case '|':
			if l.peek() == '|' {
				l.advance()
				return Token{Kind: TokOr, Lexeme: "||", Span: l.makeSpan(startLine, startCol, l.col)}
			}
			return Token{Kind: TokPipe, Lexeme: "|", Span: l.makeSpan(startLine, startCol, l.col)}
		case ':':
			if l.peek() == ':' {
				l.advance()
				return Token{Kind: TokColonColon, Lexeme: "::", Span: l.makeSpan(startLine, startCol, l.col)}
			}
			return Token{Kind: TokColon, Lexeme: ":", Span: l.makeSpan(startLine, startCol, l.col)}
		case '.':
			if l.peek() == '.' {
				l.advance()
				return Token{Kind: TokDotDot, Lexeme: "..", Span: l.makeSpan(startLine, startCol, l.col)}
			}
			return Token{Kind: TokDot, Lexeme: ".", Span: l.makeSpan(startLine, startCol, l.col)}
		case '?':
			return Token{Kind: TokQuestion, Lexeme: "?", Span: l.makeSpan(startLine, startCol, l.col)}
		case ',':
			return Token{Kind: TokComma, Lexeme: ",", Span: l.makeSpan(startLine, startCol, l.col)}
		case ';':
			return Token{Kind: TokSemi, Lexeme: ";", Span: l.makeSpan(startLine, startCol, l.col)}
		case '(':
			return Token{Kind: TokLParen, Lexeme: "(", Span: l.makeSpan(startLine, startCol, l.col)}
		case ')':
			return Token{Kind: TokRParen, Lexeme: ")", Span: l.makeSpan(startLine, startCol, l.col)}
		case '{':
			return Token{Kind: TokLBrace, Lexeme: "{", Span: l.makeSpan(startLine, startCol, l.col)}
		case '}':
			return Token{Kind: TokRBrace, Lexeme: "}", Span: l.makeSpan(startLine, startCol, l.col)}
		case '[':
			return Token{Kind: TokLBracket, Lexeme: "[", Span: l.makeSpan(startLine, startCol, l.col)}
		case ']':
			return Token{Kind: TokRBracket, Lexeme: "]", Span: l.makeSpan(startLine, startCol, l.col)}
		default:
			if l.diags != nil {
				l.diags.AddError("E0002", l.makeSpan(startLine, startCol, l.col), fmt.Sprintf("unexpected character %q", ch))
			}
			return Token{Kind: TokError, Lexeme: string(ch), Span: l.makeSpan(startLine, startCol, l.col)}
		}
	}
}

func (l *Lexer) lexIdent(startLine, startCol int) Token {
	var sb strings.Builder
	for !l.eof() && isIdentPart(l.peek()) {
		sb.WriteRune(l.advance())
	}
	lexeme := sb.String()
	kind := TokIdent
	if kw, ok := keywords[lexeme]; ok {
		kind = kw
	}
	return Token{
		Kind:   kind,
		Lexeme: lexeme,
		Span:   l.makeSpan(startLine, startCol, l.col),
	}
}

func (l *Lexer) lexNumber(startLine, startCol int) Token {
	var sb strings.Builder
	isFloat := false

	if l.peek() == '0' && (l.peekNext() == 'x' || l.peekNext() == 'X') {
		sb.WriteRune(l.advance())
		sb.WriteRune(l.advance())
		for !l.eof() && (isHexDigit(l.peek()) || l.peek() == '_') {
			ch := l.advance()
			if ch != '_' {
				sb.WriteRune(ch)
			}
		}
		return Token{Kind: TokInt, Lexeme: sb.String(), Span: l.makeSpan(startLine, startCol, l.col)}
	}

	if l.peek() == '0' && (l.peekNext() == 'b' || l.peekNext() == 'B') {
		sb.WriteRune(l.advance())
		sb.WriteRune(l.advance())
		for !l.eof() && (l.peek() == '0' || l.peek() == '1' || l.peek() == '_') {
			ch := l.advance()
			if ch != '_' {
				sb.WriteRune(ch)
			}
		}
		return Token{Kind: TokInt, Lexeme: sb.String(), Span: l.makeSpan(startLine, startCol, l.col)}
	}

	for !l.eof() && ((l.peek() >= '0' && l.peek() <= '9') || l.peek() == '_') {
		ch := l.advance()
		if ch != '_' {
			sb.WriteRune(ch)
		}
	}

	if l.peek() == '.' && l.peekNext() >= '0' && l.peekNext() <= '9' {
		isFloat = true
		sb.WriteRune(l.advance())
		for !l.eof() && ((l.peek() >= '0' && l.peek() <= '9') || l.peek() == '_') {
			ch := l.advance()
			if ch != '_' {
				sb.WriteRune(ch)
			}
		}
	}

	if l.peek() == 'e' || l.peek() == 'E' {
		isFloat = true
		sb.WriteRune(l.advance())
		if l.peek() == '+' || l.peek() == '-' {
			sb.WriteRune(l.advance())
		}
		for !l.eof() && (l.peek() >= '0' && l.peek() <= '9') {
			sb.WriteRune(l.advance())
		}
	}

	kind := TokInt
	if isFloat {
		kind = TokFloat
	}
	return Token{Kind: kind, Lexeme: sb.String(), Span: l.makeSpan(startLine, startCol, l.col)}
}

func (l *Lexer) lexString(startLine, startCol int) Token {
	l.advance() // opening '"'
	var sb strings.Builder
	for !l.eof() {
		ch := l.peek()
		if ch == '"' {
			l.advance()
			return Token{Kind: TokString, Lexeme: sb.String(), Span: l.makeSpan(startLine, startCol, l.col)}
		}
		if ch == '\n' {
			break
		}
		if ch == '\\' {
			l.advance()
			esc, ok := l.readEscape()
			if !ok && l.diags != nil {
				l.diags.AddError("E0003", l.makeSpan(l.line, l.col-1, l.col), "invalid escape sequence in string literal")
			}
			sb.WriteRune(esc)
			continue
		}
		sb.WriteRune(l.advance())
	}
	if l.diags != nil {
		l.diags.AddError("E0004", l.makeSpan(startLine, startCol, l.col), "unterminated string literal")
	}
	return Token{Kind: TokError, Lexeme: sb.String(), Span: l.makeSpan(startLine, startCol, l.col)}
}

func (l *Lexer) lexChar(startLine, startCol int) Token {
	l.advance() // opening '\''
	if l.eof() || l.peek() == '\n' {
		if l.diags != nil {
			l.diags.AddError("E0005", l.makeSpan(startLine, startCol, l.col), "unterminated char literal")
		}
		return Token{Kind: TokError, Span: l.makeSpan(startLine, startCol, l.col)}
	}
	var ch rune
	if l.peek() == '\\' {
		l.advance()
		esc, ok := l.readEscape()
		if !ok && l.diags != nil {
			l.diags.AddError("E0003", l.makeSpan(l.line, l.col-1, l.col), "invalid escape sequence in char literal")
		}
		ch = esc
	} else {
		ch = l.advance()
	}
	if l.peek() != '\'' {
		if l.diags != nil {
			l.diags.AddError("E0005", l.makeSpan(startLine, startCol, l.col), "unterminated char literal")
		}
		return Token{Kind: TokError, Lexeme: string(ch), Span: l.makeSpan(startLine, startCol, l.col)}
	}
	l.advance() // closing '\''
	return Token{Kind: TokChar, Lexeme: string(ch), Span: l.makeSpan(startLine, startCol, l.col)}
}

func (l *Lexer) readEscape() (rune, bool) {
	if l.eof() {
		return 0, false
	}
	ch := l.advance()
	switch ch {
	case 'n':
		return '\n', true
	case 't':
		return '\t', true
	case 'r':
		return '\r', true
	case '\\':
		return '\\', true
	case '"':
		return '"', true
	case '\'':
		return '\'', true
	case '0':
		return 0, true
	default:
		return ch, false
	}
}

func isIdentStart(ch rune) bool {
	return (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') || ch == '_' || unicode.IsLetter(ch)
}

func isIdentPart(ch rune) bool {
	return isIdentStart(ch) || (ch >= '0' && ch <= '9')
}

func isHexDigit(ch rune) bool {
	return (ch >= '0' && ch <= '9') || (ch >= 'a' && ch <= 'f') || (ch >= 'A' && ch <= 'F')
}
