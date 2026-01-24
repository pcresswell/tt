package render

import (
	"image"
	"image/color"
	"math"

	"github.com/fogleman/gg"

	"topo/internal/layout"
	"topo/internal/model"
)

const (
	// Team rendering
	cornerRadius = 12.0
	borderWidth  = 12.0

	// Text rendering
	fontSize      = 13.0
	labelFontSize = 11.0
	textPadding   = 20.0 // Padding from team edge to text
	labelPadding  = 4.0  // Padding around dependency labels

	// Interaction shapes
	interactionSize   = 55.0
	dashLength        = 8.0
	dashGap           = 5.0
	uShapeLineWidth   = 18.0
	uShapeGap         = 10.0 // Gap between the two U-shapes
	uShapeCornerRad   = 6.0  // Rounded corner radius for U-shapes
	dotRadius         = 2.0  // Facilitating dots
	dotSpacing        = 8.0
	dotPaddingX       = 3.0
	dotPaddingY       = 5.0
	hatchSpacing      = 8.0 // Collaboration cross-hatch
	hatchLineWidth    = 4.0
	arrowSize         = 8.0 // Dependency arrow head
	dependencyLineWid = 2.0

	// Rendering
	renderScale = 4.0 // Render at 4x resolution for crisp output

	// Font path - platform specific, macOS default
	defaultFontPath = "/System/Library/Fonts/Supplemental/Verdana.ttf"
)

// Renderer renders diagram layouts to images
type Renderer struct {
	layout *layout.DiagramLayout
	ctx    *gg.Context
}

// New creates a new renderer
func New(l *layout.DiagramLayout) *Renderer {
	return &Renderer{layout: l}
}

// Render renders the diagram to an image
func (r *Renderer) Render() (image.Image, error) {
	width := int(r.layout.Width * renderScale)
	height := int(r.layout.Height * renderScale)

	r.ctx = gg.NewContext(width, height)

	// Scale up for higher resolution rendering
	r.ctx.Scale(renderScale, renderScale)

	// Fill background with white
	r.ctx.SetColor(color.White)
	r.ctx.Clear()

	// Draw teams
	for _, team := range r.layout.Teams {
		r.drawTeam(team)
	}

	// Draw interaction shapes between teams
	for _, conn := range r.layout.Connections {
		r.drawInteractionShape(conn)
	}

	return r.ctx.Image(), nil
}

func (r *Renderer) drawTeam(team layout.TeamLayout) {
	x := team.Position.X
	y := team.Position.Y
	w := team.Width
	h := team.Height

	fillColor := team.Team.Type.Color()
	borderColor := team.Team.Type.BorderColor()

	// Draw shape based on team type
	if team.Team.Type.IsOctagon() {
		r.drawOctagon(x, y, w, h, fillColor, borderColor)
	} else {
		r.drawRoundedRectTeam(x, y, w, h, fillColor, borderColor)
	}

	// Draw team name
	r.ctx.SetColor(color.RGBA{R: 40, G: 40, B: 40, A: 255})
	if err := r.ctx.LoadFontFace(defaultFontPath, fontSize); err != nil {
		// Continue without custom font
	}

	name := team.Team.Name
	textWidth, _ := r.ctx.MeasureString(name)

	maxWidth := w - textPadding
	if team.Team.Type.IsVertical() {
		maxWidth = w - textPadding/2
	}

	// Calculate label center, adjusting for overlaps
	labelX, labelY := r.calculateLabelPosition(team)

	if textWidth > maxWidth {
		r.drawWrappedText(name, labelX, labelY, maxWidth)
	} else {
		r.ctx.DrawStringAnchored(name, labelX, labelY, 0.5, 0.5)
	}
}

