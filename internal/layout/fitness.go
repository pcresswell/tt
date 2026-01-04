package layout

import (
	"math"

	"topo/internal/model"
)

// filterTeamsByType returns all teams of the specified type from the layout
func filterTeamsByType(layout *DiagramLayout, teamType model.TeamType) []TeamLayout {
	var result []TeamLayout
	for _, team := range layout.Teams {
		if team.Team.Type == teamType {
			result = append(result, team)
		}
	}
	return result
}

// distance calculates the Euclidean distance between two points
func distance(x1, y1, x2, y2 float64) float64 {
	dx := x2 - x1
	dy := y2 - y1
	return math.Sqrt(dx*dx + dy*dy)
}

// FitnessScore represents the quality of a layout
// Higher scores are better
type FitnessScore struct {
	Total                  float64
	StreamAlignedStacking  float64 // Stream-aligned teams should stack vertically (same X)
	XaasConnectorLength    float64 // Shorter x-as-a-service connectors are better
	PlatformBelowStream    float64 // Platform teams should be below all stream-aligned teams
	EnablingAwayFromXaas   float64 // Enabling teams should be far from x-as-a-service connectors
	NoTeamOverlap          float64 // Penalty for overlapping teams (except intended overlaps)
	NoConnectorTeamOverlap float64 // Penalty for connectors passing through teams
	CompactSquareShape     float64 // Layouts should be square-like and well-filled (not jagged)
	SmallImageSize         float64 // Smaller, more compressed images are better
	XaasNoTeamOverlap      float64 // X-as-a-service U-shapes must never overlap teams
	StreamAlignedCentered  float64 // Stream-aligned teams should be near center, others at periphery
}

// FitnessWeights defines the importance of each fitness criterion
type FitnessWeights struct {
	StreamAlignedStacking  float64
	XaasConnectorLength    float64
	PlatformBelowStream    float64
	EnablingAwayFromXaas   float64
	NoTeamOverlap          float64
	NoConnectorTeamOverlap float64
	CompactSquareShape     float64
	SmallImageSize         float64
	XaasNoTeamOverlap      float64
	StreamAlignedCentered  float64
}

// DefaultWeights returns the default fitness weights
func DefaultWeights() FitnessWeights {
	return FitnessWeights{
		StreamAlignedStacking:  50.0,  // Very important - stream-aligned should stack vertically
		XaasConnectorLength:    30.0,  // Important - shorter x-as-a-service connectors
		PlatformBelowStream:    50.0,  // Very important - platform below stream-aligned
		EnablingAwayFromXaas:   20.0,  // Important - enabling teams away from connectors
		NoTeamOverlap:          100.0, // Critical - heavily penalize unintended overlaps
		NoConnectorTeamOverlap: 100.0, // Critical - heavily penalize connector-team overlaps
		CompactSquareShape:     40.0,  // Important - prefer square-like filled compositions
		SmallImageSize:         35.0,  // Important - prefer smaller, more compressed images
		XaasNoTeamOverlap:      200.0, // Absolute - x-as-a-service U-shapes must NEVER overlap teams
		StreamAlignedCentered:  45.0,  // Important - stream-aligned at center, others at periphery
	}
}

