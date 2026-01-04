package layout

import (
	"math"
	"sort"

	"topo/internal/model"
)

// Configuration constants
const (
	TeamWidth              = 150.0
	TeamHeight             = 60.0
	StreamAlignedWidth     = 200.0 // Stream-aligned teams are wider
	StreamAlignedHeight    = 60.0
	VerticalTeamWidth      = 90.0
	VerticalTeamHeight     = 80.0
	HorizontalGap          = 30.0  // Reduced for more compact layout
	VerticalGap            = 25.0  // Reduced for more compact layout
	Padding                = 30.0  // Reduced for more compact layout
	RowGap                 = 10.0  // Reduced for more compact layout
)

// Position represents a 2D position
type Position struct {
	X, Y float64
}

// TeamLayout contains position information for a team
type TeamLayout struct {
	Team     model.Team
	Position Position
	Width    float64
	Height   float64
}

// Center returns the center point of the team box
func (t TeamLayout) Center() Position {
	return Position{
		X: t.Position.X + t.Width/2,
		Y: t.Position.Y + t.Height/2,
	}
}

// ConnectionLayout contains routing information for a connection
type ConnectionLayout struct {
	From            Position
	To              Position
	FromTeam        string
	ToTeam          string
	Label           string
	Mode            model.InteractionMode
	IsDashed        bool
	IsBidirectional bool
}

// DiagramLayout contains the complete layout for a diagram
type DiagramLayout struct {
	Teams       []TeamLayout
	Connections []ConnectionLayout
	Width       float64
	Height      float64
}

// platformPlacement tracks platform position during layout calculation
type platformPlacement struct {
	platform model.Team
	x, y, w  float64
}

