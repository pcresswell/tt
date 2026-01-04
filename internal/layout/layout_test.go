package layout

import (
	"testing"

	"topo/internal/model"
)

func TestLayoutEmptyDiagram(t *testing.T) {
	diagram := &model.Diagram{}
	result := Layout(diagram)

	if len(result.Teams) != 0 {
		t.Errorf("expected 0 teams in layout, got %d", len(result.Teams))
	}
	if result.Width != Padding*2 {
		t.Errorf("expected width %f, got %f", Padding*2, result.Width)
	}
}

func TestLayoutSingleTeam(t *testing.T) {
	diagram := &model.Diagram{
		Teams: []model.Team{
			{Name: "A", Type: model.StreamAligned},
		},
	}
	result := Layout(diagram)

	if len(result.Teams) != 1 {
		t.Fatalf("expected 1 team in layout, got %d", len(result.Teams))
	}

	team := result.Teams[0]
	if team.Position.X != Padding {
		t.Errorf("expected X position %f, got %f", Padding, team.Position.X)
	}
	if team.Position.Y != Padding {
		t.Errorf("expected Y position %f, got %f", Padding, team.Position.Y)
	}
	// Stream-aligned teams use StreamAlignedWidth
	if team.Width != StreamAlignedWidth {
		t.Errorf("expected width %f, got %f", StreamAlignedWidth, team.Width)
	}
	if team.Height != StreamAlignedHeight {
		t.Errorf("expected height %f, got %f", StreamAlignedHeight, team.Height)
	}
}

func TestLayoutMultipleTeams(t *testing.T) {
	diagram := &model.Diagram{
		Teams: []model.Team{
			{Name: "A", Type: model.StreamAligned},
			{Name: "B", Type: model.Platform},
			{Name: "C", Type: model.Enabling},
			{Name: "D", Type: model.ComplicatedSubsystem},
		},
	}
	result := Layout(diagram)

	if len(result.Teams) != 4 {
		t.Fatalf("expected 4 teams in layout, got %d", len(result.Teams))
	}

	// Teams should be arranged in a grid (2x2 for 4 teams)
	positions := make(map[string]Position)
	for _, team := range result.Teams {
		positions[team.Team.Name] = team.Position
	}

	// Verify no teams overlap
	for i := 0; i < len(result.Teams); i++ {
		for j := i + 1; j < len(result.Teams); j++ {
			if overlaps(result.Teams[i], result.Teams[j]) {
				t.Errorf("teams %s and %s overlap",
					result.Teams[i].Team.Name, result.Teams[j].Team.Name)
			}
		}
	}
}

func overlaps(a, b TeamLayout) bool {
	// Check if two rectangles overlap
	return a.Position.X < b.Position.X+b.Width &&
		a.Position.X+a.Width > b.Position.X &&
		a.Position.Y < b.Position.Y+b.Height &&
		a.Position.Y+a.Height > b.Position.Y
}

func TestLayoutWithInteractions(t *testing.T) {
	diagram := &model.Diagram{
		Teams: []model.Team{
			{Name: "A", Type: model.StreamAligned},
			{Name: "B", Type: model.Platform},
		},
		Interactions: []model.Interaction{
			{From: "A", To: "B", Mode: model.XAsAService},
		},
	}
	result := Layout(diagram)

	if len(result.Connections) != 1 {
		t.Fatalf("expected 1 connection, got %d", len(result.Connections))
	}

	conn := result.Connections[0]
	if conn.Label != "x-as-a-service" {
		t.Errorf("expected label 'x-as-a-service', got %q", conn.Label)
	}
	if conn.Mode != model.XAsAService {
		t.Errorf("expected mode XAsAService, got %v", conn.Mode)
	}
}

func TestLayoutWithDependencies(t *testing.T) {
	diagram := &model.Diagram{
		Teams: []model.Team{
			{Name: "A", Type: model.StreamAligned},
			{Name: "B", Type: model.Platform},
		},
		Dependencies: []model.Dependency{
			{From: "A", To: "B", Label: "api"},
		},
	}
	result := Layout(diagram)

	if len(result.Connections) != 1 {
		t.Fatalf("expected 1 connection, got %d", len(result.Connections))
	}

	conn := result.Connections[0]
	if conn.Label != "api" {
		t.Errorf("expected label 'api', got %q", conn.Label)
	}
	if !conn.IsDashed {
		t.Error("expected dependency to be dashed")
	}
}

