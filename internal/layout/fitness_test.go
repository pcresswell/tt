package layout

import (
	"testing"

	"topo/internal/model"
)

func TestDistance(t *testing.T) {
	// Horizontal distance
	d := distance(0, 0, 3, 0)
	if d != 3.0 {
		t.Errorf("expected distance 3.0, got %f", d)
	}

	// Vertical distance
	d = distance(0, 0, 0, 4)
	if d != 4.0 {
		t.Errorf("expected distance 4.0, got %f", d)
	}

	// Diagonal distance (3-4-5 triangle)
	d = distance(0, 0, 3, 4)
	if d != 5.0 {
		t.Errorf("expected distance 5.0, got %f", d)
	}

	// Same point
	d = distance(5, 5, 5, 5)
	if d != 0.0 {
		t.Errorf("expected distance 0.0, got %f", d)
	}
}

func TestEvaluateTeamOverlap_NoOverlap(t *testing.T) {
	layout := &DiagramLayout{
		Teams: []TeamLayout{
			{
				Team:     model.Team{Name: "A", Type: model.StreamAligned},
				Position: Position{X: 0, Y: 0},
				Width:    100,
				Height:   50,
			},
			{
				Team:     model.Team{Name: "B", Type: model.Platform},
				Position: Position{X: 200, Y: 0},
				Width:    100,
				Height:   50,
			},
		},
	}
	diagram := &model.Diagram{}

	score := evaluateTeamOverlap(layout, diagram)

	if score != 1.0 {
		t.Errorf("expected score 1.0 for no overlap, got %f", score)
	}
}

func TestEvaluateTeamOverlap_WithUnintendedOverlap(t *testing.T) {
	layout := &DiagramLayout{
		Teams: []TeamLayout{
			{
				Team:     model.Team{Name: "A", Type: model.StreamAligned},
				Position: Position{X: 0, Y: 0},
				Width:    100,
				Height:   50,
			},
			{
				Team:     model.Team{Name: "B", Type: model.Platform},
				Position: Position{X: 50, Y: 0}, // Overlaps with A
				Width:    100,
				Height:   50,
			},
		},
	}
	diagram := &model.Diagram{}

	score := evaluateTeamOverlap(layout, diagram)

	if score >= 1.0 {
		t.Errorf("expected score < 1.0 for overlap, got %f", score)
	}
}

func TestEvaluateTeamOverlap_IntendedOverlapNotPenalized(t *testing.T) {
	layout := &DiagramLayout{
		Teams: []TeamLayout{
			{
				Team:     model.Team{Name: "Stream", Type: model.StreamAligned},
				Position: Position{X: 0, Y: 0},
				Width:    100,
				Height:   50,
			},
			{
				Team:     model.Team{Name: "Enablers", Type: model.Enabling},
				Position: Position{X: 50, Y: 0}, // Intentionally overlaps
				Width:    100,
				Height:   50,
			},
		},
	}
	diagram := &model.Diagram{
		Interactions: []model.Interaction{
			{From: "Enablers", To: "Stream", Mode: model.Facilitating},
		},
	}

	score := evaluateTeamOverlap(layout, diagram)

	if score != 1.0 {
		t.Errorf("expected score 1.0 for intended overlap, got %f", score)
	}
}

func TestEvaluateConnectorTeamOverlap_NoOverlap(t *testing.T) {
	layout := &DiagramLayout{
		Teams: []TeamLayout{
			{
				Team:     model.Team{Name: "A", Type: model.StreamAligned},
				Position: Position{X: 0, Y: 0},
				Width:    100,
				Height:   50,
			},
			{
				Team:     model.Team{Name: "B", Type: model.Platform},
				Position: Position{X: 0, Y: 150},
				Width:    100,
				Height:   50,
			},
		},
		Connections: []ConnectionLayout{
			{
				From:     Position{X: 50, Y: 50},
				To:       Position{X: 50, Y: 150},
				FromTeam: "A",
				ToTeam:   "B",
				Mode:     model.XAsAService,
			},
		},
	}

	score := evaluateConnectorTeamOverlap(layout)

	if score != 1.0 {
		t.Errorf("expected score 1.0 for no connector-team overlap, got %f", score)
	}
}

func TestEvaluateConnectorTeamOverlap_WithOverlap(t *testing.T) {
	layout := &DiagramLayout{
		Teams: []TeamLayout{
			{
				Team:     model.Team{Name: "A", Type: model.StreamAligned},
				Position: Position{X: 0, Y: 0},
				Width:    100,
				Height:   50,
			},
			{
				Team:     model.Team{Name: "B", Type: model.Platform},
				Position: Position{X: 0, Y: 200},
				Width:    100,
				Height:   50,
			},
			{
				Team:     model.Team{Name: "C", Type: model.ComplicatedSubsystem},
				Position: Position{X: 25, Y: 100}, // In the path of A->B connector
				Width:    50,
				Height:   50,
			},
		},
		Connections: []ConnectionLayout{
			{
				From:     Position{X: 50, Y: 50},
				To:       Position{X: 50, Y: 200},
				FromTeam: "A",
				ToTeam:   "B",
				Mode:     model.XAsAService,
			},
		},
	}

	score := evaluateConnectorTeamOverlap(layout)

	if score >= 1.0 {
		t.Errorf("expected score < 1.0 for connector-team overlap, got %f", score)
	}
}

func TestEvaluateConnectorTeamOverlap_FacilitatingSkipped(t *testing.T) {
	// Facilitating connections should be skipped (they may intentionally overlap)
	layout := &DiagramLayout{
		Teams: []TeamLayout{
			{
				Team:     model.Team{Name: "A", Type: model.StreamAligned},
				Position: Position{X: 0, Y: 0},
				Width:    100,
				Height:   50,
			},
			{
				Team:     model.Team{Name: "B", Type: model.Platform},
				Position: Position{X: 0, Y: 200},
				Width:    100,
				Height:   50,
			},
			{
				Team:     model.Team{Name: "C", Type: model.ComplicatedSubsystem},
				Position: Position{X: 25, Y: 100}, // Would be in the path
				Width:    50,
				Height:   50,
			},
		},
		Connections: []ConnectionLayout{
			{
				From:     Position{X: 50, Y: 50},
				To:       Position{X: 50, Y: 200},
				FromTeam: "A",
				ToTeam:   "B",
				Mode:     model.Facilitating, // Facilitating is skipped
			},
		},
	}

	score := evaluateConnectorTeamOverlap(layout)

	if score != 1.0 {
		t.Errorf("expected score 1.0 for facilitating connection (should be skipped), got %f", score)
	}
}

func TestEvaluateConnectorTeamOverlap_CollaborationSkipped(t *testing.T) {
	// Collaboration connections should be skipped (they may intentionally overlap)
	layout := &DiagramLayout{
		Teams: []TeamLayout{
			{
				Team:     model.Team{Name: "A", Type: model.StreamAligned},
				Position: Position{X: 0, Y: 0},
				Width:    100,
				Height:   50,
			},
			{
				Team:     model.Team{Name: "B", Type: model.Platform},
				Position: Position{X: 0, Y: 200},
				Width:    100,
				Height:   50,
			},
			{
				Team:     model.Team{Name: "C", Type: model.ComplicatedSubsystem},
				Position: Position{X: 25, Y: 100}, // Would be in the path
				Width:    50,
				Height:   50,
			},
		},
		Connections: []ConnectionLayout{
			{
				From:     Position{X: 50, Y: 50},
				To:       Position{X: 50, Y: 200},
				FromTeam: "A",
				ToTeam:   "B",
				Mode:     model.Collaboration, // Collaboration is skipped
			},
		},
	}

	score := evaluateConnectorTeamOverlap(layout)

	if score != 1.0 {
		t.Errorf("expected score 1.0 for collaboration connection (should be skipped), got %f", score)
	}
}

func TestEvaluateXaasConnectorLength_NoConnections(t *testing.T) {
	layout := &DiagramLayout{
		Connections: []ConnectionLayout{},
	}

	score := evaluateXaasConnectorLength(layout)

	if score != 1.0 {
		t.Errorf("expected score 1.0 for no connections, got %f", score)
	}
}

func TestEvaluateXaasConnectorLength_NoXaasConnections(t *testing.T) {
	layout := &DiagramLayout{
		Connections: []ConnectionLayout{
			{
				From: Position{X: 0, Y: 0},
				To:   Position{X: 100, Y: 100},
				Mode: model.Facilitating,
			},
		},
	}

	score := evaluateXaasConnectorLength(layout)

	if score != 1.0 {
		t.Errorf("expected score 1.0 when no x-as-a-service connections, got %f", score)
	}
}

func TestEvaluateXaasConnectorLength_ShortConnector(t *testing.T) {
	layout := &DiagramLayout{
		Connections: []ConnectionLayout{
			{
				From: Position{X: 0, Y: 0},
				To:   Position{X: 0, Y: 50},
				Mode: model.XAsAService,
			},
		},
	}

	score := evaluateXaasConnectorLength(layout)

	// Length is 50, score = 100/(100+50) = 0.667
	if score < 0.6 || score > 0.7 {
		t.Errorf("expected score ~0.67 for short connector, got %f", score)
	}
}

