package parser

import (
	"testing"
)

func TestLexerTokenizeTeamDeclaration(t *testing.T) {
	input := `stream-aligned "Checkout Team"`
	lexer := NewLexer(input)
	tokens, err := lexer.Tokenize()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expected := []struct {
		typ   TokenType
		value string
	}{
		{TokenKeyword, "stream-aligned"},
		{TokenString, "Checkout Team"},
		{TokenEOF, ""},
	}

	if len(tokens) != len(expected) {
		t.Fatalf("expected %d tokens, got %d", len(expected), len(tokens))
	}

	for i, exp := range expected {
		if tokens[i].Type != exp.typ {
			t.Errorf("token %d: expected type %v, got %v", i, exp.typ, tokens[i].Type)
		}
		if tokens[i].Value != exp.value {
			t.Errorf("token %d: expected value %q, got %q", i, exp.value, tokens[i].Value)
		}
	}
}

func TestLexerTokenizeInteraction(t *testing.T) {
	input := `"Team A" -> "Team B" : collaboration`
	lexer := NewLexer(input)
	tokens, err := lexer.Tokenize()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expected := []struct {
		typ   TokenType
		value string
	}{
		{TokenString, "Team A"},
		{TokenArrow, "->"},
		{TokenString, "Team B"},
		{TokenColon, ":"},
		{TokenKeyword, "collaboration"},
		{TokenEOF, ""},
	}

	if len(tokens) != len(expected) {
		t.Fatalf("expected %d tokens, got %d", len(expected), len(tokens))
	}

	for i, exp := range expected {
		if tokens[i].Type != exp.typ {
			t.Errorf("token %d: expected type %v, got %v", i, exp.typ, tokens[i].Type)
		}
		if tokens[i].Value != exp.value {
			t.Errorf("token %d: expected value %q, got %q", i, exp.value, tokens[i].Value)
		}
	}
}

func TestLexerTokenizeDependency(t *testing.T) {
	input := `"Team A" --> "Team B" : api`
	lexer := NewLexer(input)
	tokens, err := lexer.Tokenize()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expected := []struct {
		typ   TokenType
		value string
	}{
		{TokenString, "Team A"},
		{TokenDepArrow, "-->"},
		{TokenString, "Team B"},
		{TokenColon, ":"},
		{TokenKeyword, "api"},
		{TokenEOF, ""},
	}

	if len(tokens) != len(expected) {
		t.Fatalf("expected %d tokens, got %d", len(expected), len(tokens))
	}

	for i, exp := range expected {
		if tokens[i].Type != exp.typ {
			t.Errorf("token %d: expected type %v, got %v", i, exp.typ, tokens[i].Type)
		}
	}
}

func TestLexerTokenizeComment(t *testing.T) {
	input := `# This is a comment
stream-aligned "Team"`
	lexer := NewLexer(input)
	tokens, err := lexer.Tokenize()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if tokens[0].Type != TokenComment {
		t.Errorf("expected TokenComment, got %v", tokens[0].Type)
	}
	if tokens[0].Value != "This is a comment" {
		t.Errorf("expected comment value 'This is a comment', got %q", tokens[0].Value)
	}
}

func TestLexerLineAndColumn(t *testing.T) {
	input := `stream-aligned "A"
platform "B"`
	lexer := NewLexer(input)
	tokens, err := lexer.Tokenize()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// First token should be at line 1, column 1
	if tokens[0].Line != 1 || tokens[0].Column != 1 {
		t.Errorf("first token: expected 1:1, got %d:%d", tokens[0].Line, tokens[0].Column)
	}

	// "platform" should be at line 2
	for _, tok := range tokens {
		if tok.Value == "platform" {
			if tok.Line != 2 {
				t.Errorf("platform token: expected line 2, got line %d", tok.Line)
			}
			break
		}
	}
}

func TestLexerUnterminatedString(t *testing.T) {
	input := `stream-aligned "Unterminated`
	lexer := NewLexer(input)
	_, err := lexer.Tokenize()
	if err == nil {
		t.Fatal("expected error for unterminated string")
	}
}

func TestLexerAllTeamTypes(t *testing.T) {
	teamTypes := []string{"stream-aligned", "platform", "enabling", "complicated-subsystem"}

	for _, tt := range teamTypes {
		input := tt + ` "Test"`
		lexer := NewLexer(input)
		tokens, err := lexer.Tokenize()
		if err != nil {
			t.Fatalf("unexpected error for %s: %v", tt, err)
		}
		if tokens[0].Type != TokenKeyword || tokens[0].Value != tt {
			t.Errorf("expected keyword %s, got %v with value %q", tt, tokens[0].Type, tokens[0].Value)
		}
	}
}

func TestIsTeamTypeKeyword(t *testing.T) {
	validKeywords := []string{"stream-aligned", "platform", "enabling", "complicated-subsystem"}
	for _, kw := range validKeywords {
		if !IsTeamTypeKeyword(kw) {
			t.Errorf("expected %s to be a team type keyword", kw)
		}
	}

	invalidKeywords := []string{"collaboration", "x-as-a-service", "unknown"}
	for _, kw := range invalidKeywords {
		if IsTeamTypeKeyword(kw) {
			t.Errorf("expected %s NOT to be a team type keyword", kw)
		}
	}
}

func TestIsInteractionKeyword(t *testing.T) {
	validKeywords := []string{"collaboration", "x-as-a-service", "facilitating"}
	for _, kw := range validKeywords {
		if !IsInteractionKeyword(kw) {
			t.Errorf("expected %s to be an interaction keyword", kw)
		}
	}

	invalidKeywords := []string{"stream-aligned", "platform", "unknown"}
	for _, kw := range invalidKeywords {
		if IsInteractionKeyword(kw) {
			t.Errorf("expected %s NOT to be an interaction keyword", kw)
		}
	}
}