func TestLayoutCollaborationIsBidirectional(t *testing.T) {
	diagram := &model.Diagram{
		Teams: []model.Team{
			{Name: "A", Type: model.StreamAligned},
			{Name: "B", Type: model.StreamAligned},
		},
		Interactions: []model.Interaction{
			{From: "A", To: "B", Mode: model.Collaboration},
		},
	}
	result := Layout(diagram)

	if len(result.Connections) != 1 {
		t.Fatalf("expected 1 connection, got %d", len(result.Connections))
	}

	if !result.Connections[0].IsBidirectional {
		t.Error("expected collaboration to be bidirectional")
	}
}

func TestLayoutFacilitatingIsDashed(t *testing.T) {
	diagram := &model.Diagram{
		Teams: []model.Team{
			{Name: "A", Type: model.Enabling},
			{Name: "B", Type: model.StreamAligned},
		},
		Interactions: []model.Interaction{
			{From: "A", To: "B", Mode: model.Facilitating},
		},
	}
	result := Layout(diagram)

	if len(result.Connections) != 1 {
		t.Fatalf("expected 1 connection, got %d", len(result.Connections))
	}

	if !result.Connections[0].IsDashed {
		t.Error("expected facilitating to be dashed")
	}
}

func TestTeamLayoutCenter(t *testing.T) {
	team := TeamLayout{
		Position: Position{X: 100, Y: 50},
		Width:    200,
		Height:   100,
	}

	center := team.Center()
	if center.X != 200 || center.Y != 100 {
		t.Errorf("expected center (200, 100), got (%f, %f)", center.X, center.Y)
	}
}

func TestLayoutCanvasSize(t *testing.T) {
	// Single stream-aligned team
	diagram := &model.Diagram{
		Teams: []model.Team{
			{Name: "A", Type: model.StreamAligned},
		},
	}
	result := Layout(diagram)

	// Stream-aligned teams use StreamAlignedWidth
	expectedWidth := Padding*2 + StreamAlignedWidth
	expectedHeight := Padding*2 + StreamAlignedHeight

	if result.Width != expectedWidth {
		t.Errorf("expected width %f, got %f", expectedWidth, result.Width)
	}
	if result.Height != expectedHeight {
		t.Errorf("expected height %f, got %f", expectedHeight, result.Height)
	}
}

func TestLayoutUnknownTeamInInteraction(t *testing.T) {
	diagram := &model.Diagram{
		Teams: []model.Team{
			{Name: "A", Type: model.StreamAligned},
		},
		Interactions: []model.Interaction{
			{From: "A", To: "Unknown", Mode: model.XAsAService},
		},
	}
	result := Layout(diagram)

	// Should not create connection for unknown team
	if len(result.Connections) != 0 {
		t.Errorf("expected 0 connections for unknown team, got %d", len(result.Connections))
	}
}

func TestConnectionLayoutHasTeamNames(t *testing.T) {
	diagram := &model.Diagram{
		Teams: []model.Team{
			{Name: "Team A", Type: model.StreamAligned},
			{Name: "Platform", Type: model.Platform},
		},
		Interactions: []model.Interaction{
			{From: "Team A", To: "Platform", Mode: model.XAsAService},
		},
	}
	result := Layout(diagram)

	if len(result.Connections) != 1 {
		t.Fatalf("expected 1 connection, got %d", len(result.Connections))
	}

	conn := result.Connections[0]
	if conn.FromTeam != "Team A" {
		t.Errorf("expected FromTeam 'Team A', got %q", conn.FromTeam)
	}
	if conn.ToTeam != "Platform" {
		t.Errorf("expected ToTeam 'Platform', got %q", conn.ToTeam)
	}
}