// EvaluateFitness calculates the fitness score for a layout
func EvaluateFitness(layout *DiagramLayout, diagram *model.Diagram, weights FitnessWeights) FitnessScore {
	score := FitnessScore{}

	// Calculate individual fitness components based on user-specified criteria
	score.StreamAlignedStacking = evaluateStreamAlignedStacking(layout)
	score.XaasConnectorLength = evaluateXaasConnectorLength(layout)
	score.PlatformBelowStream = evaluatePlatformBelowStream(layout)
	score.EnablingAwayFromXaas = evaluateEnablingAwayFromXaas(layout)
	score.NoTeamOverlap = evaluateTeamOverlap(layout, diagram)
	score.NoConnectorTeamOverlap = evaluateConnectorTeamOverlap(layout)
	score.CompactSquareShape = evaluateCompactSquareShape(layout)
	score.SmallImageSize = evaluateSmallImageSize(layout)
	score.XaasNoTeamOverlap = evaluateXaasNoTeamOverlap(layout)
	score.StreamAlignedCentered = evaluateStreamAlignedCentered(layout)

	// Calculate weighted total
	score.Total = score.StreamAlignedStacking*weights.StreamAlignedStacking +
		score.XaasConnectorLength*weights.XaasConnectorLength +
		score.PlatformBelowStream*weights.PlatformBelowStream +
		score.EnablingAwayFromXaas*weights.EnablingAwayFromXaas +
		score.NoTeamOverlap*weights.NoTeamOverlap +
		score.NoConnectorTeamOverlap*weights.NoConnectorTeamOverlap +
		score.CompactSquareShape*weights.CompactSquareShape +
		score.SmallImageSize*weights.SmallImageSize +
		score.XaasNoTeamOverlap*weights.XaasNoTeamOverlap +
		score.StreamAlignedCentered*weights.StreamAlignedCentered

	return score
}

// evaluateStreamAlignedStacking returns a score based on how well stream-aligned teams are stacked vertically
// Returns 1.0 when all stream-aligned teams have the same X position, decreases with X variance
func evaluateStreamAlignedStacking(layout *DiagramLayout) float64 {
	streamTeams := filterTeamsByType(layout, model.StreamAligned)

	if len(streamTeams) <= 1 {
		return 1.0 // Perfect score if 0 or 1 stream-aligned team
	}

	// Calculate variance in X positions
	// Perfect stacking = all same X = variance of 0
	sumX := 0.0
	for _, team := range streamTeams {
		sumX += team.Position.X
	}
	meanX := sumX / float64(len(streamTeams))

	variance := 0.0
	for _, team := range streamTeams {
		diff := team.Position.X - meanX
		variance += diff * diff
	}
	variance /= float64(len(streamTeams))

	// Convert variance to score: 0 variance = 1.0, higher variance = lower score
	// Using sqrt of variance (standard deviation) for more intuitive scaling
	stdDev := math.Sqrt(variance)
	return 1.0 / (1.0 + stdDev/50.0) // 50 is a scaling factor
}

// evaluateXaasConnectorLength returns a score based on x-as-a-service connector lengths
// Returns higher scores for shorter total x-as-a-service connector length
func evaluateXaasConnectorLength(layout *DiagramLayout) float64 {
	totalLength := 0.0
	xaasCount := 0

	for _, conn := range layout.Connections {
		if conn.Mode != model.XAsAService {
			continue
		}
		xaasCount++
		totalLength += distance(conn.From.X, conn.From.Y, conn.To.X, conn.To.Y)
	}

	if xaasCount == 0 {
		return 1.0
	}

	// Average length per connector
	avgLength := totalLength / float64(xaasCount)

	// Shorter is better: score decreases as length increases
	// Reference length of 100 gives score of 0.5
	return 100.0 / (100.0 + avgLength)
}

// evaluatePlatformBelowStream returns a score based on whether platform teams are below stream-aligned teams
// Returns 1.0 when all platform teams are below all stream-aligned teams
func evaluatePlatformBelowStream(layout *DiagramLayout) float64 {
	// Find the bottom-most Y of all stream-aligned teams
	streamBottomY := 0.0
	hasStreamTeams := false
	for _, team := range layout.Teams {
		if team.Team.Type == model.StreamAligned {
			hasStreamTeams = true
			bottomY := team.Position.Y + team.Height
			if bottomY > streamBottomY {
				streamBottomY = bottomY
			}
		}
	}

	if !hasStreamTeams {
		return 1.0 // No stream-aligned teams, perfect score
	}

	// Check each platform/complicated-subsystem team
	violations := 0
	platformCount := 0
	for _, team := range layout.Teams {
		if team.Team.Type == model.Platform || team.Team.Type == model.ComplicatedSubsystem {
			platformCount++
			// Platform team's top should be at or below stream-aligned bottom
			if team.Position.Y < streamBottomY {
				violations++
			}
		}
	}

	if platformCount == 0 {
		return 1.0 // No platform teams, perfect score
	}

	// Score based on proportion of teams correctly positioned
	return float64(platformCount-violations) / float64(platformCount)
}