func TestEvaluateXaasConnectorLength_LongConnector(t *testing.T) {
	layout := &DiagramLayout{
		Connections: []ConnectionLayout{
			{
				From: Position{X: 0, Y: 0},
				To:   Position{X: 0, Y: 500},
				Mode: model.XAsAService,
			},
		},
	}

	score := evaluateXaasConnectorLength(layout)

	// Length is 500, score = 100/(100+500) = 0.167
	if score < 0.15 || score > 0.2 {
		t.Errorf("expected score ~0.17 for long connector, got %f", score)
	}
}

func TestEvaluateXaasConnectorLength_MultipleConnectors(t *testing.T) {
	layout := &DiagramLayout{
		Connections: []ConnectionLayout{
			{
				From: Position{X: 0, Y: 0},
				To:   Position{X: 0, Y: 100},
				Mode: model.XAsAService,
			},
			{
				From: Position{X: 100, Y: 0},
				To:   Position{X: 100, Y: 100},
				Mode: model.XAsAService,
			},
		},
	}

	score := evaluateXaasConnectorLength(layout)

	// Average length is 100, score = 100/(100+100) = 0.5
	if score < 0.45 || score > 0.55 {
		t.Errorf("expected score ~0.5 for average length 100, got %f", score)
	}
}

func TestEvaluateXaasConnectorLength_ShorterIsBetter(t *testing.T) {
	shortLayout := &DiagramLayout{
		Connections: []ConnectionLayout{
			{
				From: Position{X: 0, Y: 0},
				To:   Position{X: 0, Y: 50},
				Mode: model.XAsAService,
			},
		},
	}

	longLayout := &DiagramLayout{
		Connections: []ConnectionLayout{
			{
				From: Position{X: 0, Y: 0},
				To:   Position{X: 0, Y: 500},
				Mode: model.XAsAService,
			},
		},
	}

	shortScore := evaluateXaasConnectorLength(shortLayout)
	longScore := evaluateXaasConnectorLength(longLayout)

	if shortScore <= longScore {
		t.Errorf("shorter connector should have higher score: short=%f, long=%f", shortScore, longScore)
	}
}

func TestEvaluateConnectorVerticality_NoConnections(t *testing.T) {
	layout := &DiagramLayout{
		Connections: []ConnectionLayout{},
	}

	score := evaluateConnectorVerticality(layout)

	if score != 1.0 {
		t.Errorf("expected score 1.0 for no connections, got %f", score)
	}
}

func TestEvaluateConnectorVerticality_NoXaasConnections(t *testing.T) {
	layout := &DiagramLayout{
		Connections: []ConnectionLayout{
			{
				From: Position{X: 0, Y: 0},
				To:   Position{X: 100, Y: 0}, // Horizontal, but not x-as-a-service
				Mode: model.Facilitating,
			},
		},
	}

	score := evaluateConnectorVerticality(layout)

	if score != 1.0 {
		t.Errorf("expected score 1.0 when no x-as-a-service connections, got %f", score)
	}
}

func TestEvaluateConnectorVerticality_PerfectlyVertical(t *testing.T) {
	layout := &DiagramLayout{
		Connections: []ConnectionLayout{
			{
				From: Position{X: 100, Y: 0},
				To:   Position{X: 100, Y: 100},
				Mode: model.XAsAService,
			},
		},
	}

	score := evaluateConnectorVerticality(layout)

	if score != 1.0 {
		t.Errorf("expected score 1.0 for perfectly vertical connector, got %f", score)
	}
}

func TestEvaluateConnectorVerticality_Diagonal(t *testing.T) {
	layout := &DiagramLayout{
		Connections: []ConnectionLayout{
			{
				From: Position{X: 0, Y: 0},
				To:   Position{X: 100, Y: 100}, // 45 degree angle
				Mode: model.XAsAService,
			},
		},
	}

	score := evaluateConnectorVerticality(layout)

	// At 45 degrees, dx=dy, so score should be 1/(1+1) = 0.5
	if score < 0.49 || score > 0.51 {
		t.Errorf("expected score ~0.5 for 45 degree connector, got %f", score)
	}
}

func TestEvaluateConnectorVerticality_Horizontal(t *testing.T) {
	layout := &DiagramLayout{
		Connections: []ConnectionLayout{
			{
				From: Position{X: 0, Y: 100},
				To:   Position{X: 100, Y: 100}, // Horizontal
				Mode: model.XAsAService,
			},
		},
	}

	score := evaluateConnectorVerticality(layout)

	if score != 0.0 {
		t.Errorf("expected score 0.0 for horizontal connector, got %f", score)
	}
}

func TestEvaluateConnectorLength_NoConnections(t *testing.T) {
	layout := &DiagramLayout{
		Connections: []ConnectionLayout{},
	}

	score := evaluateConnectorLength(layout)

	if score != 1.0 {
		t.Errorf("expected score 1.0 for no connections, got %f", score)
	}
}

func TestEvaluateConnectorLength_ZeroLengthConnector(t *testing.T) {
	layout := &DiagramLayout{
		Connections: []ConnectionLayout{
			{
				From: Position{X: 50, Y: 50},
				To:   Position{X: 50, Y: 50}, // Same point
			},
		},
	}

	score := evaluateConnectorLength(layout)

	if score != 1.0 {
		t.Errorf("expected score 1.0 for zero length connector, got %f", score)
	}
}

func TestEvaluateConnectorLength_ShorterIsBetter(t *testing.T) {
	shortLayout := &DiagramLayout{
		Connections: []ConnectionLayout{
			{
				From: Position{X: 0, Y: 0},
				To:   Position{X: 0, Y: 50},
			},
		},
	}

	longLayout := &DiagramLayout{
		Connections: []ConnectionLayout{
			{
				From: Position{X: 0, Y: 0},
				To:   Position{X: 0, Y: 500},
			},
		},
	}

	shortScore := evaluateConnectorLength(shortLayout)
	longScore := evaluateConnectorLength(longLayout)

	if shortScore <= longScore {
		t.Errorf("shorter connector should have higher score: short=%f, long=%f", shortScore, longScore)
	}
}

func TestEvaluateCompactness_EmptyLayout(t *testing.T) {
	layout := &DiagramLayout{
		Width:  0,
		Height: 0,
	}

	score := evaluateCompactness(layout)

	if score != 1.0 {
		t.Errorf("expected score 1.0 for empty layout, got %f", score)
	}
}

func TestEvaluateCompactness_SmallerIsBetter(t *testing.T) {
	smallLayout := &DiagramLayout{
		Width:  200,
		Height: 200,
	}

	largeLayout := &DiagramLayout{
		Width:  1000,
		Height: 1000,
	}

	smallScore := evaluateCompactness(smallLayout)
	largeScore := evaluateCompactness(largeLayout)

	if smallScore <= largeScore {
		t.Errorf("smaller layout should have higher score: small=%f, large=%f", smallScore, largeScore)
	}
}

func TestEvaluateRelatedTeamProximity_CloserIsBetter(t *testing.T) {
	closeLayout := &DiagramLayout{
		Teams: []TeamLayout{
			{
				Team:     model.Team{Name: "A"},
				Position: Position{X: 0, Y: 0},
				Width:    100,
				Height:   50,
			},
			{
				Team:     model.Team{Name: "B"},
				Position: Position{X: 110, Y: 0}, // Close to A
				Width:    100,
				Height:   50,
			},
		},
	}

	farLayout := &DiagramLayout{
		Teams: []TeamLayout{
			{
				Team:     model.Team{Name: "A"},
				Position: Position{X: 0, Y: 0},
				Width:    100,
				Height:   50,
			},
			{
				Team:     model.Team{Name: "B"},
				Position: Position{X: 500, Y: 0}, // Far from A
				Width:    100,
				Height:   50,
			},
		},
	}

	diagram := &model.Diagram{
		Interactions: []model.Interaction{
			{From: "A", To: "B", Mode: model.XAsAService},
		},
	}

	closeScore := evaluateRelatedTeamProximity(closeLayout, diagram)
	farScore := evaluateRelatedTeamProximity(farLayout, diagram)

	if closeScore <= farScore {
		t.Errorf("closer teams should have higher score: close=%f, far=%f", closeScore, farScore)
	}
}

func TestCalculateOverlapArea_NoOverlap(t *testing.T) {
	a := &TeamLayout{Position: Position{X: 0, Y: 0}, Width: 100, Height: 50}
	b := &TeamLayout{Position: Position{X: 200, Y: 0}, Width: 100, Height: 50}

	area := calculateOverlapArea(a, b)

	if area != 0 {
		t.Errorf("expected 0 overlap area, got %f", area)
	}
}

