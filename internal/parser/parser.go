package parser

import (
	"fmt"

	"topo/internal/model"
)

// Parser parses .tt files into a Diagram
type Parser struct {
	tokens  []Token
	pos     int
	diagram *model.Diagram
	errors  []ParseError
}

// ParseError represents a parsing error with location information
type ParseError struct {
	Message string
	Line    int
	Column  int
}

func (e ParseError) Error() string {
	return fmt.Sprintf("line %d, column %d: %s", e.Line, e.Column, e.Message)
}

// New creates a new parser from input string
func New(input string) *Parser {
	return &Parser{
		diagram: &model.Diagram{},
	}
}

// Parse parses the input and returns a Diagram
func Parse(input string) (*model.Diagram, []ParseError) {
	lexer := NewLexer(input)
	tokens, err := lexer.Tokenize()
	if err != nil {
		return nil, []ParseError{{Message: err.Error(), Line: 1, Column: 1}}
	}

	p := &Parser{
		tokens:  tokens,
		pos:     0,
		diagram: &model.Diagram{},
		errors:  []ParseError{},
	}

	p.parse()

	if len(p.errors) > 0 {
		return nil, p.errors
	}

	return p.diagram, nil
}

func (p *Parser) parse() {
	for p.pos < len(p.tokens) {
		tok := p.current()

		switch tok.Type {
		case TokenEOF:
			return
		case TokenNewline, TokenComment:
			p.advance()
		case TokenKeyword:
			if IsTeamTypeKeyword(tok.Value) {
				p.parseTeamDeclaration()
			} else {
				p.addError(tok, fmt.Sprintf("unexpected keyword '%s'", tok.Value))
				p.advance()
			}
		case TokenString:
			// Could be start of interaction or dependency
			p.parseRelationship()
		default:
			p.addError(tok, fmt.Sprintf("unexpected token %s", tok.Type))
			p.advance()
		}
	}
}

func (p *Parser) parseTeamDeclaration() {
	// Current token is the team type keyword
	typeToken := p.current()
	teamType, ok := model.ParseTeamType(typeToken.Value)
	if !ok {
		p.addError(typeToken, fmt.Sprintf("unknown team type '%s'", typeToken.Value))
		p.advance()
		return
	}
	p.advance()

	// Skip any whitespace/newlines after keyword
	p.skipNewlines()

	// Expect a string (team name)
	if p.current().Type != TokenString {
		p.addError(p.current(), "expected team name (quoted string) after team type")
		return
	}

	nameToken := p.current()
	p.advance()

	// Check for duplicate team names
	for _, t := range p.diagram.Teams {
		if t.Name == nameToken.Value {
			p.addError(nameToken, fmt.Sprintf("duplicate team declaration '%s'", nameToken.Value))
			return
		}
	}

	p.diagram.Teams = append(p.diagram.Teams, model.Team{
		Name: nameToken.Value,
		Type: teamType,
	})
}

func (p *Parser) parseRelationship() {
	// Current token is a string (source team name)
	fromToken := p.current()
	p.advance()

	// Skip whitespace
	p.skipNewlines()

	// Expect -> or -->
	arrowTok := p.current()
	if arrowTok.Type != TokenArrow && arrowTok.Type != TokenDepArrow {
		p.addError(arrowTok, "expected '->' or '-->' after team name")
		return
	}
	isInteraction := arrowTok.Type == TokenArrow
	p.advance()

	// Skip whitespace
	p.skipNewlines()

	// Expect target team name
	if p.current().Type != TokenString {
		p.addError(p.current(), "expected team name (quoted string) after arrow")
		return
	}
	toToken := p.current()
	p.advance()

	// Skip whitespace
	p.skipNewlines()

	// Expect colon and mode/label
	if p.current().Type != TokenColon {
		if isInteraction {
			p.addError(p.current(), "expected ':' followed by interaction mode")
			return
		}
		// Dependency without label is OK
		p.diagram.Dependencies = append(p.diagram.Dependencies, model.Dependency{
			From: fromToken.Value,
			To:   toToken.Value,
		})
		return
	}
	p.advance() // skip colon

	// Skip whitespace
	p.skipNewlines()

	// Expect mode keyword or label
	if p.current().Type != TokenKeyword {
		p.addError(p.current(), "expected interaction mode or label after ':'")
		return
	}
	modeToken := p.current()
	p.advance()

	if isInteraction {
		mode, ok := model.ParseInteractionMode(modeToken.Value)
		if !ok {
			p.addError(modeToken, fmt.Sprintf("unknown interaction mode '%s' (expected 'collaboration', 'x-as-a-service', or 'facilitating')", modeToken.Value))
			return
		}
		p.diagram.Interactions = append(p.diagram.Interactions, model.Interaction{
			From: fromToken.Value,
			To:   toToken.Value,
			Mode: mode,
		})
	} else {
		// Dependency with label
		p.diagram.Dependencies = append(p.diagram.Dependencies, model.Dependency{
			From:  fromToken.Value,
			To:    toToken.Value,
			Label: modeToken.Value,
		})
	}
}

func (p *Parser) current() Token {
	if p.pos >= len(p.tokens) {
		return Token{Type: TokenEOF}
	}
	return p.tokens[p.pos]
}

func (p *Parser) advance() {
	if p.pos < len(p.tokens) {
		p.pos++
	}
}

func (p *Parser) skipNewlines() {
	for p.current().Type == TokenNewline || p.current().Type == TokenComment {
		p.advance()
	}
}

func (p *Parser) addError(tok Token, message string) {
	p.errors = append(p.errors, ParseError{
		Message: message,
		Line:    tok.Line,
		Column:  tok.Column,
	})
}

// Validate checks semantic validity of the diagram
func Validate(d *model.Diagram) []ParseError {
	var errors []ParseError
	teamNames := make(map[string]bool)

	for _, t := range d.Teams {
		teamNames[t.Name] = true
	}

	// Check that all referenced teams in interactions exist
	for _, i := range d.Interactions {
		if !teamNames[i.From] {
			errors = append(errors, ParseError{
				Message: fmt.Sprintf("unknown team '%s' in interaction", i.From),
			})
		}
		if !teamNames[i.To] {
			errors = append(errors, ParseError{
				Message: fmt.Sprintf("unknown team '%s' in interaction", i.To),
			})
		}
	}

	// Check that all referenced teams in dependencies exist
	for _, dep := range d.Dependencies {
		if !teamNames[dep.From] {
			errors = append(errors, ParseError{
				Message: fmt.Sprintf("unknown team '%s' in dependency", dep.From),
			})
		}
		if !teamNames[dep.To] {
			errors = append(errors, ParseError{
				Message: fmt.Sprintf("unknown team '%s' in dependency", dep.To),
			})
		}
	}

	return errors
}
