package layout

import (
	"testing"

	"topo/internal/model"
)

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