func TestCalculateOverlapArea_PartialOverlap(t *testing.T) {
	a := &TeamLayout{Position: Position{X: 0, Y: 0}, Width: 100, Height: 50}
	b := &TeamLayout{Position: Position{X: 50, Y: 25}, Width: 100, Height: 50}

	area := calculateOverlapArea(a, b)

	// Overlap: X from 50 to 100 (50 units), Y from 25 to 50 (25 units)
	expectedArea := 50.0 * 25.0
	if area != expectedArea {
		t.Errorf("expected overlap area %f, got %f", expectedArea, area)
	}
}

func TestCalculateOverlapArea_FullyContained(t *testing.T) {
	a := &TeamLayout{Position: Position{X: 0, Y: 0}, Width: 200, Height: 200}
	b := &TeamLayout{Position: Position{X: 50, Y: 50}, Width: 50, Height: 50}

	area := calculateOverlapArea(a, b)

	// B is fully contained in A
	expectedArea := 50.0 * 50.0
	if area != expectedArea {
		t.Errorf("expected overlap area %f, got %f", expectedArea, area)
	}
}

func TestEvaluateFitness_WeightedTotal(t *testing.T) {
	layout := &DiagramLayout{
		Teams: []TeamLayout{
			{
				Team:     model.Team{Name: "A", Type: model.StreamAligned},
				Position: Position{X: 0, Y: 0},
				Width:    100,
				Height:   50,
			},
			{
				Team:     model.Team{Name: "B", Type: model.Platform},
				Position: Position{X: 0, Y: 150},
				Width:    100,
				Height:   50,
			},
		},
		Connections: []ConnectionLayout{
			{
				From:     Position{X: 50, Y: 50},
				To:       Position{X: 50, Y: 150},
				FromTeam: "A",
				ToTeam:   "B",
				Mode:     model.XAsAService,
			},
		},
		Width:  200,
		Height: 250,
	}

	diagram := &model.Diagram{
		Teams: []model.Team{
			{Name: "A", Type: model.StreamAligned},
			{Name: "B", Type: model.Platform},
		},
		Interactions: []model.Interaction{
			{From: "A", To: "B", Mode: model.XAsAService},
		},
	}

	weights := DefaultWeights()
	score := EvaluateFitness(layout, diagram, weights)

	// The layout is good (no overlaps, vertical connector), so total should be positive
	if score.Total <= 0 {
		t.Errorf("expected positive total score, got %f", score.Total)
	}

	// Individual scores should be in valid ranges
	if score.NoTeamOverlap < 0 || score.NoTeamOverlap > 1 {
		t.Errorf("NoTeamOverlap score out of range: %f", score.NoTeamOverlap)
	}
	if score.CompactSquareShape < 0 || score.CompactSquareShape > 1 {
		t.Errorf("CompactSquareShape score out of range: %f", score.CompactSquareShape)
	}
}

func TestConnectorIntersectsTeam_VerticalLinePassesThrough(t *testing.T) {
	conn := ConnectionLayout{
		From: Position{X: 75, Y: 0},
		To:   Position{X: 75, Y: 200},
	}
	team := TeamLayout{
		Position: Position{X: 50, Y: 75},
		Width:    50,
		Height:   50,
	}

	intersects := connectorIntersectsTeam(conn, team)

	if !intersects {
		t.Error("expected vertical line to intersect team")
	}
}

func TestConnectorIntersectsTeam_LineMissesTeam(t *testing.T) {
	conn := ConnectionLayout{
		From: Position{X: 0, Y: 0},
		To:   Position{X: 0, Y: 200},
	}
	team := TeamLayout{
		Position: Position{X: 50, Y: 75},
		Width:    50,
		Height:   50,
	}

	intersects := connectorIntersectsTeam(conn, team)

	if intersects {
		t.Error("expected line to miss team")
	}
}

func TestConnectorIntersectsTeam_LineMissesTeamHorizontally(t *testing.T) {
	// Line is completely to the left of the team (maxX < team.Position.X)
	conn := ConnectionLayout{
		From: Position{X: 0, Y: 100},
		To:   Position{X: 20, Y: 100},
	}
	team := TeamLayout{
		Position: Position{X: 50, Y: 75},
		Width:    50,
		Height:   50,
	}

	intersects := connectorIntersectsTeam(conn, team)

	if intersects {
		t.Error("expected line to miss team (to the left)")
	}
}

func TestConnectorIntersectsTeam_LineMissesTeamVertically(t *testing.T) {
	// Line is completely above the team (maxY < team.Position.Y)
	conn := ConnectionLayout{
		From: Position{X: 75, Y: 0},
		To:   Position{X: 75, Y: 50},
	}
	team := TeamLayout{
		Position: Position{X: 50, Y: 100},
		Width:    50,
		Height:   50,
	}

	intersects := connectorIntersectsTeam(conn, team)

	if intersects {
		t.Error("expected line to miss team (above)")
	}
}

func TestConnectorIntersectsTeam_HorizontalLinePassesThrough(t *testing.T) {
	conn := ConnectionLayout{
		From: Position{X: 0, Y: 100},
		To:   Position{X: 200, Y: 100},
	}
	team := TeamLayout{
		Position: Position{X: 50, Y: 75},
		Width:    50,
		Height:   50,
	}

	intersects := connectorIntersectsTeam(conn, team)

	if !intersects {
		t.Error("expected horizontal line to intersect team")
	}
}

func TestLineIntersectsRect_DiagonalLineThrough(t *testing.T) {
	// Line from (0,0) to (100,100) should intersect rect at (25,25) to (75,75)
	intersects := lineIntersectsRect(0, 0, 100, 100, 25, 25, 75, 75)

	if !intersects {
		t.Error("expected diagonal line to intersect rectangle")
	}
}

func TestLineIntersectsRect_LineMissesRect(t *testing.T) {
	// Vertical line at x=0 should not intersect rect at (50,50) to (100,100)
	intersects := lineIntersectsRect(0, 0, 0, 200, 50, 50, 100, 100)

	if intersects {
		t.Error("expected line to miss rectangle")
	}
}

func TestLineIntersectsRect_EndpointInsideRect(t *testing.T) {
	// Line from outside to inside rectangle
	intersects := lineIntersectsRect(0, 0, 75, 75, 50, 50, 100, 100)

	if !intersects {
		t.Error("expected line with endpoint inside rectangle to intersect")
	}
}

func TestLineIntersectsRect_HorizontalLineCrossing(t *testing.T) {
	// Horizontal line crossing through rectangle
	intersects := lineIntersectsRect(0, 75, 200, 75, 50, 50, 100, 100)

	if !intersects {
		t.Error("expected horizontal line to intersect rectangle")
	}
}

func TestLineIntersectsRect_VerticalLineCrossing(t *testing.T) {
	// Vertical line crossing through rectangle
	intersects := lineIntersectsRect(75, 0, 75, 200, 50, 50, 100, 100)

	if !intersects {
		t.Error("expected vertical line to intersect rectangle")
	}
}

func TestLineIntersectsRect_LineCrossesTopEdge(t *testing.T) {
	// Line crossing only top edge
	intersects := lineIntersectsRect(75, 0, 75, 60, 50, 50, 100, 100)

	if !intersects {
		t.Error("expected line crossing top edge to intersect")
	}
}

func TestLineIntersectsRect_LineCrossesBottomEdge(t *testing.T) {
	// Line crossing only bottom edge
	intersects := lineIntersectsRect(75, 90, 75, 200, 50, 50, 100, 100)

	if !intersects {
		t.Error("expected line crossing bottom edge to intersect")
	}
}

func TestLineIntersectsRect_LineCrossesLeftEdge(t *testing.T) {
	// Line crossing only left edge
	intersects := lineIntersectsRect(0, 75, 60, 75, 50, 50, 100, 100)

	if !intersects {
		t.Error("expected line crossing left edge to intersect")
	}
}

func TestLineIntersectsRect_LineCrossesRightEdge(t *testing.T) {
	// Line crossing only right edge
	intersects := lineIntersectsRect(90, 75, 200, 75, 50, 50, 100, 100)

	if !intersects {
		t.Error("expected line crossing right edge to intersect")
	}
}

func TestLineIntersectsRect_BothEndpointsInside(t *testing.T) {
	// Line with both endpoints inside rectangle
	intersects := lineIntersectsRect(60, 60, 90, 90, 50, 50, 100, 100)

	if !intersects {
		t.Error("expected line with both endpoints inside to intersect")
	}
}

func TestLineIntersectsRect_DiagonalMissesCorner(t *testing.T) {
	// Diagonal line that passes near but doesn't intersect rectangle
	// Line from (0, 0) to (40, 40) should miss rect at (50, 50) to (100, 100)
	intersects := lineIntersectsRect(0, 0, 40, 40, 50, 50, 100, 100)

	if intersects {
		t.Error("expected diagonal line to miss rectangle")
	}
}

func TestLineIntersectsRect_SecondEndpointInside(t *testing.T) {
	// Line where second endpoint is inside rectangle
	intersects := lineIntersectsRect(0, 0, 75, 75, 50, 50, 100, 100)

	if !intersects {
		t.Error("expected line with second endpoint inside to intersect")
	}
}

