package parser

import (
	"testing"

	"topo/internal/model"
)

func TestParseTeamDeclaration(t *testing.T) {
	input := `stream-aligned "Checkout Team"`
	diagram, errors := Parse(input)
	if len(errors) > 0 {
		t.Fatalf("unexpected errors: %v", errors)
	}

	if len(diagram.Teams) != 1 {
		t.Fatalf("expected 1 team, got %d", len(diagram.Teams))
	}

	team := diagram.Teams[0]
	if team.Name != "Checkout Team" {
		t.Errorf("expected team name 'Checkout Team', got %q", team.Name)
	}
	if team.Type != model.StreamAligned {
		t.Errorf("expected team type StreamAligned, got %v", team.Type)
	}
}

func TestParseAllTeamTypes(t *testing.T) {
	input := `stream-aligned "A"
platform "B"
enabling "C"
complicated-subsystem "D"`

	diagram, errors := Parse(input)
	if len(errors) > 0 {
		t.Fatalf("unexpected errors: %v", errors)
	}

	if len(diagram.Teams) != 4 {
		t.Fatalf("expected 4 teams, got %d", len(diagram.Teams))
	}

	expected := []struct {
		name     string
		teamType model.TeamType
	}{
		{"A", model.StreamAligned},
		{"B", model.Platform},
		{"C", model.Enabling},
		{"D", model.ComplicatedSubsystem},
	}

	for i, exp := range expected {
		if diagram.Teams[i].Name != exp.name {
			t.Errorf("team %d: expected name %q, got %q", i, exp.name, diagram.Teams[i].Name)
		}
		if diagram.Teams[i].Type != exp.teamType {
			t.Errorf("team %d: expected type %v, got %v", i, exp.teamType, diagram.Teams[i].Type)
		}
	}
}

func TestParseInteraction(t *testing.T) {
	input := `stream-aligned "A"
platform "B"
"A" -> "B" : x-as-a-service`

	diagram, errors := Parse(input)
	if len(errors) > 0 {
		t.Fatalf("unexpected errors: %v", errors)
	}

	if len(diagram.Interactions) != 1 {
		t.Fatalf("expected 1 interaction, got %d", len(diagram.Interactions))
	}

	interaction := diagram.Interactions[0]
	if interaction.From != "A" {
		t.Errorf("expected from 'A', got %q", interaction.From)
	}
	if interaction.To != "B" {
		t.Errorf("expected to 'B', got %q", interaction.To)
	}
	if interaction.Mode != model.XAsAService {
		t.Errorf("expected mode XAsAService, got %v", interaction.Mode)
	}
}

func TestParseAllInteractionModes(t *testing.T) {
	input := `stream-aligned "A"
stream-aligned "B"
stream-aligned "C"
enabling "D"
"A" -> "B" : collaboration
"A" -> "C" : x-as-a-service
"D" -> "A" : facilitating`

	diagram, errors := Parse(input)
	if len(errors) > 0 {
		t.Fatalf("unexpected errors: %v", errors)
	}

	if len(diagram.Interactions) != 3 {
		t.Fatalf("expected 3 interactions, got %d", len(diagram.Interactions))
	}

	modes := []model.InteractionMode{model.Collaboration, model.XAsAService, model.Facilitating}
	for i, mode := range modes {
		if diagram.Interactions[i].Mode != mode {
			t.Errorf("interaction %d: expected mode %v, got %v", i, mode, diagram.Interactions[i].Mode)
		}
	}
}

func TestParseDependency(t *testing.T) {
	input := `stream-aligned "A"
stream-aligned "B"
"A" --> "B"`

	diagram, errors := Parse(input)
	if len(errors) > 0 {
		t.Fatalf("unexpected errors: %v", errors)
	}

	if len(diagram.Dependencies) != 1 {
		t.Fatalf("expected 1 dependency, got %d", len(diagram.Dependencies))
	}

	dep := diagram.Dependencies[0]
	if dep.From != "A" || dep.To != "B" {
		t.Errorf("expected A --> B, got %s --> %s", dep.From, dep.To)
	}
}