// Layout calculates positions for all elements in a diagram
func Layout(diagram *model.Diagram) *DiagramLayout {
	if len(diagram.Teams) == 0 {
		return &DiagramLayout{
			Width:  Padding * 2,
			Height: Padding * 2,
		}
	}

	result := &DiagramLayout{}

	// Group teams by type
	teamsByType := groupTeamsByType(diagram.Teams)

	// Create a map of team name to index (for connections later)
	teamIndex := make(map[string]int)

	// Build maps of x-as-a-service connections for layout decisions
	xaasFromTo := make(map[string][]string) // source team -> list of target teams
	xaasToFrom := make(map[string][]string) // target team -> list of source teams
	for _, interaction := range diagram.Interactions {
		if interaction.Mode == model.XAsAService {
			xaasFromTo[interaction.From] = append(xaasFromTo[interaction.From], interaction.To)
			xaasToFrom[interaction.To] = append(xaasToFrom[interaction.To], interaction.From)
		}
	}

	teamIdx := 0

	// Get all team types
	streamAlignedTeams := teamsByType[model.StreamAligned]
	platformTeams := teamsByType[model.Platform]
	complicatedSubsystemTeams := teamsByType[model.ComplicatedSubsystem]
	enablingTeams := teamsByType[model.Enabling]

	// LAYOUT STRATEGY:
	// 1. Group stream-aligned teams by their primary platform connection
	// 2. Place groups of stream teams side-by-side, with each group above its platform
	// 3. Place platforms in a row below, spanning under their consumer groups
	// 4. Place complicated-subsystems alongside platforms
	// 5. Position enabling teams to overlap with their targets

	// Step 1: Group stream teams by their primary platform
	// This ensures teams sharing a platform are adjacent
	streamW, streamH := getTeamDimensions(model.StreamAligned)
	currentX := Padding
	streamRowY := Padding

	// Track each stream team's position for later reference
	streamPositions := make(map[string]Position)
	streamWidths := make(map[string]float64)

	// Build a map of platform -> consumers for grouping
	platformToConsumers := make(map[string][]model.Team)
	assignedStreams := make(map[string]bool)

	// First, assign each stream team to its primary platform
	for _, stream := range streamAlignedTeams {
		if targets, ok := xaasFromTo[stream.Name]; ok && len(targets) > 0 {
			// Find the first platform target (primary)
			for _, target := range targets {
				// Check if this target is a platform
				isPlatform := false
				for _, p := range platformTeams {
					if p.Name == target {
						isPlatform = true
						break
					}
				}
				if isPlatform {
					platformToConsumers[target] = append(platformToConsumers[target], stream)
					assignedStreams[stream.Name] = true
					break
				}
			}
		}
	}

	// Position stream teams grouped by platform
	// First, place streams for each platform in order
	for _, platform := range platformTeams {
		consumers := platformToConsumers[platform.Name]
		for _, consumer := range consumers {
			result.Teams = append(result.Teams, TeamLayout{
				Team:     consumer,
				Position: Position{X: currentX, Y: streamRowY},
				Width:    streamW,
				Height:   streamH,
			})
			streamPositions[consumer.Name] = Position{X: currentX, Y: streamRowY}
			streamWidths[consumer.Name] = streamW
			teamIndex[consumer.Name] = teamIdx
			teamIdx++
			currentX += streamW + HorizontalGap
		}
	}

	// Place unassigned stream teams (those not connected to any platform)
	for _, stream := range streamAlignedTeams {
		if !assignedStreams[stream.Name] {
			result.Teams = append(result.Teams, TeamLayout{
				Team:     stream,
				Position: Position{X: currentX, Y: streamRowY},
				Width:    streamW,
				Height:   streamH,
			})
			streamPositions[stream.Name] = Position{X: currentX, Y: streamRowY}
			streamWidths[stream.Name] = streamW
			teamIndex[stream.Name] = teamIdx
			teamIdx++
			currentX += streamW + HorizontalGap
		}
	}

	streamBottom := streamRowY + streamH

	// Step 2: Position platforms
	// Each platform should span horizontally under all its consumer teams
	// Handle overlapping platforms by stacking them vertically
	platformRowY := streamBottom + 60.0 // Gap for U-shapes
	platformH := TeamHeight

	// Calculate desired position for each platform first
	var platformPlacements []platformPlacement

	for _, platform := range platformTeams {
		consumers := xaasToFrom[platform.Name]

		if len(consumers) == 0 {
			// Platform with no consumers - place it after the last positioned item
			platformPlacements = append(platformPlacements, platformPlacement{
				platform: platform,
				x:        currentX,
				y:        platformRowY,
				w:        TeamWidth,
			})
			currentX += TeamWidth + HorizontalGap
			continue
		}

		// Find the leftmost and rightmost consumer positions
		leftmostX := math.MaxFloat64
		rightmostX := 0.0
		for _, consumer := range consumers {
			if pos, ok := streamPositions[consumer]; ok {
				if pos.X < leftmostX {
					leftmostX = pos.X
				}
				consumerRight := pos.X + streamWidths[consumer]
				if consumerRight > rightmostX {
					rightmostX = consumerRight
				}
			}
		}

		// Platform spans from leftmost to rightmost consumer
		platformX := leftmostX
		platformW := rightmostX - leftmostX
		if platformW < TeamWidth || leftmostX == math.MaxFloat64 {
			platformW = TeamWidth
			if leftmostX != math.MaxFloat64 {
				// Center platform under consumers
				platformX = (leftmostX + rightmostX - platformW) / 2
			} else {
				platformX = currentX
				currentX += TeamWidth + HorizontalGap
			}
		}

		platformPlacements = append(platformPlacements, platformPlacement{
			platform: platform,
			x:        platformX,
			y:        platformRowY,
			w:        platformW,
		})
	}

	// Check for overlapping platforms and adjust Y positions
	for i := range platformPlacements {
		for j := 0; j < i; j++ {
			// Check if platforms i and j overlap horizontally
			pi := &platformPlacements[i]
			pj := &platformPlacements[j]

			// Check horizontal overlap
			if pi.x < pj.x+pj.w && pi.x+pi.w > pj.x {
				// Platforms overlap horizontally - move the later one down
				if pi.y == pj.y {
					pi.y = pj.y + platformH + VerticalGap
				}
			}
		}
	}

	// Extend lower platforms and stream teams when platforms are stacked with shared consumers
	// This allows U-shape connections to route OUTSIDE the upper platform
	extendStackedPlatforms(platformPlacements, xaasToFrom, streamPositions, streamWidths, result, platformH)

	// Now add all platforms to result
	for _, pp := range platformPlacements {
		result.Teams = append(result.Teams, TeamLayout{
			Team:     pp.platform,
			Position: Position{X: pp.x, Y: pp.y},
			Width:    pp.w,
			Height:   platformH,
		})
		teamIndex[pp.platform.Name] = teamIdx
		teamIdx++
	}

	// Build a set of stream teams that have enabling team interactions (facilitating/collaboration)
	// We need to avoid placing subsystems where enabling teams will overlap
	streamsWithEnablingOverlap := make(map[string]bool)
	for _, interaction := range diagram.Interactions {
		if interaction.Mode == model.Facilitating || interaction.Mode == model.Collaboration {
			streamsWithEnablingOverlap[interaction.To] = true
		}
	}

	// Step 3: Position complicated-subsystems
	// Try both above (before stream teams) and below (after platforms) positions
	// Choose the position that results in better fitness
	for _, cs := range complicatedSubsystemTeams {
		consumers := xaasToFrom[cs.Name]
		csW, csH := getTeamDimensions(cs.Type)

		if len(consumers) == 0 {
			// No consumers - place after existing content at platform row
			result.Teams = append(result.Teams, TeamLayout{
				Team:     cs,
				Position: Position{X: currentX, Y: platformRowY},
				Width:    csW,
				Height:   csH,
			})
			teamIndex[cs.Name] = teamIdx
			teamIdx++
			currentX += csW + HorizontalGap
			continue
		}

		// Find position based on consumers
		leftmostX := math.MaxFloat64
		rightmostX := 0.0
		for _, consumer := range consumers {
			if pos, ok := streamPositions[consumer]; ok {
				if pos.X < leftmostX {
					leftmostX = pos.X
				}
				consumerRight := pos.X + streamWidths[consumer]
				if consumerRight > rightmostX {
					rightmostX = consumerRight
				}
			}
		}

		// Center the complicated-subsystem horizontally relative to its consumers
		csX := (leftmostX + rightmostX - csW) / 2
		if leftmostX == math.MaxFloat64 {
			csX = currentX
		}

		// Check if any consumer has an enabling team overlap - if so, offset left to avoid collision
		// The enabling team will be positioned at the right edge of the stream team
		for _, consumer := range consumers {
			if streamsWithEnablingOverlap[consumer] {
				// Offset the subsystem to the left by the enabling team width (~80px)
				// to avoid overlapping with the enabling team that will be placed there
				csX -= 100.0
				break
			}
		}

		// Calculate position ABOVE stream teams
		// Need to ensure there's room above, accounting for Padding
		aboveY := Padding // Start at padding
		abovePos := Position{X: csX, Y: aboveY}

		// Check for overlap above and adjust (move further up if needed, but we'll shift canvas later)
		abovePos = findNonOverlappingPosition(abovePos, csW, csH, result.Teams, true)

		// Calculate position BELOW platforms
		belowY := platformRowY
		// Find the lowest platform that might overlap with this subsystem's X position
		for _, pp := range platformPlacements {
			if csX < pp.x+pp.w+HorizontalGap && csX+csW > pp.x-HorizontalGap {
				bottomOfPlatform := pp.y + platformH
				if bottomOfPlatform+VerticalGap > belowY {
					belowY = bottomOfPlatform + VerticalGap
				}
			}
		}
		belowPos := Position{X: csX, Y: belowY}

		// Check for overlap below and adjust
		belowPos = findNonOverlappingPosition(belowPos, csW, csH, result.Teams, false)

		// Evaluate both positions and choose the better one
		// Create temporary layouts with each position to evaluate fitness
		aboveLayout := TeamLayout{Team: cs, Position: abovePos, Width: csW, Height: csH}
		belowLayout := TeamLayout{Team: cs, Position: belowPos, Width: csW, Height: csH}

		// Calculate fitness scores for each position
		aboveFitness := evaluateSubsystemPosition(aboveLayout, result.Teams, consumers, streamPositions, streamWidths, diagram)
		belowFitness := evaluateSubsystemPosition(belowLayout, result.Teams, consumers, streamPositions, streamWidths, diagram)

		// Choose position with better (lower) fitness score
		var chosenLayout TeamLayout
		if aboveFitness <= belowFitness {
			chosenLayout = aboveLayout
		} else {
			chosenLayout = belowLayout
		}

		result.Teams = append(result.Teams, chosenLayout)
		teamIndex[cs.Name] = teamIdx
		teamIdx++
	}

	// Find max width from all teams so far
	maxWidth := 0.0
	maxHeight := 0.0
	for _, team := range result.Teams {
		rightEdge := team.Position.X + team.Width
		bottomEdge := team.Position.Y + team.Height
		if rightEdge > maxWidth {
			maxWidth = rightEdge
		}
		if bottomEdge > maxHeight {
			maxHeight = bottomEdge
		}
	}

	// Step 4: Layout enabling teams (initially off to the side, then repositioned for overlap)
	for _, team := range enablingTeams {
		w, h := getTeamDimensions(team.Type)
		result.Teams = append(result.Teams, TeamLayout{
			Team:     team,
			Position: Position{X: maxWidth + HorizontalGap, Y: Padding},
			Width:    w,
			Height:   h,
		})
		teamIndex[team.Name] = teamIdx
		teamIdx++
	}

	// Position enabling teams to overlap with their facilitating or collaborating targets
	positionEnablingTeamsForOverlap(result, diagram.Interactions, teamIndex)

	// Ensure all teams have positive coordinates (shift if needed)
	ensurePositiveCoordinates(result)

	// Recalculate max dimensions after all teams are positioned
	maxWidth = 0.0
	maxHeight = 0.0
	for _, team := range result.Teams {
		rightEdge := team.Position.X + team.Width
		bottomEdge := team.Position.Y + team.Height
		if rightEdge > maxWidth {
			maxWidth = rightEdge
		}
		if bottomEdge > maxHeight {
			maxHeight = bottomEdge
		}
	}

	// Calculate final canvas size
	result.Width = maxWidth + Padding
	result.Height = maxHeight + Padding

	// Create connections for interactions
	xaasConnectionsByTarget := make(map[string][]model.Interaction)
	xaasConnectionsBySource := make(map[string][]model.Interaction)
	otherInteractions := []model.Interaction{}

	for _, interaction := range diagram.Interactions {
		if interaction.Mode == model.XAsAService {
			xaasConnectionsByTarget[interaction.To] = append(xaasConnectionsByTarget[interaction.To], interaction)
			xaasConnectionsBySource[interaction.From] = append(xaasConnectionsBySource[interaction.From], interaction)
		} else {
			otherInteractions = append(otherInteractions, interaction)
		}
	}

	// Build map of platform positions for detecting stacked platforms
	platformPositions := make(map[string]TeamLayout)
	for _, team := range result.Teams {
		if team.Team.Type == model.Platform {
			platformPositions[team.Team.Name] = team
		}
	}

	// Build map of which platforms each source connects to
	sourceToAllPlatforms := make(map[string][]string)
	for _, interaction := range diagram.Interactions {
		if interaction.Mode == model.XAsAService {
			for _, team := range result.Teams {
				if team.Team.Name == interaction.To && team.Team.Type == model.Platform {
					sourceToAllPlatforms[interaction.From] = append(sourceToAllPlatforms[interaction.From], interaction.To)
				}
			}
		}
	}

	// Process x-as-a-service connections
	targetConnectionCount := make(map[string]int)
	sourceConnectionCount := make(map[string]int)

	for _, interaction := range diagram.Interactions {
		if interaction.Mode != model.XAsAService {
			continue
		}

		fromIdx, fromOk := teamIndex[interaction.From]
		toIdx, toOk := teamIndex[interaction.To]
		if !fromOk || !toOk {
			continue
		}

		fromTeam := result.Teams[fromIdx]
		toTeam := result.Teams[toIdx]

		targetConns := xaasConnectionsByTarget[interaction.To]
		sourceConns := xaasConnectionsBySource[interaction.From]
		targetIdx := targetConnectionCount[interaction.To]
		sourceIdx := sourceConnectionCount[interaction.From]
		targetConnectionCount[interaction.To]++
		sourceConnectionCount[interaction.From]++

		// Check if this is a connection to a lower platform (stacked platforms case)
		var intermediateplatform *TeamLayout
		if toTeam.Team.Type == model.Platform {
			// Check if this source also connects to another platform that's above this one
			for _, otherPlatformName := range sourceToAllPlatforms[interaction.From] {
				if otherPlatformName == interaction.To {
					continue
				}
				if otherPlatform, ok := platformPositions[otherPlatformName]; ok {
					// Check if otherPlatform is above toTeam (this platform)
					if otherPlatform.Position.Y < toTeam.Position.Y {
						// Check horizontal overlap
						if fromTeam.Position.X < otherPlatform.Position.X+otherPlatform.Width &&
							fromTeam.Position.X+fromTeam.Width > otherPlatform.Position.X {
							intermediateplatform = &otherPlatform
							break
						}
					}
				}
			}
		}

		var fromPos, toPos Position
		if intermediateplatform != nil {
			// Route around the intermediate platform
			fromCenter := fromTeam.Center()
			intermediateCenterX := intermediateplatform.Position.X + intermediateplatform.Width/2

			var connX float64
			if fromCenter.X < intermediateCenterX {
				// Source is on the left - route on the left edge
				connX = intermediateplatform.Position.X - 30
			} else {
				// Source is on the right - route on the right edge
				connX = intermediateplatform.Position.X + intermediateplatform.Width + 30
			}

			fromPos = Position{X: connX, Y: fromTeam.Position.Y + fromTeam.Height}
			toPos = Position{X: connX, Y: toTeam.Position.Y}
		} else {
			fromPos, toPos = calculateVerticalConnectionPoints(fromTeam, toTeam,
				sourceIdx, len(sourceConns), targetIdx, len(targetConns))
		}

		conn := ConnectionLayout{
			From:     fromPos,
			To:       toPos,
			FromTeam: interaction.From,
			ToTeam:   interaction.To,
			Label:    interaction.Mode.String(),
			Mode:     interaction.Mode,
		}

		result.Connections = append(result.Connections, conn)
	}

	// Process other interactions (collaboration, facilitating)
	for _, interaction := range otherInteractions {
		fromIdx, fromOk := teamIndex[interaction.From]
		toIdx, toOk := teamIndex[interaction.To]
		if !fromOk || !toOk {
			continue
		}

		fromTeam := result.Teams[fromIdx]
		toTeam := result.Teams[toIdx]

		fromPos, toPos := calculateConnectionPoints(fromTeam, toTeam)

		conn := ConnectionLayout{
			From:     fromPos,
			To:       toPos,
			FromTeam: interaction.From,
			ToTeam:   interaction.To,
			Label:    interaction.Mode.String(),
			Mode:     interaction.Mode,
		}

		switch interaction.Mode {
		case model.Collaboration:
			conn.IsBidirectional = true
		case model.Facilitating:
			conn.IsDashed = true
		}

		result.Connections = append(result.Connections, conn)
	}

	// Create connections for dependencies
	for _, dep := range diagram.Dependencies {
		fromIdx, fromOk := teamIndex[dep.From]
		toIdx, toOk := teamIndex[dep.To]
		if !fromOk || !toOk {
			continue
		}

		fromTeam := result.Teams[fromIdx]
		toTeam := result.Teams[toIdx]

		fromPos, toPos := calculateConnectionPoints(fromTeam, toTeam)

		result.Connections = append(result.Connections, ConnectionLayout{
			From:     fromPos,
			To:       toPos,
			Label:    dep.Label,
			IsDashed: true,
		})
	}

	// Adjust canvas for connections that extend outside
	adjustCanvasForConnections(result)

	return result
}