// calculateLabelPosition finds the center of the visible (non-overlapped) area
func (r *Renderer) calculateLabelPosition(team layout.TeamLayout) (float64, float64) {
	x := team.Position.X
	y := team.Position.Y
	w := team.Width
	h := team.Height

	// Default center
	labelX := x + w/2
	labelY := y + h/2

	// Check for overlaps with other teams
	for i := range r.layout.Teams {
		other := &r.layout.Teams[i]
		if other.Team.Name == team.Team.Name {
			continue
		}

		// Check if they overlap
		if !teamsOverlap(&team, other) {
			continue
		}

		// Calculate where the other team visually starts/ends
		otherLeft := other.Position.X
		otherRight := other.Position.X + other.Width
		otherTop := other.Position.Y
		otherBottom := other.Position.Y + other.Height

		// Account for visual edges (border/corner on outer edge, overlap pattern on inner edge)
		edgePadding := borderWidth + 2.0

		// For vertical teams (height > width, like enabling teams), adjust Y position to avoid overlap area
		// Keep label horizontally centered in the team (don't adjust X)
		isVertical := h > w
		if isVertical {
			// Determine which side has more visible space vertically
			topSpace := otherTop - y
			bottomSpace := (y + h) - otherBottom

			if topSpace > bottomSpace && topSpace > 0 {
				// More visible space at top - position label in upper third of non-overlapped area
				visibleTop := y + edgePadding
				visibleBottom := otherTop
				// Position at 1/3 from top rather than center for better visual balance
				labelY = visibleTop + (visibleBottom-visibleTop)/3
			} else if bottomSpace > 0 {
				// More visible space at bottom - position label in lower third of non-overlapped area
				visibleTop := otherBottom
				visibleBottom := (y + h) - edgePadding
				// Position at 2/3 from top (1/3 from bottom) for better visual balance
				labelY = visibleTop + (visibleBottom-visibleTop)*2/3
			}
			// For vertical teams, keep X centered in the team width (skip horizontal adjustment)
			continue
		}

		// Determine which side of our team has more visible space horizontally
		leftSpace := otherLeft - x
		rightSpace := (x + w) - otherRight

		if leftSpace > rightSpace && leftSpace > 0 {
			// More visible space on the left - center between outer edge and overlap edge
			visibleLeft := x + edgePadding
			visibleRight := otherLeft - edgePadding
			labelX = (visibleLeft + visibleRight) / 2
		} else if rightSpace > 0 {
			// More visible space on the right - center between overlap edge and outer edge
			visibleLeft := otherRight + edgePadding
			visibleRight := (x + w) - edgePadding
			labelX = (visibleLeft + visibleRight) / 2
		}
	}

	return labelX, labelY
}

// overlapInfo holds information about the overlap between two teams
type overlapInfo struct {
	left, right, top, bottom float64 // intersection rectangle bounds
	width, height            float64 // intersection dimensions
	roundTL, roundTR         bool    // corner rounding flags
	roundBR, roundBL         bool
}

