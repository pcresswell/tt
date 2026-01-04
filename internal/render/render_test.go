package render

import (
	"testing"

	"topo/internal/layout"
	"topo/internal/model"
)

func TestNewRenderer(t *testing.T) {
	l := &layout.DiagramLayout{
		Teams:       []layout.TeamLayout{},
		Connections: []layout.ConnectionLayout{},
		Width:       100,
		Height:      100,
	}

	r := New(l)
	if r == nil {
		t.Error("expected renderer to be created")
	}
	if r.layout != l {
		t.Error("expected layout to be set")
	}
}

func TestRenderEmptyDiagram(t *testing.T) {
	l := &layout.DiagramLayout{
		Teams:       []layout.TeamLayout{},
		Connections: []layout.ConnectionLayout{},
		Width:       100,
		Height:      100,
	}

	r := New(l)
	img, err := r.Render()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if img == nil {
		t.Error("expected image to be rendered")
	}

	// Check image dimensions (with render scale)
	bounds := img.Bounds()
	expectedWidth := int(l.Width * renderScale)
	expectedHeight := int(l.Height * renderScale)
	if bounds.Dx() != expectedWidth {
		t.Errorf("expected width %d, got %d", expectedWidth, bounds.Dx())
	}
	if bounds.Dy() != expectedHeight {
		t.Errorf("expected height %d, got %d", expectedHeight, bounds.Dy())
	}
}

func TestRenderSingleTeam(t *testing.T) {
	l := &layout.DiagramLayout{
		Teams: []layout.TeamLayout{
			{
				Team:     model.Team{Name: "Test", Type: model.StreamAligned},
				Position: layout.Position{X: 50, Y: 50},
				Width:    150,
				Height:   80,
			},
		},
		Connections: []layout.ConnectionLayout{},
		Width:       250,
		Height:      180,
	}

	r := New(l)
	img, err := r.Render()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if img == nil {
		t.Error("expected image to be rendered")
	}
}

func TestRenderAllTeamTypes(t *testing.T) {
	teamTypes := []model.TeamType{
		model.StreamAligned,
		model.Platform,
		model.Enabling,
		model.ComplicatedSubsystem,
	}

	for _, tt := range teamTypes {
		t.Run(tt.String(), func(t *testing.T) {
			l := &layout.DiagramLayout{
				Teams: []layout.TeamLayout{
					{
						Team:     model.Team{Name: "Test", Type: tt},
						Position: layout.Position{X: 50, Y: 50},
						Width:    150,
						Height:   80,
					},
				},
				Width:  250,
				Height: 180,
			}

			r := New(l)
			img, err := r.Render()
			if err != nil {
				t.Fatalf("unexpected error rendering %s: %v", tt.String(), err)
			}
			if img == nil {
				t.Errorf("expected image to be rendered for %s", tt.String())
			}
		})
	}
}

func TestRenderWithXAsAServiceConnection(t *testing.T) {
	l := &layout.DiagramLayout{
		Teams: []layout.TeamLayout{
			{
				Team:     model.Team{Name: "A", Type: model.StreamAligned},
				Position: layout.Position{X: 50, Y: 50},
				Width:    150,
				Height:   80,
			},
			{
				Team:     model.Team{Name: "B", Type: model.Platform},
				Position: layout.Position{X: 50, Y: 200},
				Width:    150,
				Height:   80,
			},
		},
		Connections: []layout.ConnectionLayout{
			{
				From:     layout.Position{X: 125, Y: 130},
				To:       layout.Position{X: 125, Y: 200},
				FromTeam: "A",
				ToTeam:   "B",
				Mode:     model.XAsAService,
				Label:    "x-as-a-service",
			},
		},
		Width:  250,
		Height: 330,
	}

	r := New(l)
	img, err := r.Render()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if img == nil {
		t.Error("expected image to be rendered")
	}
}