// calculateVerticalConnectionPoints calculates connection points for vertical x-as-a-service connections
// Both from and to points have the same X coordinate to ensure vertical U-shapes
func calculateVerticalConnectionPoints(from, to TeamLayout, sourceIdx, sourceTotal, targetIdx, targetTotal int) (Position, Position) {
	fromCenter := from.Center()
	toCenter := to.Center()

	// Determine if connection is downward (from above to below) or upward
	isDownward := toCenter.Y > fromCenter.Y

	// Find the horizontal overlap between from and to teams
	overlapLeft := math.Max(from.Position.X, to.Position.X)
	overlapRight := math.Min(from.Position.X+from.Width, to.Position.X+to.Width)

	var connX float64
	if overlapLeft < overlapRight {
		// Teams overlap horizontally - place connection within overlap
		overlapWidth := overlapRight - overlapLeft
		padding := 20.0

		if targetTotal > 1 {
			// Spread multiple connections across the overlap
			spacing := (overlapWidth - 2*padding) / float64(targetTotal)
			connX = overlapLeft + padding + spacing*float64(targetIdx) + spacing/2
		} else if sourceTotal > 1 {
			// Spread based on source connections
			spacing := (overlapWidth - 2*padding) / float64(sourceTotal)
			connX = overlapLeft + padding + spacing*float64(sourceIdx) + spacing/2
		} else {
			// Single connection - center it
			connX = (overlapLeft + overlapRight) / 2
		}
	} else {
		// No horizontal overlap - use the center of the narrower team
		if from.Width < to.Width {
			connX = fromCenter.X
		} else {
			connX = toCenter.X
		}
	}

	// Clamp X to be within both teams' bounds (with padding)
	minX := math.Max(from.Position.X+20, to.Position.X+20)
	maxX := math.Min(from.Position.X+from.Width-20, to.Position.X+to.Width-20)
	if minX < maxX {
		connX = math.Max(minX, math.Min(connX, maxX))
	}

	var fromPos, toPos Position
	if isDownward {
		fromPos = Position{X: connX, Y: from.Position.Y + from.Height}
		toPos = Position{X: connX, Y: to.Position.Y}
	} else {
		fromPos = Position{X: connX, Y: from.Position.Y}
		toPos = Position{X: connX, Y: to.Position.Y + to.Height}
	}

	return fromPos, toPos
}