// evaluateEnablingAwayFromXaas returns a score based on distance of enabling teams from x-as-a-service connectors
// Returns higher scores when enabling teams are further from connectors
func evaluateEnablingAwayFromXaas(layout *DiagramLayout) float64 {
	enablingTeams := filterTeamsByType(layout, model.Enabling)

	if len(enablingTeams) == 0 {
		return 1.0 // No enabling teams, perfect score
	}

	// Find all x-as-a-service connectors
	var xaasConnectors []ConnectionLayout
	for _, conn := range layout.Connections {
		if conn.Mode == model.XAsAService {
			xaasConnectors = append(xaasConnectors, conn)
		}
	}

	if len(xaasConnectors) == 0 {
		return 1.0 // No x-as-a-service connectors, perfect score
	}

	// Calculate minimum distance from each enabling team to any x-as-a-service connector
	totalMinDistance := 0.0
	for _, enabling := range enablingTeams {
		minDist := math.MaxFloat64
		enablingCenter := enabling.Center()

		for _, conn := range xaasConnectors {
			// Calculate distance from enabling team center to connector line
			dist := pointToLineDistance(enablingCenter.X, enablingCenter.Y,
				conn.From.X, conn.From.Y, conn.To.X, conn.To.Y)
			if dist < minDist {
				minDist = dist
			}
		}
		totalMinDistance += minDist
	}

	avgMinDistance := totalMinDistance / float64(len(enablingTeams))

	// Further is better: score increases with distance
	// Reference distance of 50 gives score of 0.5
	return avgMinDistance / (50.0 + avgMinDistance)
}

// pointToLineDistance calculates the perpendicular distance from a point to a line segment
func pointToLineDistance(px, py, x1, y1, x2, y2 float64) float64 {
	// Vector from line start to point
	dx := x2 - x1
	dy := y2 - y1

	// Length squared of line segment
	lengthSq := dx*dx + dy*dy

	if lengthSq == 0 {
		// Line segment is a point
		return math.Sqrt((px-x1)*(px-x1) + (py-y1)*(py-y1))
	}

	// Project point onto line, clamped to segment
	t := math.Max(0, math.Min(1, ((px-x1)*dx+(py-y1)*dy)/lengthSq))

	// Closest point on segment
	closestX := x1 + t*dx
	closestY := y1 + t*dy

	// Distance to closest point
	return math.Sqrt((px-closestX)*(px-closestX) + (py-closestY)*(py-closestY))
}

// evaluateTeamOverlap returns a score based on unintended team overlaps
// Returns 1.0 for no overlaps, decreases with more overlap area
func evaluateTeamOverlap(layout *DiagramLayout, diagram *model.Diagram) float64 {
	// Build set of intended overlaps (enabling teams with facilitating/collaboration)
	intendedOverlaps := make(map[string]map[string]bool)
	for _, interaction := range diagram.Interactions {
		if interaction.Mode == model.Facilitating || interaction.Mode == model.Collaboration {
			// Find the teams
			var fromTeam, toTeam *TeamLayout
			for i := range layout.Teams {
				if layout.Teams[i].Team.Name == interaction.From {
					fromTeam = &layout.Teams[i]
				}
				if layout.Teams[i].Team.Name == interaction.To {
					toTeam = &layout.Teams[i]
				}
			}
			// Only intended if from is an enabling team
			if fromTeam != nil && toTeam != nil && fromTeam.Team.Type == model.Enabling {
				if intendedOverlaps[interaction.From] == nil {
					intendedOverlaps[interaction.From] = make(map[string]bool)
				}
				intendedOverlaps[interaction.From][interaction.To] = true
			}
		}
	}

	totalOverlapArea := 0.0
	for i := 0; i < len(layout.Teams); i++ {
		for j := i + 1; j < len(layout.Teams); j++ {
			teamA := &layout.Teams[i]
			teamB := &layout.Teams[j]

			// Check if this is an intended overlap
			if intendedOverlaps[teamA.Team.Name][teamB.Team.Name] ||
				intendedOverlaps[teamB.Team.Name][teamA.Team.Name] {
				continue
			}

			// Calculate overlap area
			overlapArea := calculateOverlapArea(teamA, teamB)
			totalOverlapArea += overlapArea
		}
	}

	// Convert to a score (1.0 = perfect, decreases with overlap)
	if totalOverlapArea == 0 {
		return 1.0
	}
	return 1.0 / (1.0 + totalOverlapArea/1000.0)
}