// findEnablingTeamOverlap finds the enabling team in a connection and calculates overlap info
// Returns nil if no enabling team is involved or teams don't overlap
func (r *Renderer) findEnablingTeamOverlap(conn layout.ConnectionLayout) (*layout.TeamLayout, *layout.TeamLayout, *overlapInfo) {
	// Find the teams involved in this connection
	var fromTeam, toTeam *layout.TeamLayout
	for i := range r.layout.Teams {
		team := &r.layout.Teams[i]
		if team.Team.Name == conn.FromTeam {
			fromTeam = team
		}
		if team.Team.Name == conn.ToTeam {
			toTeam = team
		}
	}

	if fromTeam == nil || toTeam == nil {
		return nil, nil, nil
	}

	// Identify enabling and target teams
	var enablingTeam, targetTeam *layout.TeamLayout
	if fromTeam.Team.Type == model.Enabling {
		enablingTeam = fromTeam
		targetTeam = toTeam
	} else if toTeam.Team.Type == model.Enabling {
		enablingTeam = toTeam
		targetTeam = fromTeam
	} else {
		return nil, nil, nil
	}

	// Check if teams overlap
	if !teamsOverlap(enablingTeam, targetTeam) {
		return nil, nil, nil
	}

	// Calculate the intersection rectangle
	info := &overlapInfo{
		left:   math.Max(enablingTeam.Position.X, targetTeam.Position.X),
		right:  math.Min(enablingTeam.Position.X+enablingTeam.Width, targetTeam.Position.X+targetTeam.Width),
		top:    math.Max(enablingTeam.Position.Y, targetTeam.Position.Y),
		bottom: math.Min(enablingTeam.Position.Y+enablingTeam.Height, targetTeam.Position.Y+targetTeam.Height),
	}

	// Check if there's actually an intersection
	if info.left >= info.right || info.top >= info.bottom {
		return nil, nil, nil
	}

	info.width = info.right - info.left
	info.height = info.bottom - info.top

	// Calculate corner rounding flags
	enablingLeft := enablingTeam.Position.X
	enablingRight := enablingTeam.Position.X + enablingTeam.Width
	enablingTop := enablingTeam.Position.Y
	enablingBottom := enablingTeam.Position.Y + enablingTeam.Height

	targetLeft := targetTeam.Position.X
	targetRight := targetTeam.Position.X + targetTeam.Width
	targetTop := targetTeam.Position.Y
	targetBottom := targetTeam.Position.Y + targetTeam.Height

	// Round a corner if it's on the outer edge of either team
	info.roundTL = (info.left == enablingLeft && info.top == enablingTop) ||
		(info.left == targetLeft && info.top == targetTop)
	info.roundTR = (info.right == enablingRight && info.top == enablingTop) ||
		(info.right == targetRight && info.top == targetTop)
	info.roundBR = (info.right == enablingRight && info.bottom == enablingBottom) ||
		(info.right == targetRight && info.bottom == targetBottom)
	info.roundBL = (info.left == enablingLeft && info.bottom == enablingBottom) ||
		(info.left == targetLeft && info.bottom == targetBottom)

	return enablingTeam, targetTeam, info
}

// drawOverlapBorder draws the border around an overlap region
func (r *Renderer) drawOverlapBorder(info *overlapInfo) {
	r.ctx.ResetClip()
	borderColor := model.Enabling.BorderColor()
	r.ctx.SetColor(borderColor)
	r.ctx.SetLineWidth(borderWidth)
	r.drawSelectiveRoundedRect(info.left, info.top, info.width, info.height, cornerRadius, info.roundTL, info.roundTR, info.roundBR, info.roundBL)
	r.ctx.Stroke()
}

// teamsOverlap checks if two team rectangles overlap
func teamsOverlap(a, b *layout.TeamLayout) bool {
	aLeft := a.Position.X
	aRight := a.Position.X + a.Width
	aTop := a.Position.Y
	aBottom := a.Position.Y + a.Height

	bLeft := b.Position.X
	bRight := b.Position.X + b.Width
	bTop := b.Position.Y
	bBottom := b.Position.Y + b.Height

	return aLeft < bRight && aRight > bLeft && aTop < bBottom && aBottom > bTop
}

func (r *Renderer) drawRoundedRectTeam(x, y, w, h float64, fill, border color.RGBA) {
	// Fill
	r.ctx.SetColor(fill)
	r.drawRoundedRect(x, y, w, h, cornerRadius)
	r.ctx.Fill()

	// Border
	r.ctx.SetColor(border)
	r.ctx.SetLineWidth(borderWidth)
	r.drawRoundedRect(x, y, w, h, cornerRadius)
	r.ctx.Stroke()
}

func (r *Renderer) drawOctagon(x, y, w, h float64, fill, border color.RGBA) {
	// Calculate octagon points - cut corners at 45 degrees
	cut := math.Min(w, h) * 0.25

	r.ctx.MoveTo(x+cut, y)
	r.ctx.LineTo(x+w-cut, y)
	r.ctx.LineTo(x+w, y+cut)
	r.ctx.LineTo(x+w, y+h-cut)
	r.ctx.LineTo(x+w-cut, y+h)
	r.ctx.LineTo(x+cut, y+h)
	r.ctx.LineTo(x, y+h-cut)
	r.ctx.LineTo(x, y+cut)
	r.ctx.ClosePath()

	// Fill
	r.ctx.SetColor(fill)
	r.ctx.Fill()

	// Draw path again for border
	r.ctx.MoveTo(x+cut, y)
	r.ctx.LineTo(x+w-cut, y)
	r.ctx.LineTo(x+w, y+cut)
	r.ctx.LineTo(x+w, y+h-cut)
	r.ctx.LineTo(x+w-cut, y+h)
	r.ctx.LineTo(x+cut, y+h)
	r.ctx.LineTo(x, y+h-cut)
	r.ctx.LineTo(x, y+cut)
	r.ctx.ClosePath()

	r.ctx.SetColor(border)
	r.ctx.SetLineWidth(borderWidth)
	r.ctx.Stroke()
}