// adjustCanvasForConnections adjusts canvas size for connections that extend outside team bounds
func adjustCanvasForConnections(result *DiagramLayout) {
	if len(result.Connections) == 0 {
		return
	}

	minConnX := result.Width
	maxConnX := 0.0
	maxConnY := 0.0

	for _, conn := range result.Connections {
		if conn.From.X < minConnX {
			minConnX = conn.From.X
		}
		if conn.To.X < minConnX {
			minConnX = conn.To.X
		}
		if conn.From.X > maxConnX {
			maxConnX = conn.From.X
		}
		if conn.To.X > maxConnX {
			maxConnX = conn.To.X
		}
		if conn.From.Y > maxConnY {
			maxConnY = conn.From.Y
		}
		if conn.To.Y > maxConnY {
			maxConnY = conn.To.Y
		}
	}

	// If connections extend beyond left edge, shift everything right
	buffer := 40.0 // Buffer for U-shape width
	if minConnX < Padding+buffer {
		shiftAmount := Padding + buffer - minConnX
		for i := range result.Teams {
			result.Teams[i].Position.X += shiftAmount
		}
		for i := range result.Connections {
			result.Connections[i].From.X += shiftAmount
			result.Connections[i].To.X += shiftAmount
		}
		result.Width += shiftAmount
		maxConnX += shiftAmount
	}

	// Expand canvas if needed
	if maxConnX+buffer > result.Width {
		result.Width = maxConnX + buffer + Padding
	}
	if maxConnY+buffer > result.Height {
		result.Height = maxConnY + buffer + Padding
	}
}