func TestRenderWithFacilitatingOverlap(t *testing.T) {
	// Enabling team overlapping with target team
	l := &layout.DiagramLayout{
		Teams: []layout.TeamLayout{
			{
				Team:     model.Team{Name: "Target", Type: model.StreamAligned},
				Position: layout.Position{X: 50, Y: 50},
				Width:    150,
				Height:   80,
			},
			{
				Team:     model.Team{Name: "Enablers", Type: model.Enabling},
				Position: layout.Position{X: 150, Y: 50}, // Overlaps with Target
				Width:    150,
				Height:   80,
			},
		},
		Connections: []layout.ConnectionLayout{
			{
				From:     layout.Position{X: 175, Y: 90},
				To:       layout.Position{X: 175, Y: 90},
				FromTeam: "Enablers",
				ToTeam:   "Target",
				Mode:     model.Facilitating,
				Label:    "facilitating",
			},
		},
		Width:  350,
		Height: 180,
	}

	r := New(l)
	img, err := r.Render()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if img == nil {
		t.Error("expected image to be rendered")
	}
}

func TestRenderWithCollaborationOverlap(t *testing.T) {
	// Enabling team overlapping with target team for collaboration
	l := &layout.DiagramLayout{
		Teams: []layout.TeamLayout{
			{
				Team:     model.Team{Name: "Target", Type: model.StreamAligned},
				Position: layout.Position{X: 50, Y: 50},
				Width:    150,
				Height:   80,
			},
			{
				Team:     model.Team{Name: "Enablers", Type: model.Enabling},
				Position: layout.Position{X: 150, Y: 50}, // Overlaps with Target
				Width:    150,
				Height:   80,
			},
		},
		Connections: []layout.ConnectionLayout{
			{
				From:     layout.Position{X: 175, Y: 90},
				To:       layout.Position{X: 175, Y: 90},
				FromTeam: "Enablers",
				ToTeam:   "Target",
				Mode:     model.Collaboration,
				Label:    "collaboration",
			},
		},
		Width:  350,
		Height: 180,
	}

	r := New(l)
	img, err := r.Render()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if img == nil {
		t.Error("expected image to be rendered")
	}
}

func TestRenderNonEnablingCollaborationDoesNotDraw(t *testing.T) {
	// Collaboration between non-enabling teams should not draw overlap pattern
	l := &layout.DiagramLayout{
		Teams: []layout.TeamLayout{
			{
				Team:     model.Team{Name: "A", Type: model.StreamAligned},
				Position: layout.Position{X: 50, Y: 50},
				Width:    150,
				Height:   80,
			},
			{
				Team:     model.Team{Name: "B", Type: model.StreamAligned},
				Position: layout.Position{X: 250, Y: 50},
				Width:    150,
				Height:   80,
			},
		},
		Connections: []layout.ConnectionLayout{
			{
				From:     layout.Position{X: 200, Y: 90},
				To:       layout.Position{X: 250, Y: 90},
				FromTeam: "A",
				ToTeam:   "B",
				Mode:     model.Collaboration,
				Label:    "collaboration",
			},
		},
		Width:  450,
		Height: 180,
	}

	r := New(l)
	img, err := r.Render()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if img == nil {
		t.Error("expected image to be rendered")
	}
	// This test ensures the render doesn't crash for non-enabling collaboration
}

func TestTeamsOverlap(t *testing.T) {
	tests := []struct {
		name     string
		a, b     *layout.TeamLayout
		expected bool
	}{
		{
			name: "overlapping teams",
			a: &layout.TeamLayout{
				Position: layout.Position{X: 0, Y: 0},
				Width:    100,
				Height:   100,
			},
			b: &layout.TeamLayout{
				Position: layout.Position{X: 50, Y: 50},
				Width:    100,
				Height:   100,
			},
			expected: true,
		},
		{
			name: "non-overlapping teams horizontal",
			a: &layout.TeamLayout{
				Position: layout.Position{X: 0, Y: 0},
				Width:    100,
				Height:   100,
			},
			b: &layout.TeamLayout{
				Position: layout.Position{X: 200, Y: 0},
				Width:    100,
				Height:   100,
			},
			expected: false,
		},
		{
			name: "non-overlapping teams vertical",
			a: &layout.TeamLayout{
				Position: layout.Position{X: 0, Y: 0},
				Width:    100,
				Height:   100,
			},
			b: &layout.TeamLayout{
				Position: layout.Position{X: 0, Y: 200},
				Width:    100,
				Height:   100,
			},
			expected: false,
		},
		{
			name: "touching but not overlapping",
			a: &layout.TeamLayout{
				Position: layout.Position{X: 0, Y: 0},
				Width:    100,
				Height:   100,
			},
			b: &layout.TeamLayout{
				Position: layout.Position{X: 100, Y: 0},
				Width:    100,
				Height:   100,
			},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := teamsOverlap(tt.a, tt.b)
			if result != tt.expected {
				t.Errorf("expected %v, got %v", tt.expected, result)
			}
		})
	}
}