func (r *Renderer) drawInteractionShape(conn layout.ConnectionLayout) {
	// Dependencies are drawn differently - with dashed line and arrow
	if conn.IsDashed {
		r.drawDependencyIndicator(conn)
		return
	}

	// Position shape at midpoint between teams (floating, no connecting lines per official style)
	midX := (conn.From.X + conn.To.X) / 2
	midY := (conn.From.Y + conn.To.Y) / 2

	switch conn.Mode {
	case model.Collaboration:
		// Draw hatches in the intersection area
		r.drawCollaborationHatches(conn)
	case model.XAsAService:
		r.drawXShape(midX, midY, interactionSize, conn.From.X, conn.From.Y, conn.To.X, conn.To.Y)
	case model.Facilitating:
		// Draw dots in the intersection area
		r.drawFacilitatingDots(conn)
	}
}

func (r *Renderer) drawXShape(cx, cy, size float64, fromX, fromY, toX, toY float64) {
	// X-as-a-Service: two U shapes facing each other with a gap
	// Each U has BOTH ends touching its own team, rounded corners at bottom
	border := model.XAsAService.ShapeBorderColor()

	r.ctx.SetColor(border)
	r.ctx.SetLineWidth(uShapeLineWidth)

	uWidth := size * 0.30 // Width of U opening (wider)

	// Calculate direction vector (from -> to)
	dx := toX - fromX
	dy := toY - fromY
	length := math.Sqrt(dx*dx + dy*dy)

	// Offset so U-shape touches team border
	// Team border extends borderWidth/2 outward from rectangle edge
	edgeOffset := borderWidth / 2

	// Snap to horizontal or vertical (perpendicular lines only)
	var ux, uy float64
	if math.Abs(dx) >= math.Abs(dy) {
		// More horizontal - snap to horizontal
		if dx >= 0 {
			ux, uy = 1, 0
		} else {
			ux, uy = -1, 0
		}
	} else {
		// More vertical - snap to vertical
		if dy >= 0 {
			ux, uy = 0, 1
		} else {
			ux, uy = 0, -1
		}
	}
	// Perpendicular vector
	px := -uy
	py := ux

	// Offset start points to prevent overlap with team borders
	from1X := fromX + ux*edgeOffset
	from1Y := fromY + uy*edgeOffset
	to1X := toX - ux*edgeOffset
	to1Y := toY - uy*edgeOffset

	// Distance to the flat bottom of each U (adjusted for offset)
	adjustedLength := length - 2*edgeOffset
	bottomDist := adjustedLength/2 - uShapeGap/2

	// First U - attached to "from" team (offset from edge)
	u1Left := struct{ x, y float64 }{from1X + px*uWidth, from1Y + py*uWidth}
	u1Right := struct{ x, y float64 }{from1X - px*uWidth, from1Y - py*uWidth}
	// Bottom corners of the U (before rounding)
	u1BottomLeft := struct{ x, y float64 }{from1X + ux*bottomDist + px*uWidth, from1Y + uy*bottomDist + py*uWidth}
	u1BottomRight := struct{ x, y float64 }{from1X + ux*bottomDist - px*uWidth, from1Y + uy*bottomDist - py*uWidth}
	// Points where curves start (before corners)
	u1CurveStartLeft := struct{ x, y float64 }{u1BottomLeft.x - ux*uShapeCornerRad, u1BottomLeft.y - uy*uShapeCornerRad}
	u1CurveStartRight := struct{ x, y float64 }{u1BottomRight.x - ux*uShapeCornerRad, u1BottomRight.y - uy*uShapeCornerRad}
	// Points where curves end (on bottom)
	u1CurveEndLeft := struct{ x, y float64 }{u1BottomLeft.x - px*uShapeCornerRad, u1BottomLeft.y - py*uShapeCornerRad}
	u1CurveEndRight := struct{ x, y float64 }{u1BottomRight.x + px*uShapeCornerRad, u1BottomRight.y + py*uShapeCornerRad}

	// Draw U with rounded corners
	r.ctx.MoveTo(u1Left.x, u1Left.y)
	r.ctx.LineTo(u1CurveStartLeft.x, u1CurveStartLeft.y)
	r.ctx.QuadraticTo(u1BottomLeft.x, u1BottomLeft.y, u1CurveEndLeft.x, u1CurveEndLeft.y)
	r.ctx.LineTo(u1CurveEndRight.x, u1CurveEndRight.y)
	r.ctx.QuadraticTo(u1BottomRight.x, u1BottomRight.y, u1CurveStartRight.x, u1CurveStartRight.y)
	r.ctx.LineTo(u1Right.x, u1Right.y)
	r.ctx.Stroke()

	// Second U - attached to "to" team (offset from edge)
	u2Left := struct{ x, y float64 }{to1X + px*uWidth, to1Y + py*uWidth}
	u2Right := struct{ x, y float64 }{to1X - px*uWidth, to1Y - py*uWidth}
	// Bottom corners of the U (before rounding)
	u2BottomLeft := struct{ x, y float64 }{to1X - ux*bottomDist + px*uWidth, to1Y - uy*bottomDist + py*uWidth}
	u2BottomRight := struct{ x, y float64 }{to1X - ux*bottomDist - px*uWidth, to1Y - uy*bottomDist - py*uWidth}
	// Points where curves start (before corners)
	u2CurveStartLeft := struct{ x, y float64 }{u2BottomLeft.x + ux*uShapeCornerRad, u2BottomLeft.y + uy*uShapeCornerRad}
	u2CurveStartRight := struct{ x, y float64 }{u2BottomRight.x + ux*uShapeCornerRad, u2BottomRight.y + uy*uShapeCornerRad}
	// Points where curves end (on bottom)
	u2CurveEndLeft := struct{ x, y float64 }{u2BottomLeft.x - px*uShapeCornerRad, u2BottomLeft.y - py*uShapeCornerRad}
	u2CurveEndRight := struct{ x, y float64 }{u2BottomRight.x + px*uShapeCornerRad, u2BottomRight.y + py*uShapeCornerRad}

	// Draw U with rounded corners
	r.ctx.MoveTo(u2Left.x, u2Left.y)
	r.ctx.LineTo(u2CurveStartLeft.x, u2CurveStartLeft.y)
	r.ctx.QuadraticTo(u2BottomLeft.x, u2BottomLeft.y, u2CurveEndLeft.x, u2CurveEndLeft.y)
	r.ctx.LineTo(u2CurveEndRight.x, u2CurveEndRight.y)
	r.ctx.QuadraticTo(u2BottomRight.x, u2BottomRight.y, u2CurveStartRight.x, u2CurveStartRight.y)
	r.ctx.LineTo(u2Right.x, u2Right.y)
	r.ctx.Stroke()
}