// getTeamDimensions returns width and height for a team based on its type
func getTeamDimensions(teamType model.TeamType) (float64, float64) {
	if teamType.IsVertical() {
		return VerticalTeamWidth, VerticalTeamHeight
	}
	if teamType == model.StreamAligned {
		return StreamAlignedWidth, StreamAlignedHeight
	}
	return TeamWidth, TeamHeight
}

// groupTeamsByType groups teams by their type
func groupTeamsByType(teams []model.Team) map[model.TeamType][]model.Team {
	result := make(map[model.TeamType][]model.Team)
	for _, team := range teams {
		result[team.Type] = append(result[team.Type], team)
	}

	// Sort each group by name for consistent ordering
	for teamType := range result {
		sort.Slice(result[teamType], func(i, j int) bool {
			return result[teamType][i].Name < result[teamType][j].Name
		})
	}

	return result
}


// calculateSpreadConnectionPointsWithAvoidance calculates connection points that avoid intermediate teams
func calculateSpreadConnectionPointsWithAvoidance(from, to TeamLayout, sourceIdx, sourceTotal, targetIdx, targetTotal int, allTeams []TeamLayout) (Position, Position) {
	// For x-as-a-service, we want vertical U-shapes
	// CRITICAL: For vertical U-shapes, From.X must equal To.X (or the renderer draws horizontal shapes)

	fromCenter := from.Center()
	toCenter := to.Center()
	dy := toCenter.Y - fromCenter.Y

	// For horizontal connections (teams side by side), use standard spread
	if math.Abs(dy) < 20 {
		return calculateSpreadConnectionPoints(from, to, sourceIdx, sourceTotal, targetIdx, targetTotal)
	}

	// Find teams that are vertically between source and target
	minY := math.Min(from.Position.Y+from.Height, to.Position.Y)
	maxY := math.Max(from.Position.Y+from.Height, to.Position.Y)

	var intermediateTeams []TeamLayout
	for _, team := range allTeams {
		if team.Team.Name == from.Team.Name || team.Team.Name == to.Team.Name {
			continue
		}
		// Check vertical overlap
		if team.Position.Y+team.Height > minY && team.Position.Y < maxY {
			intermediateTeams = append(intermediateTeams, team)
		}
	}

	// Calculate horizontal overlap between source and target teams
	overlapLeft := math.Max(from.Position.X, to.Position.X)
	overlapRight := math.Min(from.Position.X+from.Width, to.Position.X+to.Width)
	hasOverlap := overlapLeft < overlapRight

	// If no intermediate teams and teams overlap horizontally, use standard spread
	if len(intermediateTeams) == 0 && hasOverlap {
		return calculateSpreadConnectionPoints(from, to, sourceIdx, sourceTotal, targetIdx, targetTotal)
	}

	// Need to find a clear vertical path
	// The U-shape has visual width of ~40px, so we need clearance
	uShapeHalfWidth := 25.0

	// Find the leftmost X coordinate that:
	// 1. Is clear of all intermediate teams
	// 2. Is within the horizontal bounds of BOTH source and target (for proper vertical U-shape)

	// Find the overlapping X range between source and target
	// If no overlap, we'll need to route outside
	if !hasOverlap {
		// No horizontal overlap - route to the left of everything
		leftmostX := math.Min(from.Position.X, to.Position.X)
		for _, team := range allTeams {
			if team.Position.X < leftmostX {
				leftmostX = team.Position.X
			}
		}
		routeX := leftmostX - 40 - 30*float64(sourceIdx)
		if routeX < Padding {
			routeX = Padding
		}

		// Both From and To use same X for vertical U-shape
		if dy > 0 {
			return Position{X: routeX, Y: from.Position.Y + from.Height},
				Position{X: routeX, Y: to.Position.Y}
		}
		return Position{X: routeX, Y: from.Position.Y},
			Position{X: routeX, Y: to.Position.Y + to.Height}
	}

	// Teams overlap horizontally - find a clear X within the overlap
	// Spread connections within the overlap region
	spreadWidth := overlapRight - overlapLeft - 2*uShapeHalfWidth
	if spreadWidth < 0 {
		spreadWidth = 0
	}

	var connX float64
	if targetTotal > 1 && spreadWidth > 0 {
		// Spread across the overlap width
		connX = overlapLeft + uShapeHalfWidth + spreadWidth*float64(targetIdx)/float64(targetTotal-1)
	} else {
		// Center in overlap
		connX = (overlapLeft + overlapRight) / 2
	}

	// Check if this X is blocked by intermediate teams
	blocked := false
	for _, team := range intermediateTeams {
		if connX > team.Position.X-uShapeHalfWidth && connX < team.Position.X+team.Width+uShapeHalfWidth {
			blocked = true
			break
		}
	}

	if blocked {
		// Route to the left of all teams
		leftmostX := from.Position.X
		for _, team := range allTeams {
			if team.Position.X < leftmostX {
				leftmostX = team.Position.X
			}
		}
		connX = leftmostX - 40 - 30*float64(sourceIdx)
		if connX < Padding {
			connX = Padding
		}
	}

	// IMPORTANT: Both From and To must have same X for vertical U-shape
	if dy > 0 {
		return Position{X: connX, Y: from.Position.Y + from.Height},
			Position{X: connX, Y: to.Position.Y}
	}
	return Position{X: connX, Y: from.Position.Y},
		Position{X: connX, Y: to.Position.Y + to.Height}
}