// calculateOverlapArea returns the area of overlap between two teams
func calculateOverlapArea(a, b *TeamLayout) float64 {
	// Calculate overlap in X
	overlapX := math.Max(0, math.Min(a.Position.X+a.Width, b.Position.X+b.Width)-math.Max(a.Position.X, b.Position.X))
	// Calculate overlap in Y
	overlapY := math.Max(0, math.Min(a.Position.Y+a.Height, b.Position.Y+b.Height)-math.Max(a.Position.Y, b.Position.Y))
	return overlapX * overlapY
}

// evaluateConnectorTeamOverlap returns a score based on connectors passing through teams
// Returns 1.0 for no overlaps, decreases with more overlaps
func evaluateConnectorTeamOverlap(layout *DiagramLayout) float64 {
	overlapCount := 0

	for _, conn := range layout.Connections {
		// Skip if this is a facilitating/collaboration connection (they may intentionally overlap)
		if conn.Mode == model.Facilitating || conn.Mode == model.Collaboration {
			continue
		}

		for _, team := range layout.Teams {
			// Skip the teams that are the endpoints of this connection
			if team.Team.Name == conn.FromTeam || team.Team.Name == conn.ToTeam {
				continue
			}

			if connectorIntersectsTeam(conn, team) {
				overlapCount++
			}
		}
	}

	if overlapCount == 0 {
		return 1.0
	}
	return 1.0 / (1.0 + float64(overlapCount))
}

// connectorIntersectsTeam checks if a connector line passes through a team's bounding box
func connectorIntersectsTeam(conn ConnectionLayout, team TeamLayout) bool {
	// Simple bounding box check for the connector line
	// A more accurate check would use line-rectangle intersection

	minX := math.Min(conn.From.X, conn.To.X)
	maxX := math.Max(conn.From.X, conn.To.X)
	minY := math.Min(conn.From.Y, conn.To.Y)
	maxY := math.Max(conn.From.Y, conn.To.Y)

	teamRight := team.Position.X + team.Width
	teamBottom := team.Position.Y + team.Height

	// Check if connector bounding box intersects team bounding box
	if maxX < team.Position.X || minX > teamRight {
		return false
	}
	if maxY < team.Position.Y || minY > teamBottom {
		return false
	}

	// For more accuracy, check if the line actually passes through the team
	// This is a simplified check - assumes mostly vertical or horizontal lines
	return lineIntersectsRect(conn.From.X, conn.From.Y, conn.To.X, conn.To.Y,
		team.Position.X, team.Position.Y, teamRight, teamBottom)
}

// lineIntersectsRect checks if a line segment intersects a rectangle
func lineIntersectsRect(x1, y1, x2, y2, rectX, rectY, rectRight, rectBottom float64) bool {
	// Check if either endpoint is inside the rectangle
	if pointInRect(x1, y1, rectX, rectY, rectRight, rectBottom) ||
		pointInRect(x2, y2, rectX, rectY, rectRight, rectBottom) {
		return true
	}

	// Check if line intersects any edge of the rectangle
	// Left edge
	if lineIntersectsLine(x1, y1, x2, y2, rectX, rectY, rectX, rectBottom) {
		return true
	}
	// Right edge
	if lineIntersectsLine(x1, y1, x2, y2, rectRight, rectY, rectRight, rectBottom) {
		return true
	}
	// Top edge
	if lineIntersectsLine(x1, y1, x2, y2, rectX, rectY, rectRight, rectY) {
		return true
	}
	// Bottom edge
	if lineIntersectsLine(x1, y1, x2, y2, rectX, rectBottom, rectRight, rectBottom) {
		return true
	}

	return false
}

