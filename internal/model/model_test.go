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

func TestIsVertical(t *testing.T) {
	types := []TeamType{StreamAligned, Platform, Enabling, ComplicatedSubsystem}
	for _, tt := range types {
		if tt.IsVertical() {
			t.Errorf("TeamType(%d).IsVertical() = true, want false", tt)
		}
	}
}

func TestIsOctagon(t *testing.T) {
	tests := []struct {
		teamType TeamType
		expected bool
	}{
		{StreamAligned, false},
		{Platform, false},
		{Enabling, false},
		{ComplicatedSubsystem, true},
	}

	for _, tt := range tests {
		if got := tt.teamType.IsOctagon(); got != tt.expected {
			t.Errorf("TeamType(%d).IsOctagon() = %v, want %v", tt.teamType, got, tt.expected)
		}
	}
}

func TestTeamTypeStringDefault(t *testing.T) {
	// Test that an invalid TeamType returns "unknown"
	invalid := TeamType(99)
	if got := invalid.String(); got != "unknown" {
		t.Errorf("TeamType(99).String() = %q, want %q", got, "unknown")
	}
}

func TestTeamTypeColorDefault(t *testing.T) {
	// Test that an invalid TeamType returns the default gray color
	invalid := TeamType(99)
	c := invalid.Color()
	// Default should be gray #EBEBEF
	expected := color.RGBA{R: 0xEB, G: 0xEB, B: 0xEF, A: 255}
	if c != expected {
		t.Errorf("TeamType(99).Color() = %v, want %v", c, expected)
	}
}

func TestTeamTypeBorderColorDefault(t *testing.T) {
	// Test that an invalid TeamType returns the default gray border
	invalid := TeamType(99)
	c := invalid.BorderColor()
	// Default should be #9B99AF
	expected := color.RGBA{R: 0x9B, G: 0x99, B: 0xAF, A: 255}
	if c != expected {
		t.Errorf("TeamType(99).BorderColor() = %v, want %v", c, expected)
	}
}

func TestInteractionModeStringDefault(t *testing.T) {
	// Test that an invalid InteractionMode returns "unknown"
	invalid := InteractionMode(99)
	if got := invalid.String(); got != "unknown" {
		t.Errorf("InteractionMode(99).String() = %q, want %q", got, "unknown")
	}
}

func TestInteractionModeShapeColor(t *testing.T) {
	tests := []struct {
		mode     InteractionMode
		expected color.RGBA
	}{
		{Collaboration, color.RGBA{R: 0xD0, G: 0xC0, B: 0xF0, A: 255}},
		{XAsAService, color.RGBA{R: 0xE0, G: 0xE0, B: 0xE0, A: 255}},
		{Facilitating, color.RGBA{R: 0xC0, G: 0xE8, B: 0xC0, A: 255}},
	}

	for _, tt := range tests {
		if got := tt.mode.ShapeColor(); got != tt.expected {
			t.Errorf("InteractionMode(%d).ShapeColor() = %v, want %v", tt.mode, got, tt.expected)
		}
	}
}

func TestInteractionModeShapeColorDefault(t *testing.T) {
	invalid := InteractionMode(99)
	c := invalid.ShapeColor()
	expected := color.RGBA{R: 0xD0, G: 0xD0, B: 0xD0, A: 255}
	if c != expected {
		t.Errorf("InteractionMode(99).ShapeColor() = %v, want %v", c, expected)
	}
}

func TestInteractionModeShapeBorderColor(t *testing.T) {
	tests := []struct {
		mode     InteractionMode
		expected color.RGBA
	}{
		{Collaboration, color.RGBA{R: 0x7B, G: 0x68, B: 0xEE, A: 255}},
		{XAsAService, color.RGBA{R: 0x70, G: 0x70, B: 0x70, A: 255}},
		{Facilitating, color.RGBA{R: 0x4C, G: 0x8C, B: 0x4C, A: 255}},
	}

	for _, tt := range tests {
		if got := tt.mode.ShapeBorderColor(); got != tt.expected {
			t.Errorf("InteractionMode(%d).ShapeBorderColor() = %v, want %v", tt.mode, got, tt.expected)
		}
	}
}

func TestInteractionModeShapeBorderColorDefault(t *testing.T) {
	invalid := InteractionMode(99)
	c := invalid.ShapeBorderColor()
	expected := color.RGBA{R: 0x70, G: 0x70, B: 0x70, A: 255}
	if c != expected {
		t.Errorf("InteractionMode(99).ShapeBorderColor() = %v, want %v", c, expected)
	}
}