func TestRenderVerticalEnablingTeamOverlap(t *testing.T) {
	// Vertical enabling team (thin, tall) overlapping on right side of target
	l := &layout.DiagramLayout{
		Teams: []layout.TeamLayout{
			{
				Team:     model.Team{Name: "Target", Type: model.StreamAligned},
				Position: layout.Position{X: 50, Y: 50},
				Width:    200,
				Height:   60,
			},
			{
				Team:     model.Team{Name: "Enablers", Type: model.Enabling},
				Position: layout.Position{X: 210, Y: 20}, // Overlaps on right, extends above
				Width:    60,                              // Thin
				Height:   90,                              // Tall
			},
		},
		Connections: []layout.ConnectionLayout{
			{
				From:     layout.Position{X: 240, Y: 80},
				To:       layout.Position{X: 240, Y: 80},
				FromTeam: "Enablers",
				ToTeam:   "Target",
				Mode:     model.Facilitating,
				Label:    "facilitating",
			},
		},
		Width:  350,
		Height: 160,
	}

	r := New(l)
	img, err := r.Render()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if img == nil {
		t.Error("expected image to be rendered")
	}
}

func TestRenderElbowShapeOverlap(t *testing.T) {
	// Elbow shape: vertical enabling team at bottom-right corner of target
	l := &layout.DiagramLayout{
		Teams: []layout.TeamLayout{
			{
				Team:     model.Team{Name: "Target", Type: model.StreamAligned},
				Position: layout.Position{X: 50, Y: 50},
				Width:    200,
				Height:   60,
			},
			{
				Team:     model.Team{Name: "Enablers", Type: model.Enabling},
				Position: layout.Position{X: 210, Y: 20}, // Bottom-right elbow
				Width:    60,                              // Thin
				Height:   90,                              // Tall, bottom aligns with target bottom
			},
		},
		Connections: []layout.ConnectionLayout{
			{
				From:     layout.Position{X: 240, Y: 80},
				To:       layout.Position{X: 240, Y: 80},
				FromTeam: "Enablers",
				ToTeam:   "Target",
				Mode:     model.Collaboration,
				Label:    "collaboration",
			},
		},
		Width:  350,
		Height: 160,
	}

	r := New(l)
	img, err := r.Render()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if img == nil {
		t.Error("expected image to be rendered")
	}
}

func TestRenderWithDependency(t *testing.T) {
	l := &layout.DiagramLayout{
		Teams: []layout.TeamLayout{
			{
				Team:     model.Team{Name: "A", Type: model.StreamAligned},
				Position: layout.Position{X: 50, Y: 50},
				Width:    150,
				Height:   80,
			},
			{
				Team:     model.Team{Name: "B", Type: model.Platform},
				Position: layout.Position{X: 250, Y: 50},
				Width:    150,
				Height:   80,
			},
		},
		Connections: []layout.ConnectionLayout{
			{
				From:     layout.Position{X: 200, Y: 90},
				To:       layout.Position{X: 250, Y: 90},
				FromTeam: "A",
				ToTeam:   "B",
				Label:    "api",
				IsDashed: true,
			},
		},
		Width:  450,
		Height: 180,
	}

	r := New(l)
	img, err := r.Render()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if img == nil {
		t.Error("expected image to be rendered")
	}
}