func TestLineIntersectsLine_CrossingLines(t *testing.T) {
	// Two lines that cross in the middle
	intersects := lineIntersectsLine(0, 0, 100, 100, 0, 100, 100, 0)

	if !intersects {
		t.Error("expected crossing lines to intersect")
	}
}

func TestLineIntersectsLine_ParallelLines(t *testing.T) {
	// Two parallel horizontal lines
	intersects := lineIntersectsLine(0, 0, 100, 0, 0, 50, 100, 50)

	if intersects {
		t.Error("expected parallel lines not to intersect")
	}
}

func TestLineIntersectsLine_NonIntersecting(t *testing.T) {
	// Two lines that don't intersect (L shape but not touching)
	intersects := lineIntersectsLine(0, 0, 50, 0, 100, 0, 100, 50)

	if intersects {
		t.Error("expected non-intersecting lines not to intersect")
	}
}

func TestLineIntersectsLine_CollinearOverlapping(t *testing.T) {
	// Two collinear lines that overlap
	intersects := lineIntersectsLine(0, 0, 100, 0, 50, 0, 150, 0)

	if !intersects {
		t.Error("expected collinear overlapping lines to intersect")
	}
}

func TestLineIntersectsLine_CollinearNonOverlapping(t *testing.T) {
	// Two collinear lines that don't overlap
	intersects := lineIntersectsLine(0, 0, 50, 0, 100, 0, 150, 0)

	if intersects {
		t.Error("expected collinear non-overlapping lines not to intersect")
	}
}

func TestLineIntersectsLine_EndpointOnLine(t *testing.T) {
	// Line endpoint exactly on the other line
	intersects := lineIntersectsLine(0, 0, 100, 0, 50, 0, 50, 50)

	if !intersects {
		t.Error("expected line with endpoint on other line to intersect")
	}
}

func TestLineIntersectsLine_TShape(t *testing.T) {
	// T-shape intersection
	intersects := lineIntersectsLine(0, 50, 100, 50, 50, 0, 50, 100)

	if !intersects {
		t.Error("expected T-shape lines to intersect")
	}
}

func TestLineIntersectsLine_SecondEndpointCollinear(t *testing.T) {
	// Second endpoint of first line is on the second line (d2 == 0 case)
	// Line 1: (0, 0) to (50, 0), Line 2: (50, 0) to (50, 50)
	// Point (50, 0) is on line 2
	intersects := lineIntersectsLine(0, 0, 50, 0, 50, 0, 50, 50)

	if !intersects {
		t.Error("expected lines to intersect at shared endpoint")
	}
}

func TestLineIntersectsLine_FourthPointCollinear(t *testing.T) {
	// Fourth point (end of second line) is on the first line (d4 == 0 case)
	// Line 1: (0, 0) to (100, 0), Line 2: (50, 50) to (50, 0)
	// Point (50, 0) is on line 1
	intersects := lineIntersectsLine(0, 0, 100, 0, 50, 50, 50, 0)

	if !intersects {
		t.Error("expected lines to intersect at fourth point")
	}
}

func TestPointInRect(t *testing.T) {
	// Point inside rectangle
	if !pointInRect(75, 75, 50, 50, 100, 100) {
		t.Error("expected point inside rectangle to return true")
	}

	// Point outside rectangle
	if pointInRect(0, 0, 50, 50, 100, 100) {
		t.Error("expected point outside rectangle to return false")
	}

	// Point on edge
	if !pointInRect(50, 75, 50, 50, 100, 100) {
		t.Error("expected point on edge to return true")
	}

	// Point on corner
	if !pointInRect(50, 50, 50, 50, 100, 100) {
		t.Error("expected point on corner to return true")
	}
}

func TestDirection(t *testing.T) {
	// Test point below line (positive in screen coordinates where Y increases downward)
	d := direction(0, 0, 10, 0, 5, -5)
	if d <= 0 {
		t.Errorf("expected positive direction for point below line, got %f", d)
	}

	// Test point above line (negative in screen coordinates)
	d = direction(0, 0, 10, 0, 5, 5)
	if d >= 0 {
		t.Errorf("expected negative direction for point above line, got %f", d)
	}

	// Test collinear (zero)
	d = direction(0, 0, 10, 0, 5, 0)
	if d != 0 {
		t.Errorf("expected zero direction for collinear points, got %f", d)
	}
}

func TestOnSegment(t *testing.T) {
	// Point on segment
	if !onSegment(0, 0, 10, 0, 5, 0) {
		t.Error("expected point on segment to return true")
	}

	// Point at endpoint
	if !onSegment(0, 0, 10, 0, 0, 0) {
		t.Error("expected point at endpoint to return true")
	}

	// Point outside segment
	if onSegment(0, 0, 10, 0, 15, 0) {
		t.Error("expected point outside segment to return false")
	}

	// Point not on line
	if onSegment(0, 0, 10, 0, 5, 5) {
		t.Error("expected point not on line to return false")
	}
}

func TestDistanceBetweenTeams(t *testing.T) {
	a := &TeamLayout{
		Position: Position{X: 0, Y: 0},
		Width:    100,
		Height:   100,
	}
	b := &TeamLayout{
		Position: Position{X: 200, Y: 0},
		Width:    100,
		Height:   100,
	}

	distance := distanceBetweenTeams(a, b)

	// Center of A: (50, 50), Center of B: (250, 50)
	// Distance: 200
	if distance != 200 {
		t.Errorf("expected distance 200, got %f", distance)
	}
}

func TestFitnessComparison_GoodLayoutBetterThanBad(t *testing.T) {
	// Good layout: no overlaps, vertical connectors
	goodLayout := &DiagramLayout{
		Teams: []TeamLayout{
			{
				Team:     model.Team{Name: "A", Type: model.StreamAligned},
				Position: Position{X: 50, Y: 50},
				Width:    200,
				Height:   60,
			},
			{
				Team:     model.Team{Name: "B", Type: model.Platform},
				Position: Position{X: 75, Y: 200},
				Width:    150,
				Height:   60,
			},
		},
		Connections: []ConnectionLayout{
			{
				From:     Position{X: 150, Y: 110},
				To:       Position{X: 150, Y: 200},
				FromTeam: "A",
				ToTeam:   "B",
				Mode:     model.XAsAService,
			},
		},
		Width:  300,
		Height: 310,
	}

	// Bad layout: teams overlap, horizontal connector
	badLayout := &DiagramLayout{
		Teams: []TeamLayout{
			{
				Team:     model.Team{Name: "A", Type: model.StreamAligned},
				Position: Position{X: 50, Y: 50},
				Width:    200,
				Height:   60,
			},
			{
				Team:     model.Team{Name: "B", Type: model.Platform},
				Position: Position{X: 100, Y: 50}, // Overlaps with A
				Width:    150,
				Height:   60,
			},
		},
		Connections: []ConnectionLayout{
			{
				From:     Position{X: 150, Y: 80},
				To:       Position{X: 400, Y: 80}, // Horizontal
				FromTeam: "A",
				ToTeam:   "B",
				Mode:     model.XAsAService,
			},
		},
		Width:  500,
		Height: 200,
	}

	diagram := &model.Diagram{
		Teams: []model.Team{
			{Name: "A", Type: model.StreamAligned},
			{Name: "B", Type: model.Platform},
		},
		Interactions: []model.Interaction{
			{From: "A", To: "B", Mode: model.XAsAService},
		},
	}

	weights := DefaultWeights()
	goodScore := EvaluateFitness(goodLayout, diagram, weights)
	badScore := EvaluateFitness(badLayout, diagram, weights)

	if goodScore.Total <= badScore.Total {
		t.Errorf("good layout should have higher fitness than bad layout: good=%f, bad=%f",
			goodScore.Total, badScore.Total)
	}
}

func TestEvaluateCompactSquareShape_PerfectSquare(t *testing.T) {
	// A 200x200 canvas with a team filling 10000 area
	layout := &DiagramLayout{
		Teams: []TeamLayout{
			{
				Position: Position{X: 50, Y: 50},
				Width:    100,
				Height:   100,
			},
		},
		Width:  200,
		Height: 200,
	}

	score := evaluateCompactSquareShape(layout)

	// Perfect square aspect ratio (1.0), reasonable fill
	// Score should be good (> 0.5)
	if score < 0.5 {
		t.Errorf("expected score >= 0.5 for square layout, got %f", score)
	}
}

func TestEvaluateCompactSquareShape_VeryNarrow(t *testing.T) {
	// A very narrow layout (100 x 1000)
	layout := &DiagramLayout{
		Teams: []TeamLayout{
			{
				Position: Position{X: 10, Y: 10},
				Width:    80,
				Height:   50,
			},
		},
		Width:  100,
		Height: 1000,
	}

	score := evaluateCompactSquareShape(layout)

	// Aspect ratio of 0.1 (very bad)
	// Score should be low
	if score > 0.3 {
		t.Errorf("expected score < 0.3 for very narrow layout, got %f", score)
	}
}