func (r *Renderer) drawFacilitatingDots(conn layout.ConnectionLayout) {
	_, _, info := r.findEnablingTeamOverlap(conn)
	if info == nil {
		return
	}

	// Draw border around the intersection area
	r.drawOverlapBorder(info)

	// Draw dots in the intersection area (clip to selective rounded rect)
	r.ctx.Push()
	r.drawSelectiveRoundedRect(info.left, info.top, info.width, info.height, cornerRadius, info.roundTL, info.roundTR, info.roundBR, info.roundBL)
	r.ctx.Clip()

	borderColor := model.Enabling.BorderColor()
	r.ctx.SetColor(borderColor)

	for y := info.top + dotPaddingY; y < info.bottom-dotPaddingY; y += dotSpacing {
		for x := info.left + dotPaddingX; x <= info.right-dotPaddingX; x += dotSpacing {
			r.ctx.DrawCircle(x, y, dotRadius)
			r.ctx.Fill()
		}
	}
	r.ctx.Pop()
}

func (r *Renderer) drawCollaborationHatches(conn layout.ConnectionLayout) {
	_, _, info := r.findEnablingTeamOverlap(conn)
	if info == nil {
		return
	}

	// Draw border around the intersection area
	r.drawOverlapBorder(info)

	// Draw cross-hatches (diagonal lines in both directions) in the intersection area
	borderColor := model.Enabling.BorderColor()
	r.ctx.SetColor(borderColor)
	r.ctx.SetLineWidth(hatchLineWidth)

	// Clip to the intersection area with selective rounding
	r.ctx.Push()
	r.drawSelectiveRoundedRect(info.left, info.top, info.width, info.height, cornerRadius, info.roundTL, info.roundTR, info.roundBR, info.roundBL)
	r.ctx.Clip()

	// Draw diagonal lines from top-left to bottom-right
	for offset := -info.height; offset <= info.width; offset += hatchSpacing {
		x1 := info.left + offset
		y1 := info.top
		x2 := info.left + offset + info.height
		y2 := info.bottom
		r.ctx.DrawLine(x1, y1, x2, y2)
	}

	// Draw diagonal lines from top-right to bottom-left (cross pattern)
	for offset := -info.height; offset <= info.width; offset += hatchSpacing {
		x1 := info.left + offset + info.height
		y1 := info.top
		x2 := info.left + offset
		y2 := info.bottom
		r.ctx.DrawLine(x1, y1, x2, y2)
	}
	r.ctx.Stroke()
	r.ctx.Pop()
}