// calculateSpreadConnectionPoints calculates connection points with horizontal spreading
// for x-as-a-service connections to avoid overlapping U-shapes
func calculateSpreadConnectionPoints(from, to TeamLayout, sourceIdx, sourceTotal, targetIdx, targetTotal int) (Position, Position) {
	fromCenter := from.Center()
	toCenter := to.Center()

	dx := toCenter.X - fromCenter.X
	dy := toCenter.Y - fromCenter.Y

	var fromPos, toPos Position

	// Determine connection direction
	if math.Abs(dx) > math.Abs(dy)*1.2 {
		// Horizontal connection - spread vertically on each team
		if dx > 0 {
			fromPos = Position{X: from.Position.X + from.Width, Y: fromCenter.Y}
			toPos = Position{X: to.Position.X, Y: toCenter.Y}
		} else {
			fromPos = Position{X: from.Position.X, Y: fromCenter.Y}
			toPos = Position{X: to.Position.X + to.Width, Y: toCenter.Y}
		}
	} else {
		// Vertical connection - spread horizontally on each team
		uShapeWidth := 40.0 // Approximate width of a U-shape connector
		padding := 20.0     // Padding from team edges

		// Calculate spread offset for source team (where this connection exits)
		sourceSpread := 0.0
		if sourceTotal > 1 {
			availableSourceWidth := from.Width - 2*padding - uShapeWidth
			if availableSourceWidth > 0 {
				sourceSpread = availableSourceWidth * float64(sourceIdx) / float64(sourceTotal-1)
			}
		}
		sourceX := from.Position.X + padding + uShapeWidth/2 + sourceSpread

		// Calculate spread offset for target team (where this connection enters)
		targetSpread := 0.0
		if targetTotal > 1 {
			availableTargetWidth := to.Width - 2*padding - uShapeWidth
			if availableTargetWidth > 0 {
				targetSpread = availableTargetWidth * float64(targetIdx) / float64(targetTotal-1)
			}
		}
		targetX := to.Position.X + padding + uShapeWidth/2 + targetSpread

		// For single connections, center them
		if sourceTotal == 1 {
			sourceX = fromCenter.X
		}
		if targetTotal == 1 {
			targetX = toCenter.X
		}

		// Clamp to team bounds
		sourceX = math.Max(from.Position.X+padding, math.Min(sourceX, from.Position.X+from.Width-padding))
		targetX = math.Max(to.Position.X+padding, math.Min(targetX, to.Position.X+to.Width-padding))

		if dy > 0 {
			// To is below From
			fromPos = Position{X: sourceX, Y: from.Position.Y + from.Height}
			toPos = Position{X: targetX, Y: to.Position.Y}
		} else {
			// To is above From
			fromPos = Position{X: sourceX, Y: from.Position.Y}
			toPos = Position{X: targetX, Y: to.Position.Y + to.Height}
		}
	}

	return fromPos, toPos
}

// calculateConnectionPoints finds the best edge points to connect two teams
func calculateConnectionPoints(from, to TeamLayout) (Position, Position) {
	fromCenter := from.Center()
	toCenter := to.Center()

	// Calculate angle between centers
	dx := toCenter.X - fromCenter.X
	dy := toCenter.Y - fromCenter.Y

	var fromPos, toPos Position

	// Determine which edges to connect based on relative positions
	if math.Abs(dx) > math.Abs(dy)*1.2 {
		// Horizontal connection (with some bias towards horizontal)
		if dx > 0 {
			// To is to the right of From
			fromPos = Position{X: from.Position.X + from.Width, Y: fromCenter.Y}
			toPos = Position{X: to.Position.X, Y: toCenter.Y}
		} else {
			// To is to the left of From
			fromPos = Position{X: from.Position.X, Y: fromCenter.Y}
			toPos = Position{X: to.Position.X + to.Width, Y: toCenter.Y}
		}
	} else {
		// Vertical connection - use the same X for both points to ensure vertical alignment
		// Find the X coordinate where both teams overlap, or use the narrower team's center
		alignX := findAlignmentX(from, to)

		if dy > 0 {
			// To is below From
			fromPos = Position{X: alignX, Y: from.Position.Y + from.Height}
			toPos = Position{X: alignX, Y: to.Position.Y}
		} else {
			// To is above From
			fromPos = Position{X: alignX, Y: from.Position.Y}
			toPos = Position{X: alignX, Y: to.Position.Y + to.Height}
		}
	}

	return fromPos, toPos
}

// findAlignmentX finds the X coordinate for vertical alignment between two teams
func findAlignmentX(from, to TeamLayout) float64 {
	// Find the horizontal overlap region
	overlapLeft := math.Max(from.Position.X, to.Position.X)
	overlapRight := math.Min(from.Position.X+from.Width, to.Position.X+to.Width)

	// If teams overlap horizontally, use the center of the overlap
	if overlapLeft < overlapRight {
		return (overlapLeft + overlapRight) / 2
	}

	// If no overlap, use the center of the narrower team
	if from.Width < to.Width {
		return from.Center().X
	}
	return to.Center().X
}