func TestEvaluateCompactSquareShape_SquareBetterThanNarrow(t *testing.T) {
	// Square layout
	squareLayout := &DiagramLayout{
		Teams: []TeamLayout{
			{
				Position: Position{X: 50, Y: 50},
				Width:    100,
				Height:   100,
			},
		},
		Width:  200,
		Height: 200,
	}

	// Narrow layout with same team size
	narrowLayout := &DiagramLayout{
		Teams: []TeamLayout{
			{
				Position: Position{X: 50, Y: 50},
				Width:    100,
				Height:   100,
			},
		},
		Width:  200,
		Height: 600,
	}

	squareScore := evaluateCompactSquareShape(squareLayout)
	narrowScore := evaluateCompactSquareShape(narrowLayout)

	if squareScore <= narrowScore {
		t.Errorf("square layout should score higher than narrow: square=%f, narrow=%f",
			squareScore, narrowScore)
	}
}

func TestEvaluateCompactSquareShape_WellFilledBetterThanSparse(t *testing.T) {
	// Well-filled layout (teams take up most of the space)
	filledLayout := &DiagramLayout{
		Teams: []TeamLayout{
			{
				Position: Position{X: 10, Y: 10},
				Width:    80,
				Height:   80,
			},
		},
		Width:  100,
		Height: 100,
	}

	// Sparse layout (teams take up small portion of space)
	sparseLayout := &DiagramLayout{
		Teams: []TeamLayout{
			{
				Position: Position{X: 10, Y: 10},
				Width:    80,
				Height:   80,
			},
		},
		Width:  500,
		Height: 500,
	}

	filledScore := evaluateCompactSquareShape(filledLayout)
	sparseScore := evaluateCompactSquareShape(sparseLayout)

	if filledScore <= sparseScore {
		t.Errorf("well-filled layout should score higher than sparse: filled=%f, sparse=%f",
			filledScore, sparseScore)
	}
}

func TestEvaluateCompactSquareShape_EmptyLayout(t *testing.T) {
	layout := &DiagramLayout{
		Teams:  []TeamLayout{},
		Width:  0,
		Height: 0,
	}

	score := evaluateCompactSquareShape(layout)

	if score != 1.0 {
		t.Errorf("expected score 1.0 for empty layout, got %f", score)
	}
}

func TestEvaluateCompactSquareShape_MultipleTeams(t *testing.T) {
	// Layout with multiple teams filling space well
	layout := &DiagramLayout{
		Teams: []TeamLayout{
			{
				Position: Position{X: 50, Y: 50},
				Width:    100,
				Height:   50,
			},
			{
				Position: Position{X: 50, Y: 120},
				Width:    100,
				Height:   50,
			},
			{
				Position: Position{X: 50, Y: 190},
				Width:    100,
				Height:   50,
			},
		},
		Width:  200,
		Height: 290,
	}

	score := evaluateCompactSquareShape(layout)

	// Should be a reasonable score
	if score < 0.3 || score > 1.0 {
		t.Errorf("expected reasonable score for multi-team layout, got %f", score)
	}
}

func TestEvaluateCompactSquareShape_OverlappingTeams(t *testing.T) {
	// Layout where team areas exceed canvas area (overlapping teams)
	// This tests the fillRatio > 1 branch
	layout := &DiagramLayout{
		Teams: []TeamLayout{
			{
				Position: Position{X: 0, Y: 0},
				Width:    100,
				Height:   100,
			},
			{
				Position: Position{X: 50, Y: 50}, // Overlaps with first team
				Width:    100,
				Height:   100,
			},
		},
		Width:  100, // Small canvas
		Height: 100,
	}

	score := evaluateCompactSquareShape(layout)

	// Fill ratio would be 20000/10000 = 2, capped at 1
	// Should still produce a valid score
	if score < 0.3 || score > 1.0 {
		t.Errorf("expected reasonable score for overlapping teams, got %f", score)
	}
}

func TestEvaluateSmallImageSize_SmallerIsBetter(t *testing.T) {
	smallLayout := &DiagramLayout{
		Width:  300,
		Height: 200,
	}

	largeLayout := &DiagramLayout{
		Width:  1000,
		Height: 800,
	}

	smallScore := evaluateSmallImageSize(smallLayout)
	largeScore := evaluateSmallImageSize(largeLayout)

	if smallScore <= largeScore {
		t.Errorf("smaller image should have higher score: small=%f, large=%f", smallScore, largeScore)
	}
}

func TestEvaluateSmallImageSize_EmptyLayout(t *testing.T) {
	layout := &DiagramLayout{
		Width:  0,
		Height: 0,
	}

	score := evaluateSmallImageSize(layout)

	if score != 1.0 {
		t.Errorf("expected score 1.0 for empty layout, got %f", score)
	}
}

func TestEvaluateSmallImageSize_VerySmall(t *testing.T) {
	layout := &DiagramLayout{
		Width:  100,
		Height: 100,
	}

	score := evaluateSmallImageSize(layout)

	// Very small layout (10,000 area) should score high
	if score < 0.9 {
		t.Errorf("expected score >= 0.9 for very small layout, got %f", score)
	}
}

func TestEvaluateSmallImageSize_VeryLarge(t *testing.T) {
	layout := &DiagramLayout{
		Width:  2000,
		Height: 2000,
	}

	score := evaluateSmallImageSize(layout)

	// Very large layout (4,000,000 area) should score low
	if score > 0.1 {
		t.Errorf("expected score < 0.1 for very large layout, got %f", score)
	}
}

func TestEvaluateXaasNoTeamOverlap_NoOverlap(t *testing.T) {
	// U-shape goes from (100, 100) to (100, 300) - vertical
	// Team C is far to the right, no overlap
	layout := &DiagramLayout{
		Teams: []TeamLayout{
			{
				Team:     model.Team{Name: "A", Type: model.StreamAligned},
				Position: Position{X: 50, Y: 50},
				Width:    100,
				Height:   50,
			},
			{
				Team:     model.Team{Name: "B", Type: model.Platform},
				Position: Position{X: 50, Y: 300},
				Width:    100,
				Height:   50,
			},
			{
				Team:     model.Team{Name: "C", Type: model.ComplicatedSubsystem},
				Position: Position{X: 300, Y: 150}, // Far from the U-shape
				Width:    100,
				Height:   50,
			},
		},
		Connections: []ConnectionLayout{
			{
				From:     Position{X: 100, Y: 100},
				To:       Position{X: 100, Y: 300},
				FromTeam: "A",
				ToTeam:   "B",
				Mode:     model.XAsAService,
			},
		},
	}

	score := evaluateXaasNoTeamOverlap(layout)

	if score != 1.0 {
		t.Errorf("expected score 1.0 for no overlap, got %f", score)
	}
}

func TestEvaluateXaasNoTeamOverlap_WithOverlap(t *testing.T) {
	// U-shape goes from (100, 100) to (100, 300) - vertical
	// Team C is in the middle, overlapping with the U-shape
	layout := &DiagramLayout{
		Teams: []TeamLayout{
			{
				Team:     model.Team{Name: "A", Type: model.StreamAligned},
				Position: Position{X: 50, Y: 50},
				Width:    100,
				Height:   50,
			},
			{
				Team:     model.Team{Name: "B", Type: model.Platform},
				Position: Position{X: 50, Y: 300},
				Width:    100,
				Height:   50,
			},
			{
				Team:     model.Team{Name: "C", Type: model.ComplicatedSubsystem},
				Position: Position{X: 80, Y: 180}, // In the path of the U-shape
				Width:    40,
				Height:   40,
			},
		},
		Connections: []ConnectionLayout{
			{
				From:     Position{X: 100, Y: 100},
				To:       Position{X: 100, Y: 300},
				FromTeam: "A",
				ToTeam:   "B",
				Mode:     model.XAsAService,
			},
		},
	}

	score := evaluateXaasNoTeamOverlap(layout)

	if score != 0.0 {
		t.Errorf("expected score 0.0 for overlap, got %f", score)
	}
}

func TestEvaluateXaasNoTeamOverlap_NoXaasConnections(t *testing.T) {
	layout := &DiagramLayout{
		Teams: []TeamLayout{
			{
				Team:     model.Team{Name: "A", Type: model.StreamAligned},
				Position: Position{X: 50, Y: 50},
				Width:    100,
				Height:   50,
			},
		},
		Connections: []ConnectionLayout{
			{
				From:     Position{X: 100, Y: 100},
				To:       Position{X: 200, Y: 100},
				FromTeam: "A",
				ToTeam:   "B",
				Mode:     model.Facilitating, // Not x-as-a-service
			},
		},
	}

	score := evaluateXaasNoTeamOverlap(layout)

	if score != 1.0 {
		t.Errorf("expected score 1.0 when no x-as-a-service connections, got %f", score)
	}
}