func (r *Renderer) drawDependencyIndicator(conn layout.ConnectionLayout) {
	// Draw a more visible dashed line for dependencies
	r.ctx.SetColor(color.RGBA{R: 100, G: 100, B: 100, A: 255})
	r.ctx.SetLineWidth(dependencyLineWid)
	r.ctx.SetDash(dashLength, dashGap)
	r.ctx.DrawLine(conn.From.X, conn.From.Y, conn.To.X, conn.To.Y)
	r.ctx.Stroke()
	r.ctx.SetDash()

	// Draw arrow at end
	r.drawSmallArrow(conn.From.X, conn.From.Y, conn.To.X, conn.To.Y)

	// Draw label if present
	if conn.Label != "" {
		midX := (conn.From.X + conn.To.X) / 2
		midY := (conn.From.Y + conn.To.Y) / 2
		r.drawDependencyLabel(midX, midY, conn.Label)
	}
}

func (r *Renderer) drawSmallArrow(fromX, fromY, toX, toY float64) {
	dx := toX - fromX
	dy := toY - fromY
	length := math.Sqrt(dx*dx + dy*dy)
	if length == 0 {
		return
	}

	ux := dx / length
	uy := dy / length

	angle := math.Pi / 6

	sin := math.Sin(angle)
	cos := math.Cos(angle)

	leftX := toX - arrowSize*(ux*cos+uy*sin)
	leftY := toY - arrowSize*(uy*cos-ux*sin)
	rightX := toX - arrowSize*(ux*cos-uy*sin)
	rightY := toY - arrowSize*(uy*cos+ux*sin)

	r.ctx.SetColor(color.RGBA{R: 100, G: 100, B: 100, A: 255})
	r.ctx.MoveTo(toX, toY)
	r.ctx.LineTo(leftX, leftY)
	r.ctx.MoveTo(toX, toY)
	r.ctx.LineTo(rightX, rightY)
	r.ctx.Stroke()
}

func (r *Renderer) drawDependencyLabel(cx, cy float64, label string) {
	// Draw label with small background
	if err := r.ctx.LoadFontFace(defaultFontPath, labelFontSize); err != nil {
		return
	}

	textW, textH := r.ctx.MeasureString(label)

	// Draw background pill
	r.ctx.SetColor(color.RGBA{R: 255, G: 255, B: 255, A: 230})
	r.ctx.DrawRoundedRectangle(cx-textW/2-labelPadding, cy-textH/2-labelPadding, textW+labelPadding*2, textH+labelPadding*2, 3)
	r.ctx.Fill()

	// Draw text
	r.ctx.SetColor(color.RGBA{R: 80, G: 80, B: 80, A: 255})
	r.ctx.DrawStringAnchored(label, cx, cy, 0.5, 0.5)

	// Reset font
	r.ctx.LoadFontFace(defaultFontPath, fontSize)
}