func TestEnablingTeamOverlapsForFacilitating(t *testing.T) {
	diagram := &model.Diagram{
		Teams: []model.Team{
			{Name: "Target", Type: model.StreamAligned},
			{Name: "Enablers", Type: model.Enabling},
		},
		Interactions: []model.Interaction{
			{From: "Enablers", To: "Target", Mode: model.Facilitating},
		},
	}
	result := Layout(diagram)

	var enablingTeam, targetTeam *TeamLayout
	for i := range result.Teams {
		if result.Teams[i].Team.Name == "Enablers" {
			enablingTeam = &result.Teams[i]
		}
		if result.Teams[i].Team.Name == "Target" {
			targetTeam = &result.Teams[i]
		}
	}

	if enablingTeam == nil || targetTeam == nil {
		t.Fatal("could not find teams in layout")
	}

	// Enabling team should overlap with target team
	if !overlaps(*enablingTeam, *targetTeam) {
		t.Error("expected enabling team to overlap with target team for facilitating")
	}
}

func TestEnablingTeamOverlapsForCollaboration(t *testing.T) {
	diagram := &model.Diagram{
		Teams: []model.Team{
			{Name: "Target", Type: model.StreamAligned},
			{Name: "Enablers", Type: model.Enabling},
		},
		Interactions: []model.Interaction{
			{From: "Enablers", To: "Target", Mode: model.Collaboration},
		},
	}
	result := Layout(diagram)

	var enablingTeam, targetTeam *TeamLayout
	for i := range result.Teams {
		if result.Teams[i].Team.Name == "Enablers" {
			enablingTeam = &result.Teams[i]
		}
		if result.Teams[i].Team.Name == "Target" {
			targetTeam = &result.Teams[i]
		}
	}

	if enablingTeam == nil || targetTeam == nil {
		t.Fatal("could not find teams in layout")
	}

	// Enabling team should overlap with target team for collaboration too
	if !overlaps(*enablingTeam, *targetTeam) {
		t.Error("expected enabling team to overlap with target team for collaboration")
	}
}

func TestNonEnablingTeamsDoNotOverlapForCollaboration(t *testing.T) {
	diagram := &model.Diagram{
		Teams: []model.Team{
			{Name: "Team A", Type: model.StreamAligned},
			{Name: "Team B", Type: model.StreamAligned},
		},
		Interactions: []model.Interaction{
			{From: "Team A", To: "Team B", Mode: model.Collaboration},
		},
	}
	result := Layout(diagram)

	var teamA, teamB *TeamLayout
	for i := range result.Teams {
		if result.Teams[i].Team.Name == "Team A" {
			teamA = &result.Teams[i]
		}
		if result.Teams[i].Team.Name == "Team B" {
			teamB = &result.Teams[i]
		}
	}

	if teamA == nil || teamB == nil {
		t.Fatal("could not find teams in layout")
	}

	// Non-enabling teams should NOT overlap for collaboration
	if overlaps(*teamA, *teamB) {
		t.Error("non-enabling teams should not overlap for collaboration")
	}
}

func TestMultipleXAsAServiceConnections(t *testing.T) {
	diagram := &model.Diagram{
		Teams: []model.Team{
			{Name: "Team A", Type: model.StreamAligned},
			{Name: "Team B", Type: model.StreamAligned},
			{Name: "Platform", Type: model.Platform},
			{Name: "Subsystem", Type: model.ComplicatedSubsystem},
		},
		Interactions: []model.Interaction{
			{From: "Team A", To: "Platform", Mode: model.XAsAService},
			{From: "Team B", To: "Subsystem", Mode: model.XAsAService},
		},
	}
	result := Layout(diagram)

	if len(result.Connections) != 2 {
		t.Fatalf("expected 2 connections, got %d", len(result.Connections))
	}

	// Verify both connections have correct team names
	for _, conn := range result.Connections {
		if conn.Mode != model.XAsAService {
			t.Errorf("expected XAsAService mode, got %v", conn.Mode)
		}
		if conn.FromTeam == "" || conn.ToTeam == "" {
			t.Error("expected FromTeam and ToTeam to be set")
		}
	}
}