func TestEvaluateXaasNoTeamOverlap_SourceTargetTeamsIgnored(t *testing.T) {
	// The source and target teams should not be considered for overlap
	layout := &DiagramLayout{
		Teams: []TeamLayout{
			{
				Team:     model.Team{Name: "A", Type: model.StreamAligned},
				Position: Position{X: 50, Y: 50},
				Width:    100,
				Height:   50,
			},
			{
				Team:     model.Team{Name: "B", Type: model.Platform},
				Position: Position{X: 50, Y: 200},
				Width:    100,
				Height:   50,
			},
		},
		Connections: []ConnectionLayout{
			{
				From:     Position{X: 100, Y: 100}, // At bottom of A
				To:       Position{X: 100, Y: 200}, // At top of B
				FromTeam: "A",
				ToTeam:   "B",
				Mode:     model.XAsAService,
			},
		},
	}

	score := evaluateXaasNoTeamOverlap(layout)

	// Source (A) and target (B) teams should be ignored for overlap check
	if score != 1.0 {
		t.Errorf("expected score 1.0 when only source/target teams exist, got %f", score)
	}
}

func TestEvaluateXaasNoTeamOverlap_ZeroLengthConnector(t *testing.T) {
	// Zero-length connector should be skipped
	layout := &DiagramLayout{
		Teams: []TeamLayout{
			{
				Team:     model.Team{Name: "A", Type: model.StreamAligned},
				Position: Position{X: 50, Y: 50},
				Width:    100,
				Height:   50,
			},
		},
		Connections: []ConnectionLayout{
			{
				From:     Position{X: 100, Y: 100},
				To:       Position{X: 100, Y: 100}, // Zero length
				FromTeam: "A",
				ToTeam:   "B",
				Mode:     model.XAsAService,
			},
		},
	}

	score := evaluateXaasNoTeamOverlap(layout)

	if score != 1.0 {
		t.Errorf("expected score 1.0 for zero-length connector, got %f", score)
	}
}

func TestEvaluateXaasNoTeamOverlap_HorizontalNegativeDirection(t *testing.T) {
	// Horizontal connector going left (dx < 0)
	layout := &DiagramLayout{
		Teams: []TeamLayout{
			{
				Team:     model.Team{Name: "A", Type: model.StreamAligned},
				Position: Position{X: 300, Y: 50},
				Width:    100,
				Height:   50,
			},
			{
				Team:     model.Team{Name: "B", Type: model.Platform},
				Position: Position{X: 0, Y: 50},
				Width:    100,
				Height:   50,
			},
		},
		Connections: []ConnectionLayout{
			{
				From:     Position{X: 300, Y: 75},
				To:       Position{X: 100, Y: 75}, // Going left
				FromTeam: "A",
				ToTeam:   "B",
				Mode:     model.XAsAService,
			},
		},
	}

	score := evaluateXaasNoTeamOverlap(layout)

	if score != 1.0 {
		t.Errorf("expected score 1.0 for horizontal negative direction, got %f", score)
	}
}

func TestEvaluateXaasNoTeamOverlap_VerticalNegativeDirection(t *testing.T) {
	// Vertical connector going up (dy < 0)
	layout := &DiagramLayout{
		Teams: []TeamLayout{
			{
				Team:     model.Team{Name: "A", Type: model.StreamAligned},
				Position: Position{X: 50, Y: 300},
				Width:    100,
				Height:   50,
			},
			{
				Team:     model.Team{Name: "B", Type: model.Platform},
				Position: Position{X: 50, Y: 0},
				Width:    100,
				Height:   50,
			},
		},
		Connections: []ConnectionLayout{
			{
				From:     Position{X: 100, Y: 300},
				To:       Position{X: 100, Y: 50}, // Going up
				FromTeam: "A",
				ToTeam:   "B",
				Mode:     model.XAsAService,
			},
		},
	}

	score := evaluateXaasNoTeamOverlap(layout)

	if score != 1.0 {
		t.Errorf("expected score 1.0 for vertical negative direction, got %f", score)
	}
}

func TestRectOverlaps(t *testing.T) {
	// Overlapping rectangles
	if !rectOverlaps(0, 0, 100, 100, 50, 50, 150, 150) {
		t.Error("expected rectangles to overlap")
	}

	// Non-overlapping rectangles (side by side)
	if rectOverlaps(0, 0, 100, 100, 200, 0, 300, 100) {
		t.Error("expected rectangles not to overlap")
	}

	// One inside the other
	if !rectOverlaps(0, 0, 100, 100, 25, 25, 75, 75) {
		t.Error("expected contained rectangle to overlap")
	}

	// Touching edges (should not overlap as we use < not <=)
	if rectOverlaps(0, 0, 100, 100, 100, 0, 200, 100) {
		t.Error("expected touching rectangles not to overlap")
	}
}

func TestEvaluateStreamAlignedCentered_StreamAlignedAtCenter(t *testing.T) {
	// Stream-aligned team at center, platform team at edge
	layout := &DiagramLayout{
		Teams: []TeamLayout{
			{
				Team:     model.Team{Name: "Stream", Type: model.StreamAligned},
				Position: Position{X: 200, Y: 200}, // Near center
				Width:    100,
				Height:   50,
			},
			{
				Team:     model.Team{Name: "Platform", Type: model.Platform},
				Position: Position{X: 10, Y: 10}, // At edge
				Width:    100,
				Height:   50,
			},
		},
		Width:  500,
		Height: 500,
	}

	score := evaluateStreamAlignedCentered(layout)

	// Should score well - stream at center, platform at edge
	if score < 0.5 {
		t.Errorf("expected score >= 0.5 for good layout, got %f", score)
	}
}

func TestEvaluateStreamAlignedCentered_StreamAlignedAtEdge(t *testing.T) {
	// Stream-aligned team at edge, platform team at center - bad layout
	layout := &DiagramLayout{
		Teams: []TeamLayout{
			{
				Team:     model.Team{Name: "Stream", Type: model.StreamAligned},
				Position: Position{X: 10, Y: 10}, // At edge
				Width:    100,
				Height:   50,
			},
			{
				Team:     model.Team{Name: "Platform", Type: model.Platform},
				Position: Position{X: 200, Y: 200}, // Near center
				Width:    100,
				Height:   50,
			},
		},
		Width:  500,
		Height: 500,
	}

	score := evaluateStreamAlignedCentered(layout)

	// Should score poorly - stream at edge, platform at center
	if score > 0.5 {
		t.Errorf("expected score < 0.5 for bad layout, got %f", score)
	}
}

func TestEvaluateStreamAlignedCentered_CenteredBetterThanEdge(t *testing.T) {
	// Good layout: stream-aligned at center
	goodLayout := &DiagramLayout{
		Teams: []TeamLayout{
			{
				Team:     model.Team{Name: "Stream", Type: model.StreamAligned},
				Position: Position{X: 200, Y: 225}, // Near center
				Width:    100,
				Height:   50,
			},
			{
				Team:     model.Team{Name: "Enablers", Type: model.Enabling},
				Position: Position{X: 400, Y: 225}, // At right edge
				Width:    90,
				Height:   80,
			},
		},
		Width:  500,
		Height: 500,
	}

	// Bad layout: stream-aligned at edge
	badLayout := &DiagramLayout{
		Teams: []TeamLayout{
			{
				Team:     model.Team{Name: "Stream", Type: model.StreamAligned},
				Position: Position{X: 10, Y: 10}, // At corner
				Width:    100,
				Height:   50,
			},
			{
				Team:     model.Team{Name: "Enablers", Type: model.Enabling},
				Position: Position{X: 200, Y: 225}, // Near center
				Width:    90,
				Height:   80,
			},
		},
		Width:  500,
		Height: 500,
	}

	goodScore := evaluateStreamAlignedCentered(goodLayout)
	badScore := evaluateStreamAlignedCentered(badLayout)

	if goodScore <= badScore {
		t.Errorf("centered stream-aligned should score better: good=%f, bad=%f", goodScore, badScore)
	}
}

func TestEvaluateStreamAlignedCentered_EmptyLayout(t *testing.T) {
	layout := &DiagramLayout{
		Teams:  []TeamLayout{},
		Width:  0,
		Height: 0,
	}

	score := evaluateStreamAlignedCentered(layout)

	if score != 1.0 {
		t.Errorf("expected score 1.0 for empty layout, got %f", score)
	}
}

func TestEvaluateStreamAlignedCentered_OnlyStreamAligned(t *testing.T) {
	// Only stream-aligned teams, no other teams
	layout := &DiagramLayout{
		Teams: []TeamLayout{
			{
				Team:     model.Team{Name: "Stream1", Type: model.StreamAligned},
				Position: Position{X: 200, Y: 200},
				Width:    100,
				Height:   50,
			},
			{
				Team:     model.Team{Name: "Stream2", Type: model.StreamAligned},
				Position: Position{X: 200, Y: 300},
				Width:    100,
				Height:   50,
			},
		},
		Width:  500,
		Height: 600,
	}

	score := evaluateStreamAlignedCentered(layout)

	// Should be a reasonable score
	if score < 0.3 || score > 1.0 {
		t.Errorf("expected reasonable score, got %f", score)
	}
}

