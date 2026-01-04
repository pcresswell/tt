package model

import "image/color"

// TeamType represents the type of a team in Team Topologies
type TeamType int

const (
	StreamAligned TeamType = iota
	Platform
	Enabling
	ComplicatedSubsystem
)

func (t TeamType) String() string {
	switch t {
	case StreamAligned:
		return "stream-aligned"
	case Platform:
		return "platform"
	case Enabling:
		return "enabling"
	case ComplicatedSubsystem:
		return "complicated-subsystem"
	default:
		return "unknown"
	}
}

// ParseTeamType parses a string into a TeamType
func ParseTeamType(s string) (TeamType, bool) {
	switch s {
	case "stream-aligned":
		return StreamAligned, true
	case "platform":
		return Platform, true
	case "enabling":
		return Enabling, true
	case "complicated-subsystem":
		return ComplicatedSubsystem, true
	default:
		return 0, false
	}
}

// Color returns the official Team Topologies fill color for this team type
func (t TeamType) Color() color.RGBA {
	switch t {
	case StreamAligned:
		return color.RGBA{R: 0xFF, G: 0xED, B: 0xB8, A: 255} // #FFEDB8 - warm cream/yellow
	case Platform:
		return color.RGBA{R: 0xB7, G: 0xCD, B: 0xF1, A: 255} // #B7CDF1 - blue
	case Enabling:
		return color.RGBA{R: 0xC5, G: 0xB4, B: 0xE3, A: 255} // #C5B4E3 - purple/violet
	case ComplicatedSubsystem:
		return color.RGBA{R: 0xFF, G: 0xC0, B: 0x8B, A: 255} // #FFC08B - orange
	default:
		return color.RGBA{R: 0xEB, G: 0xEB, B: 0xEF, A: 255} // #EBEBEF - gray
	}
}

// BorderColor returns the official Team Topologies border color for this team type
func (t TeamType) BorderColor() color.RGBA {
	switch t {
	case StreamAligned:
		return color.RGBA{R: 0xFF, G: 0xD9, B: 0x66, A: 255} // #FFD966
	case Platform:
		return color.RGBA{R: 0x6D, G: 0x9E, B: 0xEB, A: 255} // #6D9EEB
	case Enabling:
		return color.RGBA{R: 0x9B, G: 0x7E, B: 0xD9, A: 255} // #9B7ED9 - purple border
	case ComplicatedSubsystem:
		return color.RGBA{R: 0xE8, G: 0x88, B: 0x14, A: 255} // #E88814
	default:
		return color.RGBA{R: 0x9B, G: 0x99, B: 0xAF, A: 255} // #9B99AF
	}
}

// IsVertical returns true if this team type should be rendered vertically oriented
func (t TeamType) IsVertical() bool {
	return false // All teams have same dimensions
}

// IsOctagon returns true if this team type should be rendered as an octagon
func (t TeamType) IsOctagon() bool {
	return t == ComplicatedSubsystem
}

// HasSquareCorners returns true if this team type should have square corners
func (t TeamType) HasSquareCorners() bool {
	return false // All teams have rounded corners
}

// InteractionMode represents how teams interact
type InteractionMode int

const (
	Collaboration InteractionMode = iota
	XAsAService
	Facilitating
)

func (m InteractionMode) String() string {
	switch m {
	case Collaboration:
		return "collaboration"
	case XAsAService:
		return "x-as-a-service"
	case Facilitating:
		return "facilitating"
	default:
		return "unknown"
	}
}

// ParseInteractionMode parses a string into an InteractionMode
func ParseInteractionMode(s string) (InteractionMode, bool) {
	switch s {
	case "collaboration":
		return Collaboration, true
	case "x-as-a-service":
		return XAsAService, true
	case "facilitating":
		return Facilitating, true
	default:
		return 0, false
	}
}

// ShapeColor returns the fill color for the interaction shape
func (m InteractionMode) ShapeColor() color.RGBA {
	switch m {
	case Collaboration:
		return color.RGBA{R: 0xD0, G: 0xC0, B: 0xF0, A: 255} // Light purple
	case XAsAService:
		return color.RGBA{R: 0xE0, G: 0xE0, B: 0xE0, A: 255} // Light gray
	case Facilitating:
		return color.RGBA{R: 0xC0, G: 0xE8, B: 0xC0, A: 255} // Light green
	default:
		return color.RGBA{R: 0xD0, G: 0xD0, B: 0xD0, A: 255}
	}
}

// ShapeBorderColor returns the border color for the interaction shape
func (m InteractionMode) ShapeBorderColor() color.RGBA {
	switch m {
	case Collaboration:
		return color.RGBA{R: 0x7B, G: 0x68, B: 0xEE, A: 255} // Purple border
	case XAsAService:
		return color.RGBA{R: 0x70, G: 0x70, B: 0x70, A: 255} // Dark gray border
	case Facilitating:
		return color.RGBA{R: 0x4C, G: 0x8C, B: 0x4C, A: 255} // Green border
	default:
		return color.RGBA{R: 0x70, G: 0x70, B: 0x70, A: 255}
	}
}

// Team represents a team in the topology
type Team struct {
	Name string
	Type TeamType
}

// Interaction represents an interaction between two teams
type Interaction struct {
	From string
	To   string
	Mode InteractionMode
}

// Dependency represents a dependency between two teams
type Dependency struct {
	From  string
	To    string
	Label string
}

// Diagram represents a complete team topology diagram
type Diagram struct {
	Teams        []Team
	Interactions []Interaction
	Dependencies []Dependency
}
