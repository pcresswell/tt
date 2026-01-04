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
	HorizontalGap          = 60.0
	VerticalGap            = 50.0
	Padding                = 50.0
	RowGap                 = 20.0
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

	// Position teams in rows:
	// Row 1: Stream-aligned teams
	// Row 2: Platform + ComplicatedSubsystem (combined)
	// Row 3: Enabling teams
	currentY := Padding
	maxRowWidth := 0.0
	teamIdx := 0

	// Helper to layout a row of teams
	layoutRow := func(teams []model.Team) float64 {
		if len(teams) == 0 {
			return 0
		}

		// Calculate row width
		rowWidth := 0.0
		for i, team := range teams {
			w, _ := getTeamDimensions(team.Type)
			rowWidth += w
			if i < len(teams)-1 {
				rowWidth += HorizontalGap
			}
		}
		if rowWidth > maxRowWidth {
			maxRowWidth = rowWidth
		}

		// Position teams
		currentX := Padding
		rowMaxHeight := 0.0
		for _, team := range teams {
			w, h := getTeamDimensions(team.Type)
			result.Teams = append(result.Teams, TeamLayout{
				Team:     team,
				Position: Position{X: currentX, Y: currentY},
				Width:    w,
				Height:   h,
			})
			teamIndex[team.Name] = teamIdx
			teamIdx++
			currentX += w + HorizontalGap
			if h > rowMaxHeight {
				rowMaxHeight = h
			}
		}
		return rowMaxHeight
	}

	// Row 1: Stream-aligned
	if h := layoutRow(teamsByType[model.StreamAligned]); h > 0 {
		currentY += h + VerticalGap
	}

	// Row 2: Platform + ComplicatedSubsystem combined
	row2Teams := append(teamsByType[model.Platform], teamsByType[model.ComplicatedSubsystem]...)
	if h := layoutRow(row2Teams); h > 0 {
		currentY += h + VerticalGap
	}

	// Row 3: Enabling
	if h := layoutRow(teamsByType[model.Enabling]); h > 0 {
		currentY += h + VerticalGap
	}

	// Adjust currentY to remove last gap
	currentY -= VerticalGap

	// Calculate final canvas size
	result.Width = maxRowWidth + Padding*2
	result.Height = currentY + Padding

	// Center rows that are narrower than the widest row
	centerRows(result, maxRowWidth)

	// Position enabling teams to overlap with their facilitating or collaborating targets
	positionEnablingTeamsForOverlap(result, diagram.Interactions, teamIndex)

	// Create connections for interactions
	for _, interaction := range diagram.Interactions {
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

		// Set visual properties based on interaction mode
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

	return result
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

// centerRows centers each row horizontally based on the max width
func centerRows(layout *DiagramLayout, maxWidth float64) {
	// Group teams by Y position (row)
	rowsByY := make(map[float64][]int)
	for i, team := range layout.Teams {
		rowsByY[team.Position.Y] = append(rowsByY[team.Position.Y], i)
	}

	for y, indices := range rowsByY {
		if len(indices) == 0 {
			continue
		}

		// Find min and max X in this row (using actual team widths)
		minX := layout.Teams[indices[0]].Position.X
		maxX := layout.Teams[indices[0]].Position.X + layout.Teams[indices[0]].Width

		for _, idx := range indices {
			if layout.Teams[idx].Position.X < minX {
				minX = layout.Teams[idx].Position.X
			}
			rightEdge := layout.Teams[idx].Position.X + layout.Teams[idx].Width
			if rightEdge > maxX {
				maxX = rightEdge
			}
		}

		rowWidth := maxX - minX
		offset := (maxWidth - rowWidth) / 2

		// Apply offset to center the row
		for _, idx := range indices {
			layout.Teams[idx].Position.X += offset
		}

		_ = y // suppress unused warning
	}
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

		// Position the enabling team to overlap with the target team
		// Place it so it overlaps on the right side of the target team
		overlapAmount := 50.0 // How much the teams overlap

		// Position enabling team to the right of target, overlapping
		fromTeam.Position.X = toTeam.Position.X + toTeam.Width - overlapAmount
		fromTeam.Position.Y = toTeam.Position.Y + (toTeam.Height-fromTeam.Height)/2

		// Update canvas width if needed
		rightEdge := fromTeam.Position.X + fromTeam.Width + Padding
		if rightEdge > layout.Width {
			layout.Width = rightEdge
		}
	}
}