func TestParseDependencyWithLabel(t *testing.T) {
	input := `stream-aligned "A"
stream-aligned "B"
"A" --> "B" : api`

	diagram, errors := Parse(input)
	if len(errors) > 0 {
		t.Fatalf("unexpected errors: %v", errors)
	}

	if len(diagram.Dependencies) != 1 {
		t.Fatalf("expected 1 dependency, got %d", len(diagram.Dependencies))
	}

	if diagram.Dependencies[0].Label != "api" {
		t.Errorf("expected label 'api', got %q", diagram.Dependencies[0].Label)
	}
}

func TestParseWithComments(t *testing.T) {
	input := `# Header comment
stream-aligned "A"
# Another comment
platform "B"`

	diagram, errors := Parse(input)
	if len(errors) > 0 {
		t.Fatalf("unexpected errors: %v", errors)
	}

	if len(diagram.Teams) != 2 {
		t.Errorf("expected 2 teams, got %d", len(diagram.Teams))
	}
}

func TestParseDuplicateTeam(t *testing.T) {
	input := `stream-aligned "A"
platform "A"`

	_, errors := Parse(input)
	if len(errors) == 0 {
		t.Fatal("expected error for duplicate team")
	}
}

func TestParseInvalidInteractionMode(t *testing.T) {
	input := `stream-aligned "A"
stream-aligned "B"
"A" -> "B" : invalid-mode`

	_, errors := Parse(input)
	if len(errors) == 0 {
		t.Fatal("expected error for invalid interaction mode")
	}
}

func TestValidateUnknownTeamInInteraction(t *testing.T) {
	input := `stream-aligned "A"
"A" -> "Unknown" : collaboration`

	diagram, parseErrors := Parse(input)
	if len(parseErrors) > 0 {
		t.Fatalf("unexpected parse errors: %v", parseErrors)
	}

	validationErrors := Validate(diagram)
	if len(validationErrors) == 0 {
		t.Fatal("expected validation error for unknown team")
	}
}

func TestValidateUnknownTeamInDependency(t *testing.T) {
	input := `stream-aligned "A"
"A" --> "Unknown"`

	diagram, parseErrors := Parse(input)
	if len(parseErrors) > 0 {
		t.Fatalf("unexpected parse errors: %v", parseErrors)
	}

	validationErrors := Validate(diagram)
	if len(validationErrors) == 0 {
		t.Fatal("expected validation error for unknown team")
	}
}

func TestParseEmptyInput(t *testing.T) {
	input := ``
	diagram, errors := Parse(input)
	if len(errors) > 0 {
		t.Fatalf("unexpected errors: %v", errors)
	}
	if len(diagram.Teams) != 0 {
		t.Errorf("expected 0 teams for empty input, got %d", len(diagram.Teams))
	}
}

func TestParseComplexDiagram(t *testing.T) {
	input := `# Full example
stream-aligned "Checkout"
platform "Payment Gateway"
enabling "Platform Engineering"
complicated-subsystem "ML Pipeline"

"Checkout" -> "Payment Gateway" : x-as-a-service
"Platform Engineering" -> "Checkout" : facilitating
"Checkout" --> "ML Pipeline" : predictions`

	diagram, errors := Parse(input)
	if len(errors) > 0 {
		t.Fatalf("unexpected errors: %v", errors)
	}

	if len(diagram.Teams) != 4 {
		t.Errorf("expected 4 teams, got %d", len(diagram.Teams))
	}
	if len(diagram.Interactions) != 2 {
		t.Errorf("expected 2 interactions, got %d", len(diagram.Interactions))
	}
	if len(diagram.Dependencies) != 1 {
		t.Errorf("expected 1 dependency, got %d", len(diagram.Dependencies))
	}
}