// pointInRect checks if a point is inside a rectangle
func pointInRect(x, y, rectX, rectY, rectRight, rectBottom float64) bool {
	return x >= rectX && x <= rectRight && y >= rectY && y <= rectBottom
}

// lineIntersectsLine checks if two line segments intersect
func lineIntersectsLine(x1, y1, x2, y2, x3, y3, x4, y4 float64) bool {
	// Using cross product method
	d1 := direction(x3, y3, x4, y4, x1, y1)
	d2 := direction(x3, y3, x4, y4, x2, y2)
	d3 := direction(x1, y1, x2, y2, x3, y3)
	d4 := direction(x1, y1, x2, y2, x4, y4)

	if ((d1 > 0 && d2 < 0) || (d1 < 0 && d2 > 0)) &&
		((d3 > 0 && d4 < 0) || (d3 < 0 && d4 > 0)) {
		return true
	}

	// Check for collinear cases
	if d1 == 0 && onSegment(x3, y3, x4, y4, x1, y1) {
		return true
	}
	if d2 == 0 && onSegment(x3, y3, x4, y4, x2, y2) {
		return true
	}
	if d3 == 0 && onSegment(x1, y1, x2, y2, x3, y3) {
		return true
	}
	if d4 == 0 && onSegment(x1, y1, x2, y2, x4, y4) {
		return true
	}

	return false
}

func direction(x1, y1, x2, y2, x3, y3 float64) float64 {
	return (x3-x1)*(y2-y1) - (y3-y1)*(x2-x1)
}

func onSegment(x1, y1, x2, y2, x3, y3 float64) bool {
	return math.Min(x1, x2) <= x3 && x3 <= math.Max(x1, x2) &&
		math.Min(y1, y2) <= y3 && y3 <= math.Max(y1, y2)
}

// evaluateConnectorLength returns a score based on total connector length
// Returns higher scores for shorter total connector length
func evaluateConnectorLength(layout *DiagramLayout) float64 {
	totalLength := 0.0
	for _, conn := range layout.Connections {
		totalLength += distance(conn.From.X, conn.From.Y, conn.To.X, conn.To.Y)
	}

	if totalLength == 0 {
		return 1.0
	}
	// Normalize: shorter is better
	return 1000.0 / (1000.0 + totalLength)
}

// evaluateConnectorVerticality returns a score based on how vertical the x-as-a-service connectors are
// Returns 1.0 for perfectly vertical, decreases with more horizontal deviation
func evaluateConnectorVerticality(layout *DiagramLayout) float64 {
	if len(layout.Connections) == 0 {
		return 1.0
	}

	totalScore := 0.0
	xaasCount := 0

	for _, conn := range layout.Connections {
		if conn.Mode != model.XAsAService {
			continue
		}
		xaasCount++

		dx := math.Abs(conn.To.X - conn.From.X)
		dy := math.Abs(conn.To.Y - conn.From.Y)

		if dy == 0 {
			// Horizontal line - worst case
			totalScore += 0
		} else {
			// Score based on angle from vertical
			// tan(angle from vertical) = dx/dy
			// Perfect vertical: dx=0, score=1
			// 45 degrees: dx=dy, score=0.5
			totalScore += 1.0 / (1.0 + dx/dy)
		}
	}

	if xaasCount == 0 {
		return 1.0
	}
	return totalScore / float64(xaasCount)
}

// evaluateCompactness returns a score based on how compact the layout is
// Returns higher scores for smaller canvas area
func evaluateCompactness(layout *DiagramLayout) float64 {
	area := layout.Width * layout.Height
	if area == 0 {
		return 1.0
	}
	// Normalize: smaller area is better
	// Using a reference area of 500x500 = 250000
	return 250000.0 / (250000.0 + area)
}

