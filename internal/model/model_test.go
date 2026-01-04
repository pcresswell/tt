package model

import (
	"image/color"
	"testing"
)

func TestTeamTypeString(t *testing.T) {
	tests := []struct {
		teamType TeamType
		expected string
	}{
		{StreamAligned, "stream-aligned"},
		{Platform, "platform"},
		{Enabling, "enabling"},
		{ComplicatedSubsystem, "complicated-subsystem"},
	}

	for _, tt := range tests {
		if got := tt.teamType.String(); got != tt.expected {
			t.Errorf("TeamType(%d).String() = %q, want %q", tt.teamType, got, tt.expected)
		}
	}
}

func TestParseTeamType(t *testing.T) {
	tests := []struct {
		input    string
		expected TeamType
		ok       bool
	}{
		{"stream-aligned", StreamAligned, true},
		{"platform", Platform, true},
		{"enabling", Enabling, true},
		{"complicated-subsystem", ComplicatedSubsystem, true},
		{"invalid", 0, false},
		{"", 0, false},
	}

	for _, tt := range tests {
		got, ok := ParseTeamType(tt.input)
		if ok != tt.ok {
			t.Errorf("ParseTeamType(%q) ok = %v, want %v", tt.input, ok, tt.ok)
		}
		if ok && got != tt.expected {
			t.Errorf("ParseTeamType(%q) = %v, want %v", tt.input, got, tt.expected)
		}
	}
}

func TestTeamTypeColor(t *testing.T) {
	// Just verify colors are non-zero RGBA values
	types := []TeamType{StreamAligned, Platform, Enabling, ComplicatedSubsystem}
	for _, tt := range types {
		c := tt.Color()
		if c.A == 0 {
			t.Errorf("TeamType(%d).Color() has zero alpha", tt)
		}
	}
}

func TestTeamTypeBorderColor(t *testing.T) {
	// Verify border colors are darker than fill colors
	types := []TeamType{StreamAligned, Platform, Enabling, ComplicatedSubsystem}
	for _, tt := range types {
		fill := tt.Color()
		border := tt.BorderColor()

		// Border should be generally darker (lower RGB values)
		fillSum := int(fill.R) + int(fill.G) + int(fill.B)
		borderSum := int(border.R) + int(border.G) + int(border.B)
		if borderSum >= fillSum {
			t.Errorf("TeamType(%d) border color should be darker than fill color", tt)
		}
	}
}

func TestInteractionModeString(t *testing.T) {
	tests := []struct {
		mode     InteractionMode
		expected string
	}{
		{Collaboration, "collaboration"},
		{XAsAService, "x-as-a-service"},
		{Facilitating, "facilitating"},
	}

	for _, tt := range tests {
		if got := tt.mode.String(); got != tt.expected {
			t.Errorf("InteractionMode(%d).String() = %q, want %q", tt.mode, got, tt.expected)
		}
	}
}

func TestParseInteractionMode(t *testing.T) {
	tests := []struct {
		input    string
		expected InteractionMode
		ok       bool
	}{
		{"collaboration", Collaboration, true},
		{"x-as-a-service", XAsAService, true},
		{"facilitating", Facilitating, true},
		{"invalid", 0, false},
		{"", 0, false},
	}

	for _, tt := range tests {
		got, ok := ParseInteractionMode(tt.input)
		if ok != tt.ok {
			t.Errorf("ParseInteractionMode(%q) ok = %v, want %v", tt.input, ok, tt.ok)
		}
		if ok && got != tt.expected {
			t.Errorf("ParseInteractionMode(%q) = %v, want %v", tt.input, got, tt.expected)
		}
	}
}

func TestDiagramStructure(t *testing.T) {
	diagram := Diagram{
		Teams: []Team{
			{Name: "A", Type: StreamAligned},
			{Name: "B", Type: Platform},
		},
		Interactions: []Interaction{
			{From: "A", To: "B", Mode: XAsAService},
		},
		Dependencies: []Dependency{
			{From: "A", To: "B", Label: "api"},
		},
	}

	if len(diagram.Teams) != 2 {
		t.Errorf("expected 2 teams, got %d", len(diagram.Teams))
	}
	if len(diagram.Interactions) != 1 {
		t.Errorf("expected 1 interaction, got %d", len(diagram.Interactions))
	}
	if len(diagram.Dependencies) != 1 {
		t.Errorf("expected 1 dependency, got %d", len(diagram.Dependencies))
	}
}

func TestColorValues(t *testing.T) {
	// Test specific color values match official Team Topologies colors
	streamAlignedColor := StreamAligned.Color()
	// #FFEDB8 = RGB(255, 237, 184)
	if streamAlignedColor != (color.RGBA{R: 0xFF, G: 0xED, B: 0xB8, A: 255}) {
		t.Errorf("StreamAligned color mismatch: got %v", streamAlignedColor)
	}

	platformColor := Platform.Color()
	// #B7CDF1 = RGB(183, 205, 241)
	if platformColor.R != 0xB7 || platformColor.G != 0xCD || platformColor.B != 0xF1 {
		t.Errorf("Platform color mismatch: got %v", platformColor)
	}
}
