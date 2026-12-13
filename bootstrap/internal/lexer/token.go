package lexer

import "github.com/Veyralang/Veyra/bootstrap/internal/diag"

// TokenKind represents the lexical category of a token.
type TokenKind int

const (
	TokEOF TokenKind = iota
	TokError

	// Identifiers and literals
	TokIdent
	TokInt
	TokFloat
	TokString
	TokChar
	TokDocComment

	// Keywords
	TokFn
	TokLet
	TokVar
	TokConst
	TokReturn
	TokIf
	TokElse
	TokWhile
	TokFor
	TokIn
	TokBreak
	TokContinue
	TokStruct
	TokEnum
	TokImpl
	TokMatch
	TokImport
	TokExtern
	TokPub
	TokType
	TokAs
	TokAsync
	TokAwait
	TokTrue
	TokFalse
	TokNone
	TokTest

	// Operators
	TokPlus      // +
	TokMinus     // -
	TokStar      // *
	TokSlash     // /
	TokPercent   // %
	TokEq        // ==
	TokNeq       // !=
	TokLt        // <
	TokLte       // <=
	TokGt        // >
	TokGte       // >=
	TokAnd       // &&
	TokOr        // ||
	TokNot       // !
	TokAssign    // =
	TokPlusEq    // +=
	TokMinusEq   // -=
	TokStarEq    // *=
	TokSlashEq   // /=
	TokArrow     // ->
	TokFatArrow  // =>
	TokColonColon // ::
	TokDot       // .
	TokDotDot    // ..
	TokAmp       // &
	TokPipe      // |
	TokQuestion  // ?

	// Delimiters
	TokComma    // ,
	TokColon    // :
	TokSemi     // ;
	TokLParen   // (
	TokRParen   // )
	TokLBrace   // {
	TokRBrace   // }
	TokLBracket // [
	TokRBracket // ]
)

var keywords = map[string]TokenKind{
	"fn":       TokFn,
	"let":      TokLet,
	"var":      TokVar,
	"const":    TokConst,
	"return":   TokReturn,
	"if":       TokIf,
	"else":     TokElse,
	"while":    TokWhile,
	"for":      TokFor,
	"in":       TokIn,
	"break":    TokBreak,
	"continue": TokContinue,
	"struct":   TokStruct,
	"enum":     TokEnum,
	"impl":     TokImpl,
	"match":    TokMatch,
	"import":   TokImport,
	"extern":   TokExtern,
	"pub":      TokPub,
	"type":     TokType,
	"as":       TokAs,
	"async":    TokAsync,
	"await":    TokAwait,
	"true":     TokTrue,
	"false":    TokFalse,
	"none":     TokNone,
	"test":     TokTest,
}

var tokenNames = map[TokenKind]string{
	TokEOF:        "EOF",
	TokError:      "ERROR",
	TokIdent:      "IDENT",
	TokInt:        "INT",
	TokFloat:      "FLOAT",
	TokString:     "STRING",
	TokChar:       "CHAR",
	TokDocComment: "DOC_COMMENT",
	TokFn:         "fn",
	TokLet:        "let",
	TokVar:        "var",
	TokConst:      "const",
	TokReturn:     "return",
	TokIf:         "if",
	TokElse:       "else",
	TokWhile:      "while",
	TokFor:        "for",
	TokIn:         "in",
	TokBreak:      "break",
	TokContinue:   "continue",
	TokStruct:     "struct",
	TokEnum:       "enum",
	TokImpl:       "impl",
	TokMatch:      "match",
	TokImport:     "import",
	TokExtern:     "extern",
	TokPub:        "pub",
	TokType:       "type",
	TokAs:         "as",
	TokAsync:      "async",
	TokAwait:      "await",
	TokTrue:       "true",
	TokFalse:      "false",
	TokNone:       "none",
	TokTest:       "test",
	TokPlus:       "+",
	TokMinus:      "-",
	TokStar:       "*",
	TokSlash:      "/",
	TokPercent:    "%",
	TokEq:         "==",
	TokNeq:        "!=",
	TokLt:         "<",
	TokLte:        "<=",
	TokGt:         ">",
	TokGte:        ">=",
	TokAnd:        "&&",
	TokOr:         "||",
	TokNot:        "!",
	TokAssign:     "=",
	TokPlusEq:     "+=",
	TokMinusEq:    "-=",
	TokStarEq:     "*=",
	TokSlashEq:    "/=",
	TokArrow:      "->",
	TokFatArrow:   "=>",
	TokColonColon: "::",
	TokDot:        ".",
	TokDotDot:     "..",
	TokAmp:        "&",
	TokPipe:       "|",
	TokQuestion:   "?",
	TokComma:      ",",
	TokColon:      ":",
	TokSemi:       ";",
	TokLParen:     "(",
	TokRParen:     ")",
	TokLBrace:     "{",
	TokRBrace:     "}",
	TokLBracket:   "[",
	TokRBracket:   "]",
}

// String returns a human-readable representation of a TokenKind.
func (k TokenKind) String() string {
	if s, ok := tokenNames[k]; ok {
		return s
	}
	return "UNKNOWN"
}

// Token represents a single lexical unit in Veyra source code.
type Token struct {
	Kind   TokenKind
	Lexeme string
	Span   diag.Span
}