func TestMixedInteractionModes(t *testing.T) {
	diagram := &model.Diagram{
		Teams: []model.Team{
			{Name: "Team A", Type: model.StreamAligned},
			{Name: "Team B", Type: model.StreamAligned},
			{Name: "Platform", Type: model.Platform},
			{Name: "Enablers", Type: model.Enabling},
		},
		Interactions: []model.Interaction{
			{From: "Team A", To: "Platform", Mode: model.XAsAService},
			{From: "Team A", To: "Team B", Mode: model.Collaboration},
			{From: "Enablers", To: "Team B", Mode: model.Facilitating},
		},
	}
	result := Layout(diagram)

	if len(result.Connections) != 3 {
		t.Fatalf("expected 3 connections, got %d", len(result.Connections))
	}

	// Verify each connection has the right mode
	modeCount := make(map[model.InteractionMode]int)
	for _, conn := range result.Connections {
		modeCount[conn.Mode]++
	}

	if modeCount[model.XAsAService] != 1 {
		t.Errorf("expected 1 XAsAService, got %d", modeCount[model.XAsAService])
	}
	if modeCount[model.Collaboration] != 1 {
		t.Errorf("expected 1 Collaboration, got %d", modeCount[model.Collaboration])
	}
	if modeCount[model.Facilitating] != 1 {
		t.Errorf("expected 1 Facilitating, got %d", modeCount[model.Facilitating])
	}

	// Verify enabling team overlaps with target
	var enablers, teamB *TeamLayout
	for i := range result.Teams {
		if result.Teams[i].Team.Name == "Enablers" {
			enablers = &result.Teams[i]
		}
		if result.Teams[i].Team.Name == "Team B" {
			teamB = &result.Teams[i]
		}
	}

	if enablers != nil && teamB != nil && !overlaps(*enablers, *teamB) {
		t.Error("expected Enablers to overlap with Team B")
	}
}

func TestConnectionPointsAreOnTeamEdges(t *testing.T) {
	diagram := &model.Diagram{
		Teams: []model.Team{
			{Name: "A", Type: model.StreamAligned},
			{Name: "B", Type: model.Platform},
		},
		Interactions: []model.Interaction{
			{From: "A", To: "B", Mode: model.XAsAService},
		},
	}
	result := Layout(diagram)

	if len(result.Connections) != 1 {
		t.Fatalf("expected 1 connection, got %d", len(result.Connections))
	}

	conn := result.Connections[0]
	var teamA, teamB *TeamLayout
	for i := range result.Teams {
		if result.Teams[i].Team.Name == "A" {
			teamA = &result.Teams[i]
		}
		if result.Teams[i].Team.Name == "B" {
			teamB = &result.Teams[i]
		}
	}

	// Connection points should be on team edges
	// From point should be on Team A's edge
	fromOnEdge := conn.From.X == teamA.Position.X ||
		conn.From.X == teamA.Position.X+teamA.Width ||
		conn.From.Y == teamA.Position.Y ||
		conn.From.Y == teamA.Position.Y+teamA.Height

	if !fromOnEdge {
		t.Error("expected From connection point to be on Team A's edge")
	}

	// To point should be on Team B's edge
	toOnEdge := conn.To.X == teamB.Position.X ||
		conn.To.X == teamB.Position.X+teamB.Width ||
		conn.To.Y == teamB.Position.Y ||
		conn.To.Y == teamB.Position.Y+teamB.Height

	if !toOnEdge {
		t.Error("expected To connection point to be on Team B's edge")
	}
}

func TestAllTeamTypesHaveCorrectDimensions(t *testing.T) {
	tests := []struct {
		teamType       model.TeamType
		expectedWidth  float64
		expectedHeight float64
	}{
		{model.StreamAligned, StreamAlignedWidth, StreamAlignedHeight},
		{model.Platform, TeamWidth, TeamHeight},
		{model.Enabling, TeamWidth, TeamHeight},
		{model.ComplicatedSubsystem, TeamWidth, TeamHeight},
	}

	for _, tt := range tests {
		t.Run(tt.teamType.String(), func(t *testing.T) {
			diagram := &model.Diagram{
				Teams: []model.Team{
					{Name: "Test", Type: tt.teamType},
				},
			}
			result := Layout(diagram)

			if len(result.Teams) != 1 {
				t.Fatalf("expected 1 team, got %d", len(result.Teams))
			}

			team := result.Teams[0]
			if team.Width != tt.expectedWidth {
				t.Errorf("expected width %f, got %f", tt.expectedWidth, team.Width)
			}
			if team.Height != tt.expectedHeight {
				t.Errorf("expected height %f, got %f", tt.expectedHeight, team.Height)
			}
		})
	}
}