func TestRenderMultipleTeamTypes(t *testing.T) {
	l := &layout.DiagramLayout{
		Teams: []layout.TeamLayout{
			{
				Team:     model.Team{Name: "Stream", Type: model.StreamAligned},
				Position: layout.Position{X: 50, Y: 50},
				Width:    200,
				Height:   60,
			},
			{
				Team:     model.Team{Name: "Platform", Type: model.Platform},
				Position: layout.Position{X: 50, Y: 150},
				Width:    150,
				Height:   60,
			},
			{
				Team:     model.Team{Name: "Enablers", Type: model.Enabling},
				Position: layout.Position{X: 300, Y: 50},
				Width:    150,
				Height:   60,
			},
			{
				Team:     model.Team{Name: "Subsystem", Type: model.ComplicatedSubsystem},
				Position: layout.Position{X: 250, Y: 150},
				Width:    150,
				Height:   60,
			},
		},
		Connections: []layout.ConnectionLayout{},
		Width:       500,
		Height:      260,
	}

	r := New(l)
	img, err := r.Render()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if img == nil {
		t.Error("expected image to be rendered")
	}
}

func TestRenderLargeCanvas(t *testing.T) {
	l := &layout.DiagramLayout{
		Teams: []layout.TeamLayout{
			{
				Team:     model.Team{Name: "Test", Type: model.StreamAligned},
				Position: layout.Position{X: 50, Y: 50},
				Width:    150,
				Height:   80,
			},
		},
		Width:  1000,
		Height: 800,
	}

	r := New(l)
	img, err := r.Render()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if img == nil {
		t.Error("expected image to be rendered")
	}

	bounds := img.Bounds()
	expectedWidth := int(l.Width * renderScale)
	expectedHeight := int(l.Height * renderScale)
	if bounds.Dx() != expectedWidth || bounds.Dy() != expectedHeight {
		t.Errorf("expected dimensions %dx%d, got %dx%d",
			expectedWidth, expectedHeight, bounds.Dx(), bounds.Dy())
	}
}

func TestCalculateLabelPositionWithOverlap(t *testing.T) {
	// Test that label position is shifted when there's an overlap
	l := &layout.DiagramLayout{
		Teams: []layout.TeamLayout{
			{
				Team:     model.Team{Name: "Target", Type: model.StreamAligned},
				Position: layout.Position{X: 50, Y: 50},
				Width:    200,
				Height:   60,
			},
			{
				Team:     model.Team{Name: "Enablers", Type: model.Enabling},
				Position: layout.Position{X: 200, Y: 50}, // Overlaps on right
				Width:    60,
				Height:   60,
			},
		},
		Width:  350,
		Height: 160,
	}

	r := New(l)
	r.Render() // Initialize context

	// Target team label should be shifted left due to overlap
	targetTeam := l.Teams[0]
	labelX, labelY := r.calculateLabelPosition(targetTeam)

	// Label Y should be centered
	expectedY := targetTeam.Position.Y + targetTeam.Height/2
	if labelY != expectedY {
		t.Errorf("expected label Y=%f, got %f", expectedY, labelY)
	}

	// Label X should be shifted left of center due to overlap
	centerX := targetTeam.Position.X + targetTeam.Width/2
	if labelX >= centerX {
		t.Errorf("label X should be shifted left of center: labelX=%f, centerX=%f", labelX, centerX)
	}
}

func TestCalculateLabelPositionNoOverlap(t *testing.T) {
	// Test that label position is centered when there's no overlap
	l := &layout.DiagramLayout{
		Teams: []layout.TeamLayout{
			{
				Team:     model.Team{Name: "Target", Type: model.StreamAligned},
				Position: layout.Position{X: 50, Y: 50},
				Width:    200,
				Height:   60,
			},
			{
				Team:     model.Team{Name: "Other", Type: model.Platform},
				Position: layout.Position{X: 50, Y: 150}, // No overlap
				Width:    150,
				Height:   60,
			},
		},
		Width:  300,
		Height: 260,
	}

	r := New(l)
	r.Render() // Initialize context

	// Target team label should be centered
	targetTeam := l.Teams[0]
	labelX, labelY := r.calculateLabelPosition(targetTeam)

	expectedX := targetTeam.Position.X + targetTeam.Width/2
	expectedY := targetTeam.Position.Y + targetTeam.Height/2

	if labelX != expectedX {
		t.Errorf("expected label X=%f, got %f", expectedX, labelX)
	}
	if labelY != expectedY {
		t.Errorf("expected label Y=%f, got %f", expectedY, labelY)
	}
}