func TestPointToLineDistance_PerpendicularPoint(t *testing.T) {
	// Point (5, 0) is perpendicular to horizontal line from (0,5) to (10,5)
	dist := pointToLineDistance(5, 0, 0, 5, 10, 5)
	if dist != 5.0 {
		t.Errorf("expected distance 5.0, got %f", dist)
	}
}

func TestPointToLineDistance_PointOnLine(t *testing.T) {
	// Point (5, 5) is on the line from (0,5) to (10,5)
	dist := pointToLineDistance(5, 5, 0, 5, 10, 5)
	if dist != 0.0 {
		t.Errorf("expected distance 0.0, got %f", dist)
	}
}

func TestPointToLineDistance_PointAtEndpoint(t *testing.T) {
	// Point (0, 0) at the start of line from (0,0) to (10,0)
	dist := pointToLineDistance(0, 0, 0, 0, 10, 0)
	if dist != 0.0 {
		t.Errorf("expected distance 0.0, got %f", dist)
	}
}

func TestPointToLineDistance_PointBeyondEndpoint(t *testing.T) {
	// Point (15, 0) is beyond the end of line from (0,0) to (10,0)
	// Should return distance to closest endpoint (10,0), which is 5
	dist := pointToLineDistance(15, 0, 0, 0, 10, 0)
	if dist != 5.0 {
		t.Errorf("expected distance 5.0, got %f", dist)
	}
}

func TestPointToLineDistance_ZeroLengthLine(t *testing.T) {
	// Line is a single point (5,5), distance from (0,0) should be sqrt(50)
	dist := pointToLineDistance(0, 0, 5, 5, 5, 5)
	expected := 7.0710678118654755 // sqrt(50)
	if dist < expected-0.001 || dist > expected+0.001 {
		t.Errorf("expected distance ~%f, got %f", expected, dist)
	}
}

func TestEvaluateEnablingAwayFromXaas_NoEnablingTeams(t *testing.T) {
	layout := &DiagramLayout{
		Teams: []TeamLayout{
			{
				Team:     model.Team{Name: "A", Type: model.StreamAligned},
				Position: Position{X: 0, Y: 0},
				Width:    100,
				Height:   50,
			},
		},
		Connections: []ConnectionLayout{
			{
				From: Position{X: 50, Y: 50},
				To:   Position{X: 50, Y: 150},
				Mode: model.XAsAService,
			},
		},
	}

	score := evaluateEnablingAwayFromXaas(layout)
	if score != 1.0 {
		t.Errorf("expected score 1.0 when no enabling teams, got %f", score)
	}
}

func TestEvaluateEnablingAwayFromXaas_NoXaasConnectors(t *testing.T) {
	layout := &DiagramLayout{
		Teams: []TeamLayout{
			{
				Team:     model.Team{Name: "E", Type: model.Enabling},
				Position: Position{X: 0, Y: 0},
				Width:    100,
				Height:   50,
			},
		},
		Connections: []ConnectionLayout{
			{
				From: Position{X: 50, Y: 50},
				To:   Position{X: 50, Y: 150},
				Mode: model.Facilitating,
			},
		},
	}

	score := evaluateEnablingAwayFromXaas(layout)
	if score != 1.0 {
		t.Errorf("expected score 1.0 when no x-as-a-service connectors, got %f", score)
	}
}

func TestEvaluateEnablingAwayFromXaas_EnablingFarFromXaas(t *testing.T) {
	layout := &DiagramLayout{
		Teams: []TeamLayout{
			{
				Team:     model.Team{Name: "E", Type: model.Enabling},
				Position: Position{X: 500, Y: 500}, // Far from connector
				Width:    100,
				Height:   50,
			},
			{
				Team:     model.Team{Name: "A", Type: model.StreamAligned},
				Position: Position{X: 0, Y: 0},
				Width:    100,
				Height:   50,
			},
		},
		Connections: []ConnectionLayout{
			{
				From: Position{X: 50, Y: 50},
				To:   Position{X: 50, Y: 150},
				Mode: model.XAsAService,
			},
		},
	}

	score := evaluateEnablingAwayFromXaas(layout)
	if score < 0.5 {
		t.Errorf("expected high score when enabling is far from x-as-a-service, got %f", score)
	}
}

func TestEvaluateEnablingAwayFromXaas_EnablingNearXaas(t *testing.T) {
	layout := &DiagramLayout{
		Teams: []TeamLayout{
			{
				Team:     model.Team{Name: "E", Type: model.Enabling},
				Position: Position{X: 40, Y: 90}, // Very close to connector
				Width:    100,
				Height:   50,
			},
			{
				Team:     model.Team{Name: "A", Type: model.StreamAligned},
				Position: Position{X: 0, Y: 0},
				Width:    100,
				Height:   50,
			},
		},
		Connections: []ConnectionLayout{
			{
				From: Position{X: 50, Y: 50},
				To:   Position{X: 50, Y: 150},
				Mode: model.XAsAService,
			},
		},
	}

	score := evaluateEnablingAwayFromXaas(layout)
	if score > 0.5 {
		t.Errorf("expected low score when enabling is near x-as-a-service, got %f", score)
	}
}

func TestFilterTeamsByType(t *testing.T) {
	layout := &DiagramLayout{
		Teams: []TeamLayout{
			{Team: model.Team{Name: "S1", Type: model.StreamAligned}},
			{Team: model.Team{Name: "P1", Type: model.Platform}},
			{Team: model.Team{Name: "S2", Type: model.StreamAligned}},
			{Team: model.Team{Name: "E1", Type: model.Enabling}},
		},
	}

	streamTeams := filterTeamsByType(layout, model.StreamAligned)
	if len(streamTeams) != 2 {
		t.Errorf("expected 2 stream-aligned teams, got %d", len(streamTeams))
	}

	platformTeams := filterTeamsByType(layout, model.Platform)
	if len(platformTeams) != 1 {
		t.Errorf("expected 1 platform team, got %d", len(platformTeams))
	}

	enablingTeams := filterTeamsByType(layout, model.Enabling)
	if len(enablingTeams) != 1 {
		t.Errorf("expected 1 enabling team, got %d", len(enablingTeams))
	}

	complicatedTeams := filterTeamsByType(layout, model.ComplicatedSubsystem)
	if len(complicatedTeams) != 0 {
		t.Errorf("expected 0 complicated-subsystem teams, got %d", len(complicatedTeams))
	}
}

func TestEvaluateStreamAlignedStacking_NoStreamTeams(t *testing.T) {
	layout := &DiagramLayout{
		Teams: []TeamLayout{
			{
				Team:     model.Team{Name: "P", Type: model.Platform},
				Position: Position{X: 0, Y: 0},
				Width:    100,
				Height:   50,
			},
		},
	}

	score := evaluateStreamAlignedStacking(layout)
	if score != 1.0 {
		t.Errorf("expected score 1.0 when no stream-aligned teams, got %f", score)
	}
}

func TestEvaluateStreamAlignedStacking_OneStreamTeam(t *testing.T) {
	layout := &DiagramLayout{
		Teams: []TeamLayout{
			{
				Team:     model.Team{Name: "S", Type: model.StreamAligned},
				Position: Position{X: 100, Y: 0},
				Width:    100,
				Height:   50,
			},
		},
	}

	score := evaluateStreamAlignedStacking(layout)
	if score != 1.0 {
		t.Errorf("expected score 1.0 when only one stream-aligned team, got %f", score)
	}
}

func TestEvaluateStreamAlignedStacking_PerfectlyAligned(t *testing.T) {
	layout := &DiagramLayout{
		Teams: []TeamLayout{
			{
				Team:     model.Team{Name: "S1", Type: model.StreamAligned},
				Position: Position{X: 100, Y: 0},
				Width:    100,
				Height:   50,
			},
			{
				Team:     model.Team{Name: "S2", Type: model.StreamAligned},
				Position: Position{X: 100, Y: 60}, // Same X position
				Width:    100,
				Height:   50,
			},
			{
				Team:     model.Team{Name: "S3", Type: model.StreamAligned},
				Position: Position{X: 100, Y: 120}, // Same X position
				Width:    100,
				Height:   50,
			},
		},
	}

	score := evaluateStreamAlignedStacking(layout)
	if score != 1.0 {
		t.Errorf("expected score 1.0 for perfectly aligned stream teams, got %f", score)
	}
}

func TestEvaluateStreamAlignedStacking_MisalignedTeams(t *testing.T) {
	layout := &DiagramLayout{
		Teams: []TeamLayout{
			{
				Team:     model.Team{Name: "S1", Type: model.StreamAligned},
				Position: Position{X: 0, Y: 0},
				Width:    100,
				Height:   50,
			},
			{
				Team:     model.Team{Name: "S2", Type: model.StreamAligned},
				Position: Position{X: 200, Y: 60}, // Different X position
				Width:    100,
				Height:   50,
			},
		},
	}

	score := evaluateStreamAlignedStacking(layout)
	if score >= 1.0 {
		t.Errorf("expected score < 1.0 for misaligned stream teams, got %f", score)
	}
}