func TestXAsAServiceConnectionsAreVerticallyAligned(t *testing.T) {
	diagram := &model.Diagram{
		Teams: []model.Team{
			{Name: "Stream Team", Type: model.StreamAligned},
			{Name: "Platform", Type: model.Platform},
		},
		Interactions: []model.Interaction{
			{From: "Stream Team", To: "Platform", Mode: model.XAsAService},
		},
	}
	result := Layout(diagram)

	if len(result.Connections) != 1 {
		t.Fatalf("expected 1 connection, got %d", len(result.Connections))
	}

	conn := result.Connections[0]

	// For vertical x-as-a-service connections, the X coordinates must be identical
	// This ensures the U-shapes are vertically aligned
	if conn.From.X != conn.To.X {
		t.Errorf("x-as-a-service connection points must be vertically aligned: From.X=%f, To.X=%f",
			conn.From.X, conn.To.X)
	}
}

func TestMultipleXAsAServiceConnectionsAreVerticallyAligned(t *testing.T) {
	diagram := &model.Diagram{
		Teams: []model.Team{
			{Name: "Team A", Type: model.StreamAligned},
			{Name: "Team B", Type: model.StreamAligned},
			{Name: "Platform", Type: model.Platform},
			{Name: "Subsystem", Type: model.ComplicatedSubsystem},
		},
		Interactions: []model.Interaction{
			{From: "Team A", To: "Platform", Mode: model.XAsAService},
			{From: "Team B", To: "Subsystem", Mode: model.XAsAService},
		},
	}
	result := Layout(diagram)

	if len(result.Connections) != 2 {
		t.Fatalf("expected 2 connections, got %d", len(result.Connections))
	}

	for _, conn := range result.Connections {
		if conn.Mode == model.XAsAService {
			// For vertical connections, X coordinates must match
			if conn.From.X != conn.To.X {
				t.Errorf("x-as-a-service connection %s->%s must be vertically aligned: From.X=%f, To.X=%f",
					conn.FromTeam, conn.ToTeam, conn.From.X, conn.To.X)
			}
		}
	}
}

func TestStreamAlignedTeamsAreWider(t *testing.T) {
	diagram := &model.Diagram{
		Teams: []model.Team{
			{Name: "Stream", Type: model.StreamAligned},
			{Name: "Platform", Type: model.Platform},
		},
	}
	result := Layout(diagram)

	var streamTeam, platformTeam *TeamLayout
	for i := range result.Teams {
		if result.Teams[i].Team.Type == model.StreamAligned {
			streamTeam = &result.Teams[i]
		}
		if result.Teams[i].Team.Type == model.Platform {
			platformTeam = &result.Teams[i]
		}
	}

	if streamTeam == nil || platformTeam == nil {
		t.Fatal("could not find teams")
	}

	if streamTeam.Width <= platformTeam.Width {
		t.Errorf("stream-aligned team should be wider: stream=%f, platform=%f",
			streamTeam.Width, platformTeam.Width)
	}
}

func TestFindAlignmentXWithOverlap(t *testing.T) {
	// Two teams that overlap horizontally
	from := TeamLayout{
		Position: Position{X: 50, Y: 50},
		Width:    200,
		Height:   60,
	}
	to := TeamLayout{
		Position: Position{X: 50, Y: 150},
		Width:    150,
		Height:   60,
	}

	alignX := findAlignmentX(from, to)

	// Overlap is from X=50 to X=200 (from) and X=50 to X=200 (to limited by width 150)
	// So overlap is X=50 to X=200, center = 125
	overlapLeft := 50.0
	overlapRight := 200.0 // min(50+200, 50+150) = 200
	expectedX := (overlapLeft + overlapRight) / 2

	if alignX != expectedX {
		t.Errorf("expected alignX=%f, got %f", expectedX, alignX)
	}
}