// positionEnablingTeamsForOverlap moves enabling teams to overlap with their facilitating or collaborating targets
func positionEnablingTeamsForOverlap(layout *DiagramLayout, interactions []model.Interaction, teamIndex map[string]int) {
	for _, interaction := range interactions {
		if interaction.Mode != model.Facilitating && interaction.Mode != model.Collaboration {
			continue
		}

		fromIdx, fromOk := teamIndex[interaction.From]
		toIdx, toOk := teamIndex[interaction.To]
		if !fromOk || !toOk {
			continue
		}

		fromTeam := &layout.Teams[fromIdx]
		toTeam := &layout.Teams[toIdx]

		// Check if the "from" team is an enabling team
		if fromTeam.Team.Type != model.Enabling {
			continue
		}

		// Position the enabling team vertically (thin and tall) at bottom-right corner for elbow shape
		overlapAmount := 40.0 // How much the teams overlap horizontally

		// Swap dimensions to make the enabling team thin and tall
		verticalWidth := fromTeam.Height   // Use original height as new width (thin)
		verticalHeight := fromTeam.Width   // Use original width as new height (tall)

		// Get the original (unextended) width for positioning
		// Stream teams may have been extended for connection routing, but enabling teams
		// should overlap with the original visual area
		originalWidth := StreamAlignedWidth
		if toTeam.Team.Type == model.StreamAligned {
			// Use the smaller of actual width or original width
			// This handles extended teams
			if toTeam.Width > originalWidth {
				// Team was extended - position at original right edge
				// The extension is only for routing, not visual overlap
			} else {
				originalWidth = toTeam.Width
			}
		} else {
			originalWidth = toTeam.Width
		}

		// Position at bottom-right corner of the ORIGINAL target team area (elbow shape)
		rightX := toTeam.Position.X + originalWidth - overlapAmount
		// Align bottom of enabling team with bottom of target team
		rightY := toTeam.Position.Y + toTeam.Height - verticalHeight

		fromTeam.Position.X = rightX
		fromTeam.Position.Y = rightY
		fromTeam.Width = verticalWidth
		fromTeam.Height = verticalHeight

		// Update canvas width if needed
		rightEdge := fromTeam.Position.X + fromTeam.Width + Padding
		if rightEdge > layout.Width {
			layout.Width = rightEdge
		}
	}
}

// extendStackedPlatforms extends lower platforms and their consumer stream teams
// when platforms are stacked vertically and share consumers. This allows U-shape
// connections to route OUTSIDE the upper platform instead of passing through it.
func extendStackedPlatforms(platformPlacements []platformPlacement, xaasToFrom map[string][]string, streamPositions map[string]Position, streamWidths map[string]float64, result *DiagramLayout, platformH float64) {

	// Find stacked platform pairs (one below another with horizontal overlap)
	for i := range platformPlacements {
		for j := range platformPlacements {
			if i == j {
				continue
			}
			upper := &platformPlacements[i]
			lower := &platformPlacements[j]

			// Check if lower is actually below upper
			if lower.y <= upper.y {
				continue
			}

			// Check horizontal overlap
			if lower.x >= upper.x+upper.w || lower.x+lower.w <= upper.x {
				continue // No overlap
			}

			// Found stacked platforms - find shared consumers
			upperConsumers := make(map[string]bool)
			for _, c := range xaasToFrom[upper.platform.Name] {
				upperConsumers[c] = true
			}

			var sharedConsumers []string
			for _, c := range xaasToFrom[lower.platform.Name] {
				if upperConsumers[c] {
					sharedConsumers = append(sharedConsumers, c)
				}
			}

			if len(sharedConsumers) == 0 {
				continue // No shared consumers, no need to extend
			}

			// Categorize shared consumers by their position relative to upper platform
			var leftConsumers, rightConsumers []string
			upperCenterX := upper.x + upper.w/2

			for _, consumerName := range sharedConsumers {
				if pos, ok := streamPositions[consumerName]; ok {
					consumerCenterX := pos.X + streamWidths[consumerName]/2
					if consumerCenterX < upperCenterX {
						leftConsumers = append(leftConsumers, consumerName)
					} else {
						rightConsumers = append(rightConsumers, consumerName)
					}
				}
			}

			// Extension amount per side
			extensionPerConn := 50.0

			// Extend left side if there are left consumers
			if len(leftConsumers) > 0 {
				leftExtension := float64(len(leftConsumers)) * extensionPerConn
				if leftExtension < 60 {
					leftExtension = 60
				}

				// Extend lower platform to the left
				lower.x -= leftExtension
				lower.w += leftExtension

				// Extend the left consumer stream teams to the left
				for _, consumerName := range leftConsumers {
					for k := range result.Teams {
						if result.Teams[k].Team.Name == consumerName {
							result.Teams[k].Position.X -= leftExtension
							result.Teams[k].Width += leftExtension
							if pos, ok := streamPositions[consumerName]; ok {
								streamPositions[consumerName] = Position{X: pos.X - leftExtension, Y: pos.Y}
								streamWidths[consumerName] += leftExtension
							}
							break
						}
					}
				}
			}

			// Extend right side if there are right consumers
			if len(rightConsumers) > 0 {
				rightExtension := float64(len(rightConsumers)) * extensionPerConn
				if rightExtension < 60 {
					rightExtension = 60
				}

				// Extend lower platform to the right
				lower.w += rightExtension

				// Extend the right consumer stream teams to the right
				for _, consumerName := range rightConsumers {
					for k := range result.Teams {
						if result.Teams[k].Team.Name == consumerName {
							result.Teams[k].Width += rightExtension
							streamWidths[consumerName] += rightExtension
							break
						}
					}
				}
			}
		}
	}
}

// findNonOverlappingPosition finds a position that doesn't overlap with existing teams
// moveUp determines direction: true = move upward to avoid overlap, false = move downward
func findNonOverlappingPosition(pos Position, width, height float64, existingTeams []TeamLayout, moveUp bool) Position {
	result := pos
	maxIterations := 10

	for i := 0; i < maxIterations; i++ {
		hasOverlap := false
		for _, team := range existingTeams {
			// Check for overlap
			if result.X < team.Position.X+team.Width+HorizontalGap &&
				result.X+width > team.Position.X-HorizontalGap &&
				result.Y < team.Position.Y+team.Height+VerticalGap &&
				result.Y+height > team.Position.Y-VerticalGap {
				hasOverlap = true
				if moveUp {
					result.Y = team.Position.Y - height - VerticalGap
				} else {
					result.Y = team.Position.Y + team.Height + VerticalGap
				}
				break
			}
		}
		if !hasOverlap {
			break
		}
	}

	return result
}