// evaluateCompactSquareShape returns a score based on how square-like and well-filled the layout is
// Combines aspect ratio (closer to 1:1 is better) and fill ratio (teams filling more area is better)
// Returns higher scores for square, well-filled layouts
func evaluateCompactSquareShape(layout *DiagramLayout) float64 {
	if layout.Width == 0 || layout.Height == 0 || len(layout.Teams) == 0 {
		return 1.0
	}

	// 1. Aspect ratio score: closer to 1:1 is better
	aspectRatio := layout.Width / layout.Height
	if aspectRatio > 1 {
		aspectRatio = 1 / aspectRatio // Normalize so it's always <= 1
	}
	// aspectRatio is now between 0 and 1, where 1 = perfect square
	aspectScore := aspectRatio

	// 2. Fill ratio score: how much of the canvas is occupied by teams
	// Calculate total team area
	totalTeamArea := 0.0
	for _, team := range layout.Teams {
		totalTeamArea += team.Width * team.Height
	}

	canvasArea := layout.Width * layout.Height
	fillRatio := totalTeamArea / canvasArea
	// fillRatio will typically be between 0 and 1 (can be > 1 with overlapping teams)
	// Cap at 1 for scoring purposes
	if fillRatio > 1 {
		fillRatio = 1
	}
	fillScore := fillRatio

	// 3. Bounding box tightness: penalize jagged layouts
	// Calculate the bounding box of all teams and compare to canvas size
	if len(layout.Teams) > 0 {
		minX, minY := math.MaxFloat64, math.MaxFloat64
		maxX, maxY := 0.0, 0.0
		for _, team := range layout.Teams {
			if team.Position.X < minX {
				minX = team.Position.X
			}
			if team.Position.Y < minY {
				minY = team.Position.Y
			}
			if team.Position.X+team.Width > maxX {
				maxX = team.Position.X + team.Width
			}
			if team.Position.Y+team.Height > maxY {
				maxY = team.Position.Y + team.Height
			}
		}

		// Calculate how efficiently teams use the bounding box
		boundingBoxArea := (maxX - minX) * (maxY - minY)
		if boundingBoxArea > 0 {
			boundingBoxFill := totalTeamArea / boundingBoxArea
			if boundingBoxFill > 1 {
				boundingBoxFill = 1
			}
			// Combine fill within bounding box with overall fill
			fillScore = (fillScore + boundingBoxFill) / 2
		}
	}

	// Combine aspect ratio and fill ratio scores
	// Weight aspect ratio slightly higher since "square" was mentioned first
	return aspectScore*0.6 + fillScore*0.4
}