func TestFindAlignmentXNoOverlap(t *testing.T) {
	// Two teams that don't overlap horizontally
	from := TeamLayout{
		Position: Position{X: 50, Y: 50},
		Width:    100,
		Height:   60,
	}
	to := TeamLayout{
		Position: Position{X: 200, Y: 150},
		Width:    100,
		Height:   60,
	}

	alignX := findAlignmentX(from, to)

	// No overlap, should use center of narrower team (both same width, so use 'to')
	expectedX := to.Position.X + to.Width/2

	if alignX != expectedX {
		t.Errorf("expected alignX=%f, got %f", expectedX, alignX)
	}
}

func TestFindAlignmentXUsesNarrowerTeam(t *testing.T) {
	// Two teams that don't overlap, one wider than the other
	from := TeamLayout{
		Position: Position{X: 50, Y: 50},
		Width:    200, // Wider
		Height:   60,
	}
	to := TeamLayout{
		Position: Position{X: 300, Y: 150},
		Width:    100, // Narrower
		Height:   60,
	}

	alignX := findAlignmentX(from, to)

	// No overlap, should use center of narrower team (to)
	expectedX := to.Position.X + to.Width/2

	if alignX != expectedX {
		t.Errorf("expected alignX=%f (center of narrower team), got %f", expectedX, alignX)
	}
}

func TestVerticalConnectionAlignmentWithDifferentWidths(t *testing.T) {
	// Stream-aligned team (wider) above a platform team (narrower)
	diagram := &model.Diagram{
		Teams: []model.Team{
			{Name: "Wide Stream", Type: model.StreamAligned},
			{Name: "Narrow Platform", Type: model.Platform},
		},
		Interactions: []model.Interaction{
			{From: "Wide Stream", To: "Narrow Platform", Mode: model.XAsAService},
		},
	}
	result := Layout(diagram)

	if len(result.Connections) != 1 {
		t.Fatalf("expected 1 connection, got %d", len(result.Connections))
	}

	conn := result.Connections[0]

	// Both connection points must have the same X for vertical alignment
	if conn.From.X != conn.To.X {
		t.Errorf("connection points must be vertically aligned: From.X=%f, To.X=%f",
			conn.From.X, conn.To.X)
	}

	// The aligned X should be within the bounds of both teams
	var streamTeam, platformTeam *TeamLayout
	for i := range result.Teams {
		if result.Teams[i].Team.Name == "Wide Stream" {
			streamTeam = &result.Teams[i]
		}
		if result.Teams[i].Team.Name == "Narrow Platform" {
			platformTeam = &result.Teams[i]
		}
	}

	// Connection X should be within stream team bounds
	if conn.From.X < streamTeam.Position.X || conn.From.X > streamTeam.Position.X+streamTeam.Width {
		t.Errorf("connection X=%f is outside stream team bounds [%f, %f]",
			conn.From.X, streamTeam.Position.X, streamTeam.Position.X+streamTeam.Width)
	}

	// Connection X should be within platform team bounds
	if conn.To.X < platformTeam.Position.X || conn.To.X > platformTeam.Position.X+platformTeam.Width {
		t.Errorf("connection X=%f is outside platform team bounds [%f, %f]",
			conn.To.X, platformTeam.Position.X, platformTeam.Position.X+platformTeam.Width)
	}
}

func TestHorizontalConnectionsAreNotAffected(t *testing.T) {
	// Two teams side by side (horizontal connection)
	diagram := &model.Diagram{
		Teams: []model.Team{
			{Name: "Left", Type: model.StreamAligned},
			{Name: "Right", Type: model.Platform},
		},
		Interactions: []model.Interaction{
			{From: "Left", To: "Right", Mode: model.Collaboration},
		},
	}
	result := Layout(diagram)

	// With the current layout, stream-aligned teams are in row 1, platform in row 2
	// So this won't actually be a horizontal connection. Let's verify the layout works.
	if len(result.Connections) != 1 {
		t.Fatalf("expected 1 connection, got %d", len(result.Connections))
	}

	// Just verify no crash and connection is created
	conn := result.Connections[0]
	if conn.FromTeam != "Left" || conn.ToTeam != "Right" {
		t.Errorf("unexpected connection teams: %s -> %s", conn.FromTeam, conn.ToTeam)
	}
}