// evaluateSubsystemPosition evaluates the fitness of a subsystem position
// Lower score is better. Primarily optimizes for shorter connection lengths.
func evaluateSubsystemPosition(subsystem TeamLayout, existingTeams []TeamLayout, consumers []string, streamPositions map[string]Position, streamWidths map[string]float64, diagram *model.Diagram) float64 {
	score := 0.0

	// Primary factor: total connection length to consumers
	// For "above" placement: connection goes directly from subsystem to stream team (short)
	// For "below" placement: connection may need to route around platforms (longer)
	subsystemCenter := subsystem.Center()
	subsystemBottom := subsystem.Position.Y + subsystem.Height

	for _, consumer := range consumers {
		if pos, ok := streamPositions[consumer]; ok {
			consumerCenterX := pos.X + streamWidths[consumer]/2
			consumerTop := pos.Y
			consumerBottom := pos.Y + StreamAlignedHeight

			// Calculate vertical distance
			var verticalDist float64
			if subsystemBottom <= consumerTop {
				// Subsystem is above consumer - direct connection
				verticalDist = consumerTop - subsystemBottom
			} else if subsystem.Position.Y >= consumerBottom {
				// Subsystem is below consumer - need to check for intermediate teams
				verticalDist = subsystem.Position.Y - consumerBottom

				// Check if there are platforms between consumer and subsystem
				// If so, the connection has to route around them, adding length
				for _, team := range existingTeams {
					if team.Team.Type == model.Platform {
						// Check if platform is vertically between consumer and subsystem
						if team.Position.Y > consumerBottom && team.Position.Y < subsystem.Position.Y {
							// Check horizontal overlap
							if subsystemCenter.X > team.Position.X-20 && subsystemCenter.X < team.Position.X+team.Width+20 {
								// Connection must route through/around this platform
								// Add the platform height as additional routing distance
								verticalDist += team.Height
							}
						}
					}
				}
			} else {
				// Overlapping - this shouldn't happen for valid layouts
				verticalDist = 0
			}

			// Horizontal distance
			dx := math.Abs(subsystemCenter.X - consumerCenterX)

			// Total connection length
			connectionLength := dx + verticalDist
			score += connectionLength * 2.0
		}
	}

	// Secondary factor: prefer not expanding canvas height too much
	canvasExpansion := 0.0
	if subsystem.Position.Y < Padding {
		// Would need to shift everything down
		canvasExpansion = Padding - subsystem.Position.Y
	}
	score += canvasExpansion * 0.3

	return score
}

// ensurePositiveCoordinates shifts all teams if any have negative coordinates or are too close to edge
func ensurePositiveCoordinates(layout *DiagramLayout) {
	minX := math.MaxFloat64
	minY := math.MaxFloat64
	for _, team := range layout.Teams {
		if team.Position.X < minX {
			minX = team.Position.X
		}
		if team.Position.Y < minY {
			minY = team.Position.Y
		}
	}

	// Only shift if any team position is less than padding
	if minX < Padding || minY < Padding {
		shiftX := 0.0
		shiftY := 0.0
		if minX < Padding {
			shiftX = Padding - minX
		}
		if minY < Padding {
			shiftY = Padding - minY
		}
		for i := range layout.Teams {
			layout.Teams[i].Position.X += shiftX
			layout.Teams[i].Position.Y += shiftY
		}
	}
}

// expandStreamAlignedTeams expands stream-aligned teams horizontally to fill available space
// and updates platform teams to span the expanded stream-aligned teams
func expandStreamAlignedTeams(layout *DiagramLayout) {
	// Find the maximum right edge of all non-stream-aligned teams (our expansion target)
	maxNonStreamRightEdge := 0.0
	hasNonStreamTeams := false
	for _, team := range layout.Teams {
		if team.Team.Type != model.StreamAligned {
			rightEdge := team.Position.X + team.Width
			if rightEdge > maxNonStreamRightEdge {
				maxNonStreamRightEdge = rightEdge
			}
			hasNonStreamTeams = true
		}
	}

	// Only expand if there are non-stream-aligned teams to fill towards
	if !hasNonStreamTeams {
		return
	}

	// For each stream-aligned team, expand to fill available space
	for i := range layout.Teams {
		team := &layout.Teams[i]
		if team.Team.Type != model.StreamAligned {
			continue
		}

		// Find the closest obstacle to the right of this team
		minObstacleX := maxNonStreamRightEdge // Default: extend to rightmost non-stream team

		for j := range layout.Teams {
			if i == j {
				continue
			}
			other := &layout.Teams[j]

			// Check if other team is horizontally reachable (overlaps vertically)
			teamTop := team.Position.Y
			teamBottom := team.Position.Y + team.Height
			otherTop := other.Position.Y
			otherBottom := other.Position.Y + other.Height

			// Check for vertical overlap
			if teamBottom <= otherTop || teamTop >= otherBottom {
				continue // No vertical overlap, can't collide horizontally
			}

			// Other team overlaps vertically - check if it's to the right
			if other.Position.X > team.Position.X+team.Width-1 {
				// Other team is to the right, find how close it is
				obstacleX := other.Position.X - HorizontalGap
				if obstacleX < minObstacleX {
					minObstacleX = obstacleX
				}
			}
		}

		// Expand team width to reach the obstacle (minus gap)
		newWidth := minObstacleX - team.Position.X
		if newWidth > team.Width {
			team.Width = newWidth
		}
	}

}