func TestEvaluateStreamAlignedStacking_AlignedBetterThanMisaligned(t *testing.T) {
	alignedLayout := &DiagramLayout{
		Teams: []TeamLayout{
			{
				Team:     model.Team{Name: "S1", Type: model.StreamAligned},
				Position: Position{X: 100, Y: 0},
				Width:    100,
				Height:   50,
			},
			{
				Team:     model.Team{Name: "S2", Type: model.StreamAligned},
				Position: Position{X: 100, Y: 60},
				Width:    100,
				Height:   50,
			},
		},
	}

	misalignedLayout := &DiagramLayout{
		Teams: []TeamLayout{
			{
				Team:     model.Team{Name: "S1", Type: model.StreamAligned},
				Position: Position{X: 0, Y: 0},
				Width:    100,
				Height:   50,
			},
			{
				Team:     model.Team{Name: "S2", Type: model.StreamAligned},
				Position: Position{X: 300, Y: 60},
				Width:    100,
				Height:   50,
			},
		},
	}

	alignedScore := evaluateStreamAlignedStacking(alignedLayout)
	misalignedScore := evaluateStreamAlignedStacking(misalignedLayout)

	if alignedScore <= misalignedScore {
		t.Errorf("aligned teams should score higher: aligned=%f, misaligned=%f", alignedScore, misalignedScore)
	}
}

func TestEvaluateRelatedTeamProximity_NoConnections(t *testing.T) {
	layout := &DiagramLayout{
		Teams: []TeamLayout{
			{Team: model.Team{Name: "A"}, Position: Position{X: 0, Y: 0}, Width: 100, Height: 50},
			{Team: model.Team{Name: "B"}, Position: Position{X: 200, Y: 0}, Width: 100, Height: 50},
		},
	}
	diagram := &model.Diagram{} // No interactions or dependencies

	score := evaluateRelatedTeamProximity(layout, diagram)
	if score != 1.0 {
		t.Errorf("expected score 1.0 for no connections, got %f", score)
	}
}

func TestEvaluateRelatedTeamProximity_WithDependencies(t *testing.T) {
	closeLayout := &DiagramLayout{
		Teams: []TeamLayout{
			{Team: model.Team{Name: "A"}, Position: Position{X: 0, Y: 0}, Width: 100, Height: 50},
			{Team: model.Team{Name: "B"}, Position: Position{X: 110, Y: 0}, Width: 100, Height: 50},
		},
	}
	farLayout := &DiagramLayout{
		Teams: []TeamLayout{
			{Team: model.Team{Name: "A"}, Position: Position{X: 0, Y: 0}, Width: 100, Height: 50},
			{Team: model.Team{Name: "B"}, Position: Position{X: 500, Y: 0}, Width: 100, Height: 50},
		},
	}
	diagram := &model.Diagram{
		Dependencies: []model.Dependency{
			{From: "A", To: "B", Label: "api"},
		},
	}

	closeScore := evaluateRelatedTeamProximity(closeLayout, diagram)
	farScore := evaluateRelatedTeamProximity(farLayout, diagram)

	if closeScore <= farScore {
		t.Errorf("closer teams should score higher: close=%f, far=%f", closeScore, farScore)
	}
}

func TestEvaluateRelatedTeamProximity_MissingTeam(t *testing.T) {
	layout := &DiagramLayout{
		Teams: []TeamLayout{
			{Team: model.Team{Name: "A"}, Position: Position{X: 0, Y: 0}, Width: 100, Height: 50},
			// Team "B" is missing
		},
	}
	diagram := &model.Diagram{
		Interactions: []model.Interaction{
			{From: "A", To: "B", Mode: model.XAsAService},
		},
	}

	score := evaluateRelatedTeamProximity(layout, diagram)
	// With missing team, no valid connections are counted, so should return 1.0
	if score != 1.0 {
		t.Errorf("expected score 1.0 when team is missing, got %f", score)
	}
}

func TestEvaluateRelatedTeamProximity_MixedConnections(t *testing.T) {
	layout := &DiagramLayout{
		Teams: []TeamLayout{
			{Team: model.Team{Name: "A"}, Position: Position{X: 0, Y: 0}, Width: 100, Height: 50},
			{Team: model.Team{Name: "B"}, Position: Position{X: 110, Y: 0}, Width: 100, Height: 50},
			{Team: model.Team{Name: "C"}, Position: Position{X: 220, Y: 0}, Width: 100, Height: 50},
		},
	}
	diagram := &model.Diagram{
		Interactions: []model.Interaction{
			{From: "A", To: "B", Mode: model.XAsAService},
		},
		Dependencies: []model.Dependency{
			{From: "B", To: "C", Label: "db"},
		},
	}

	score := evaluateRelatedTeamProximity(layout, diagram)
	// Should have a reasonable score (both connections are close)
	if score < 0.3 || score > 1.0 {
		t.Errorf("expected reasonable score for mixed connections, got %f", score)
	}
}

func TestEvaluatePlatformBelowStream_NoStreamTeams(t *testing.T) {
	layout := &DiagramLayout{
		Teams: []TeamLayout{
			{Team: model.Team{Name: "P", Type: model.Platform}, Position: Position{X: 0, Y: 0}, Width: 100, Height: 50},
		},
	}

	score := evaluatePlatformBelowStream(layout)
	if score != 1.0 {
		t.Errorf("expected score 1.0 when no stream-aligned teams, got %f", score)
	}
}

func TestEvaluatePlatformBelowStream_NoPlatformTeams(t *testing.T) {
	layout := &DiagramLayout{
		Teams: []TeamLayout{
			{Team: model.Team{Name: "S", Type: model.StreamAligned}, Position: Position{X: 0, Y: 0}, Width: 100, Height: 50},
		},
	}

	score := evaluatePlatformBelowStream(layout)
	if score != 1.0 {
		t.Errorf("expected score 1.0 when no platform teams, got %f", score)
	}
}

func TestEvaluatePlatformBelowStream_PlatformBelow(t *testing.T) {
	layout := &DiagramLayout{
		Teams: []TeamLayout{
			{Team: model.Team{Name: "S", Type: model.StreamAligned}, Position: Position{X: 0, Y: 0}, Width: 100, Height: 50},
			{Team: model.Team{Name: "P", Type: model.Platform}, Position: Position{X: 0, Y: 100}, Width: 100, Height: 50}, // Below stream
		},
	}

	score := evaluatePlatformBelowStream(layout)
	if score != 1.0 {
		t.Errorf("expected score 1.0 when platform is below stream, got %f", score)
	}
}

func TestEvaluatePlatformBelowStream_PlatformAbove(t *testing.T) {
	layout := &DiagramLayout{
		Teams: []TeamLayout{
			{Team: model.Team{Name: "S", Type: model.StreamAligned}, Position: Position{X: 0, Y: 100}, Width: 100, Height: 50},
			{Team: model.Team{Name: "P", Type: model.Platform}, Position: Position{X: 0, Y: 0}, Width: 100, Height: 50}, // Above stream
		},
	}

	score := evaluatePlatformBelowStream(layout)
	if score >= 1.0 {
		t.Errorf("expected score < 1.0 when platform is above stream, got %f", score)
	}
}

func TestEvaluatePlatformBelowStream_ComplicatedSubsystemBelow(t *testing.T) {
	layout := &DiagramLayout{
		Teams: []TeamLayout{
			{Team: model.Team{Name: "S", Type: model.StreamAligned}, Position: Position{X: 0, Y: 0}, Width: 100, Height: 50},
			{Team: model.Team{Name: "C", Type: model.ComplicatedSubsystem}, Position: Position{X: 0, Y: 100}, Width: 100, Height: 50},
		},
	}

	score := evaluatePlatformBelowStream(layout)
	if score != 1.0 {
		t.Errorf("expected score 1.0 when complicated-subsystem is below stream, got %f", score)
	}
}

func TestEvaluatePlatformBelowStream_MixedPositions(t *testing.T) {
	layout := &DiagramLayout{
		Teams: []TeamLayout{
			{Team: model.Team{Name: "S", Type: model.StreamAligned}, Position: Position{X: 0, Y: 50}, Width: 100, Height: 50},
			{Team: model.Team{Name: "P1", Type: model.Platform}, Position: Position{X: 0, Y: 150}, Width: 100, Height: 50}, // Correct
			{Team: model.Team{Name: "P2", Type: model.Platform}, Position: Position{X: 0, Y: 0}, Width: 100, Height: 50},   // Wrong
		},
	}

	score := evaluatePlatformBelowStream(layout)
	// One of two platforms is incorrectly positioned
	if score != 0.5 {
		t.Errorf("expected score 0.5 when half platforms are correct, got %f", score)
	}
}