// evaluateXaasNoTeamOverlap returns a score based on whether x-as-a-service U-shapes overlap any teams
// Returns 1.0 when no overlaps, 0.0 when any overlap exists (hard constraint)
func evaluateXaasNoTeamOverlap(layout *DiagramLayout) float64 {
	// Parameters matching render.go
	uWidth := 30.0 * 0.30 // interactionSize * 0.30 from render.go
	lineWidth := 18.0     // Line thickness
	gap := 10.0

	for _, conn := range layout.Connections {
		if conn.Mode != model.XAsAService {
			continue
		}

		// Calculate direction vector
		dx := conn.To.X - conn.From.X
		dy := conn.To.Y - conn.From.Y
		length := distance(conn.From.X, conn.From.Y, conn.To.X, conn.To.Y)

		if length == 0 {
			continue
		}

		// Snap to horizontal or vertical (perpendicular lines only)
		var ux, uy float64
		if math.Abs(dx) >= math.Abs(dy) {
			// Horizontal
			if dx >= 0 {
				ux, uy = 1, 0
			} else {
				ux, uy = -1, 0
			}
		} else {
			// Vertical
			if dy >= 0 {
				ux, uy = 0, 1
			} else {
				ux, uy = 0, -1
			}
		}

		// Perpendicular vector
		px := -uy
		py := ux

		// Calculate U-shape bounding boxes
		// Distance to the flat bottom of each U
		bottomDist := length/2 - gap/2

		// U1 bounding box (from team side)
		u1MinX := math.Min(conn.From.X+px*(uWidth+lineWidth/2), conn.From.X-px*(uWidth+lineWidth/2))
		u1MaxX := math.Max(conn.From.X+px*(uWidth+lineWidth/2), conn.From.X-px*(uWidth+lineWidth/2))
		u1MinY := math.Min(conn.From.Y+py*(uWidth+lineWidth/2), conn.From.Y-py*(uWidth+lineWidth/2))
		u1MaxY := math.Max(conn.From.Y+py*(uWidth+lineWidth/2), conn.From.Y-py*(uWidth+lineWidth/2))

		// Extend to bottom of U
		u1EndX := conn.From.X + ux*bottomDist
		u1EndY := conn.From.Y + uy*bottomDist
		u1MinX = math.Min(u1MinX, u1EndX-math.Abs(px)*(uWidth+lineWidth/2))
		u1MaxX = math.Max(u1MaxX, u1EndX+math.Abs(px)*(uWidth+lineWidth/2))
		u1MinY = math.Min(u1MinY, u1EndY-math.Abs(py)*(uWidth+lineWidth/2))
		u1MaxY = math.Max(u1MaxY, u1EndY+math.Abs(py)*(uWidth+lineWidth/2))

		// U2 bounding box (to team side)
		u2MinX := math.Min(conn.To.X+px*(uWidth+lineWidth/2), conn.To.X-px*(uWidth+lineWidth/2))
		u2MaxX := math.Max(conn.To.X+px*(uWidth+lineWidth/2), conn.To.X-px*(uWidth+lineWidth/2))
		u2MinY := math.Min(conn.To.Y+py*(uWidth+lineWidth/2), conn.To.Y-py*(uWidth+lineWidth/2))
		u2MaxY := math.Max(conn.To.Y+py*(uWidth+lineWidth/2), conn.To.Y-py*(uWidth+lineWidth/2))

		// Extend to bottom of U
		u2EndX := conn.To.X - ux*bottomDist
		u2EndY := conn.To.Y - uy*bottomDist
		u2MinX = math.Min(u2MinX, u2EndX-math.Abs(px)*(uWidth+lineWidth/2))
		u2MaxX = math.Max(u2MaxX, u2EndX+math.Abs(px)*(uWidth+lineWidth/2))
		u2MinY = math.Min(u2MinY, u2EndY-math.Abs(py)*(uWidth+lineWidth/2))
		u2MaxY = math.Max(u2MaxY, u2EndY+math.Abs(py)*(uWidth+lineWidth/2))

		// Check each team for overlap
		for _, team := range layout.Teams {
			// Skip the source and target teams
			if team.Team.Name == conn.FromTeam || team.Team.Name == conn.ToTeam {
				continue
			}

			teamMinX := team.Position.X
			teamMaxX := team.Position.X + team.Width
			teamMinY := team.Position.Y
			teamMaxY := team.Position.Y + team.Height

			// Check if U1 overlaps with team
			if rectOverlaps(u1MinX, u1MinY, u1MaxX, u1MaxY, teamMinX, teamMinY, teamMaxX, teamMaxY) {
				return 0.0 // Hard failure
			}

			// Check if U2 overlaps with team
			if rectOverlaps(u2MinX, u2MinY, u2MaxX, u2MaxY, teamMinX, teamMinY, teamMaxX, teamMaxY) {
				return 0.0 // Hard failure
			}
		}
	}

	return 1.0 // No overlaps
}

// rectOverlaps checks if two rectangles overlap
func rectOverlaps(aMinX, aMinY, aMaxX, aMaxY, bMinX, bMinY, bMaxX, bMaxY float64) bool {
	return aMinX < bMaxX && aMaxX > bMinX && aMinY < bMaxY && aMaxY > bMinY
}