func (r *Renderer) drawWrappedText(text string, cx, cy, maxWidth float64) {
	words := splitWords(text)
	lines := []string{}
	currentLine := ""

	for _, word := range words {
		testLine := currentLine
		if testLine != "" {
			testLine += " "
		}
		testLine += word

		width, _ := r.ctx.MeasureString(testLine)
		if width > maxWidth && currentLine != "" {
			lines = append(lines, currentLine)
			currentLine = word
		} else {
			currentLine = testLine
		}
	}
	if currentLine != "" {
		lines = append(lines, currentLine)
	}

	lineHeight := fontSize * 1.3
	totalHeight := float64(len(lines)) * lineHeight
	startY := cy - totalHeight/2 + lineHeight/2

	for i, line := range lines {
		r.ctx.DrawStringAnchored(line, cx, startY+float64(i)*lineHeight, 0.5, 0.5)
	}
}

func splitWords(s string) []string {
	var words []string
	current := ""
	for _, c := range s {
		if c == ' ' {
			if current != "" {
				words = append(words, current)
				current = ""
			}
		} else {
			current += string(c)
		}
	}
	if current != "" {
		words = append(words, current)
	}
	return words
}

func (r *Renderer) drawRoundedRect(x, y, w, h, radius float64) {
	r.ctx.MoveTo(x+radius, y)
	r.ctx.LineTo(x+w-radius, y)
	r.ctx.DrawArc(x+w-radius, y+radius, radius, -math.Pi/2, 0)
	r.ctx.LineTo(x+w, y+h-radius)
	r.ctx.DrawArc(x+w-radius, y+h-radius, radius, 0, math.Pi/2)
	r.ctx.LineTo(x+radius, y+h)
	r.ctx.DrawArc(x+radius, y+h-radius, radius, math.Pi/2, math.Pi)
	r.ctx.LineTo(x, y+radius)
	r.ctx.DrawArc(x+radius, y+radius, radius, math.Pi, 3*math.Pi/2)
	r.ctx.ClosePath()
}

// drawSelectiveRoundedRect draws a rectangle with selective corner rounding
// roundTL, roundTR, roundBR, roundBL control which corners are rounded
func (r *Renderer) drawSelectiveRoundedRect(x, y, w, h, radius float64, roundTL, roundTR, roundBR, roundBL bool) {
	// Top-left corner
	if roundTL {
		r.ctx.MoveTo(x+radius, y)
	} else {
		r.ctx.MoveTo(x, y)
	}

	// Top edge to top-right corner
	if roundTR {
		r.ctx.LineTo(x+w-radius, y)
		r.ctx.DrawArc(x+w-radius, y+radius, radius, -math.Pi/2, 0)
	} else {
		r.ctx.LineTo(x+w, y)
	}

	// Right edge to bottom-right corner
	if roundBR {
		r.ctx.LineTo(x+w, y+h-radius)
		r.ctx.DrawArc(x+w-radius, y+h-radius, radius, 0, math.Pi/2)
	} else {
		r.ctx.LineTo(x+w, y+h)
	}

	// Bottom edge to bottom-left corner
	if roundBL {
		r.ctx.LineTo(x+radius, y+h)
		r.ctx.DrawArc(x+radius, y+h-radius, radius, math.Pi/2, math.Pi)
	} else {
		r.ctx.LineTo(x, y+h)
	}

	// Left edge to top-left corner
	if roundTL {
		r.ctx.LineTo(x, y+radius)
		r.ctx.DrawArc(x+radius, y+radius, radius, math.Pi, 3*math.Pi/2)
	} else {
		r.ctx.LineTo(x, y)
	}

	r.ctx.ClosePath()
}
