package parser

import (
	"fmt"
	"strings"
	"unicode"
)

// TokenType represents the type of a token
type TokenType int

const (
	TokenEOF TokenType = iota
	TokenNewline
	TokenComment
	TokenString
	TokenArrow    // ->
	TokenDepArrow // -->
	TokenColon    // :
	TokenKeyword  // stream-aligned, platform, etc.
	TokenError
)

func (t TokenType) String() string {
	switch t {
	case TokenEOF:
		return "EOF"
	case TokenNewline:
		return "NEWLINE"
	case TokenComment:
		return "COMMENT"
	case TokenString:
		return "STRING"
	case TokenArrow:
		return "ARROW"
	case TokenDepArrow:
		return "DEP_ARROW"
	case TokenColon:
		return "COLON"
	case TokenKeyword:
		return "KEYWORD"
	case TokenError:
		return "ERROR"
	default:
		return "UNKNOWN"
	}
}

// Keywords for team types
var teamTypeKeywords = map[string]bool{
	"stream-aligned":        true,
	"platform":              true,
	"enabling":              true,
	"complicated-subsystem": true,
}

// Keywords for interaction modes
var interactionKeywords = map[string]bool{
	"collaboration":  true,
	"x-as-a-service": true,
	"facilitating":   true,
}

// IsTeamTypeKeyword returns true if the value is a team type keyword
func IsTeamTypeKeyword(value string) bool {
	return teamTypeKeywords[value]
}

// IsInteractionKeyword returns true if the value is an interaction mode keyword
func IsInteractionKeyword(value string) bool {
	return interactionKeywords[value]
}

// Token represents a lexical token
type Token struct {
	Type   TokenType
	Value  string
	Line   int
	Column int
}

func (t Token) String() string {
	return fmt.Sprintf("%s(%q) at %d:%d", t.Type, t.Value, t.Line, t.Column)
}

// Lexer tokenizes .tt input
type Lexer struct {
	input  string
	pos    int
	line   int
	column int
}

// NewLexer creates a new lexer
func NewLexer(input string) *Lexer {
	return &Lexer{
		input:  input,
		pos:    0,
		line:   1,
		column: 1,
	}
}

// Tokenize tokenizes the entire input
func (l *Lexer) Tokenize() ([]Token, error) {
	var tokens []Token

	for {
		tok, err := l.nextToken()
		if err != nil {
			return nil, err
		}
		tokens = append(tokens, tok)
		if tok.Type == TokenEOF {
			break
		}
	}

	return tokens, nil
}

func (l *Lexer) nextToken() (Token, error) {
	l.skipWhitespace()

	if l.pos >= len(l.input) {
		return Token{Type: TokenEOF, Line: l.line, Column: l.column}, nil
	}

	ch := l.input[l.pos]
	startLine := l.line
	startColumn := l.column

	// Newline
	if ch == '\n' {
		l.advance()
		return Token{Type: TokenNewline, Value: "\n", Line: startLine, Column: startColumn}, nil
	}

	// Comment
	if ch == '#' {
		return l.readComment(), nil
	}

	// String
	if ch == '"' {
		return l.readString()
	}

	// Arrow or dependency arrow
	if ch == '-' {
		return l.readArrow()
	}

	// Colon
	if ch == ':' {
		l.advance()
		return Token{Type: TokenColon, Value: ":", Line: startLine, Column: startColumn}, nil
	}

	// Keyword (starts with letter)
	if unicode.IsLetter(rune(ch)) {
		return l.readKeyword(), nil
	}

	return Token{
		Type:   TokenError,
		Value:  fmt.Sprintf("unexpected character: %c", ch),
		Line:   startLine,
		Column: startColumn,
	}, fmt.Errorf("unexpected character '%c' at line %d, column %d", ch, startLine, startColumn)
}

func (l *Lexer) advance() {
	if l.pos < len(l.input) {
		if l.input[l.pos] == '\n' {
			l.line++
			l.column = 1
		} else {
			l.column++
		}
		l.pos++
	}
}

func (l *Lexer) skipWhitespace() {
	for l.pos < len(l.input) {
		ch := l.input[l.pos]
		if ch == ' ' || ch == '\t' || ch == '\r' {
			l.advance()
		} else {
			break
		}
	}
}

func (l *Lexer) readComment() Token {
	startLine := l.line
	startColumn := l.column
	l.advance() // skip #

	start := l.pos
	for l.pos < len(l.input) && l.input[l.pos] != '\n' {
		l.advance()
	}

	return Token{
		Type:   TokenComment,
		Value:  strings.TrimSpace(l.input[start:l.pos]),
		Line:   startLine,
		Column: startColumn,
	}
}

func (l *Lexer) readString() (Token, error) {
	startLine := l.line
	startColumn := l.column
	l.advance() // skip opening quote

	start := l.pos
	for l.pos < len(l.input) && l.input[l.pos] != '"' {
		if l.input[l.pos] == '\n' {
			return Token{
				Type:   TokenError,
				Value:  "unterminated string",
				Line:   startLine,
				Column: startColumn,
			}, fmt.Errorf("unterminated string at line %d, column %d", startLine, startColumn)
		}
		l.advance()
	}

	if l.pos >= len(l.input) {
		return Token{
			Type:   TokenError,
			Value:  "unterminated string",
			Line:   startLine,
			Column: startColumn,
		}, fmt.Errorf("unterminated string at line %d, column %d", startLine, startColumn)
	}

	value := l.input[start:l.pos]
	l.advance() // skip closing quote

	return Token{
		Type:   TokenString,
		Value:  value,
		Line:   startLine,
		Column: startColumn,
	}, nil
}

func (l *Lexer) readArrow() (Token, error) {
	startLine := l.line
	startColumn := l.column

	l.advance() // skip first -

	if l.pos >= len(l.input) {
		return Token{
			Type:   TokenError,
			Value:  "unexpected end of input after -",
			Line:   startLine,
			Column: startColumn,
		}, fmt.Errorf("unexpected end of input after '-' at line %d, column %d", startLine, startColumn)
	}

	// Check for --> (dependency arrow)
	if l.input[l.pos] == '-' {
		l.advance()
		if l.pos >= len(l.input) || l.input[l.pos] != '>' {
			return Token{
				Type:   TokenError,
				Value:  "expected > after --",
				Line:   startLine,
				Column: startColumn,
			}, fmt.Errorf("expected '>' after '--' at line %d, column %d", startLine, startColumn)
		}
		l.advance()
		return Token{Type: TokenDepArrow, Value: "-->", Line: startLine, Column: startColumn}, nil
	}

	// Check for -> (interaction arrow)
	if l.input[l.pos] == '>' {
		l.advance()
		return Token{Type: TokenArrow, Value: "->", Line: startLine, Column: startColumn}, nil
	}

	return Token{
		Type:   TokenError,
		Value:  "expected > or - after -",
		Line:   startLine,
		Column: startColumn,
	}, fmt.Errorf("expected '>' or '-' after '-' at line %d, column %d", startLine, startColumn)
}

func (l *Lexer) readKeyword() Token {
	startLine := l.line
	startColumn := l.column
	start := l.pos

	// Read until we hit whitespace or special character
	for l.pos < len(l.input) {
		ch := l.input[l.pos]
		if unicode.IsLetter(rune(ch)) || ch == '-' {
			l.advance()
		} else {
			break
		}
	}

	value := l.input[start:l.pos]
	return Token{
		Type:   TokenKeyword,
		Value:  value,
		Line:   startLine,
		Column: startColumn,
	}
}