// evaluateStreamAlignedCentered returns a score based on whether stream-aligned teams
// are closer to the center and other teams are further from the center
// Returns higher scores when stream-aligned teams are centered and others are peripheral
func evaluateStreamAlignedCentered(layout *DiagramLayout) float64 {
	if len(layout.Teams) == 0 || layout.Width == 0 || layout.Height == 0 {
		return 1.0
	}

	// Calculate center of the layout
	centerX := layout.Width / 2
	centerY := layout.Height / 2

	// Calculate the maximum possible distance from center (diagonal / 2)
	maxDist := math.Sqrt(centerX*centerX+centerY*centerY) + 1 // +1 to avoid division by zero

	var streamAlignedScore float64
	var otherTeamsScore float64
	streamAlignedCount := 0
	otherTeamsCount := 0

	for _, team := range layout.Teams {
		// Calculate distance from team center to layout center
		teamCenterX := team.Position.X + team.Width/2
		teamCenterY := team.Position.Y + team.Height/2
		dist := distance(teamCenterX, teamCenterY, centerX, centerY)

		// Normalize distance to 0-1 range
		normalizedDist := dist / maxDist

		if team.Team.Type == model.StreamAligned {
			// Stream-aligned: closer to center is better (low distance = high score)
			streamAlignedScore += 1.0 - normalizedDist
			streamAlignedCount++
		} else {
			// Other teams: further from center is better (high distance = high score)
			otherTeamsScore += normalizedDist
			otherTeamsCount++
		}
	}

	// Calculate average scores
	avgStreamScore := 1.0
	if streamAlignedCount > 0 {
		avgStreamScore = streamAlignedScore / float64(streamAlignedCount)
	}

	avgOtherScore := 1.0
	if otherTeamsCount > 0 {
		avgOtherScore = otherTeamsScore / float64(otherTeamsCount)
	}

	// Combine scores - weight stream-aligned slightly higher since they're the focus
	return avgStreamScore*0.6 + avgOtherScore*0.4
}

// evaluateSmallImageSize returns a score based on how small/compressed the image is
// Returns higher scores for smaller canvas dimensions (width * height)
func evaluateSmallImageSize(layout *DiagramLayout) float64 {
	if layout.Width == 0 || layout.Height == 0 {
		return 1.0
	}

	// Calculate canvas area
	area := layout.Width * layout.Height

	// We want smaller areas to score higher
	// Use a reference area based on typical team sizes
	// A minimal layout with 2 teams might be around 400x300 = 120,000
	// A large layout might be 1000x800 = 800,000
	// Reference area of 200,000 gives score of 0.5 for a medium layout
	referenceArea := 200000.0

	// Score decreases as area increases
	// Score = referenceArea / (referenceArea + area)
	// At area = 0: score = 1.0
	// At area = referenceArea: score = 0.5
	// At area = 2*referenceArea: score = 0.33
	return referenceArea / (referenceArea + area)
}

// evaluateRelatedTeamProximity returns a score based on how close connected teams are
// Returns higher scores when connected teams are closer together
func evaluateRelatedTeamProximity(layout *DiagramLayout, diagram *model.Diagram) float64 {
	if len(diagram.Interactions) == 0 && len(diagram.Dependencies) == 0 {
		return 1.0
	}

	// Build a map of team names to their layouts
	teamMap := make(map[string]*TeamLayout)
	for i := range layout.Teams {
		teamMap[layout.Teams[i].Team.Name] = &layout.Teams[i]
	}

	totalScore := 0.0
	connectionCount := 0

	// Score interactions
	for _, interaction := range diagram.Interactions {
		fromTeam := teamMap[interaction.From]
		toTeam := teamMap[interaction.To]
		if fromTeam == nil || toTeam == nil {
			continue
		}

		distance := distanceBetweenTeams(fromTeam, toTeam)
		// Closer is better
		totalScore += 1.0 / (1.0 + distance/100.0)
		connectionCount++
	}

	// Score dependencies
	for _, dep := range diagram.Dependencies {
		fromTeam := teamMap[dep.From]
		toTeam := teamMap[dep.To]
		if fromTeam == nil || toTeam == nil {
			continue
		}

		distance := distanceBetweenTeams(fromTeam, toTeam)
		totalScore += 1.0 / (1.0 + distance/100.0)
		connectionCount++
	}

	if connectionCount == 0 {
		return 1.0
	}
	return totalScore / float64(connectionCount)
}

// distanceBetweenTeams calculates the distance between the centers of two teams
func distanceBetweenTeams(a, b *TeamLayout) float64 {
	centerA := a.Center()
	centerB := b.Center()
	return distance(centerA.X, centerA.Y, centerB.X, centerB.Y)
}
