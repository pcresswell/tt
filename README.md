# topo - Team Topologies Diagram Generator

[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)
[![Go Report Card](https://goreportcard.com/badge/github.com/petercresswell/topo)](https://goreportcard.com/report/github.com/petercresswell/topo)

A CLI tool for generating [Team Topologies](https://teamtopologies.com/) diagrams from a simple text-based DSL.

![Example Diagram](examples/team-topologies-reference.png)

## Features

- Simple, readable DSL for defining team structures
- Automatic layout optimization
- Support for all four Team Topologies team types
- Three interaction modes: X-as-a-Service, Collaboration, Facilitating
- High-quality PNG output

## Installation

### From Source

```bash
go install github.com/petercresswell/topo/cmd/topo@latest
```

### Build Locally

```bash
git clone https://github.com/petercresswell/topo.git
cd topo
make build
```

## Usage

```bash
topo input.tt -o output.png
```

Or process multiple files:

```bash
topo examples/*.tt
```

## DSL Syntax

### Team Declarations

```
stream-aligned "Team Name"
platform "Platform Name"
enabling "Enabling Team"
complicated-subsystem "Subsystem Name"
```

### Interaction Modes

```
"Team A" -> "Team B" : x-as-a-service
"Team A" -> "Team B" : collaboration
"Team A" -> "Team B" : facilitating
```

### Dependencies

```
"Team A" --> "Team B"
"Team A" --> "Team B" : API
```

### Comments

```
# This is a comment
```

## Example

```tt
# Example Team Topology
stream-aligned "Frontend Team"
stream-aligned "Backend Team"
platform "Platform"
enabling "SRE"

"Frontend Team" -> "Platform" : x-as-a-service
"Backend Team" -> "Platform" : x-as-a-service
"SRE" -> "Frontend Team" : facilitating
```

See the [examples/](examples/) directory for more examples.

## Team Types

| Type | Color | Shape |
|------|-------|-------|
| Stream-aligned | Yellow | Rounded rectangle (wide) |
| Platform | Blue | Rounded rectangle |
| Enabling | Purple | Rounded rectangle |
| Complicated Subsystem | Orange | Octagon |

## Interaction Modes

| Mode | Visual |
|------|--------|
| X-as-a-Service | U-shaped connector |
| Collaboration | Cross-hatch pattern in overlap |
| Facilitating | Dots pattern in overlap |

## Development

### Prerequisites

- Go 1.21 or later

### Running Tests

```bash
make test
```

### Test Coverage

```bash
make coverage
```

### Project Structure

```
topo/
├── cmd/topo/           # CLI entry point
├── internal/
│   ├── cli/            # CLI argument handling
│   ├── layout/         # Layout engine
│   │   ├── layout.go   # Team positioning
│   │   └── fitness.go  # Layout optimization
│   ├── model/          # Data models
│   ├── parser/         # DSL parser
│   └── render/         # Image rendering
│       └── testdata/   # Golden test images
├── examples/           # Example .tt files
└── docs/               # Additional documentation
```

### Golden Image Tests

The project includes pixel-perfect golden image tests to prevent visual regressions:

```bash
go test ./internal/render -run TestGoldenImages -v
```

To update golden images after intentional changes:

```bash
go test ./internal/render -run TestGoldenImages -update-golden
```

## Contributing

Contributions are welcome! Please see [CONTRIBUTING.md](CONTRIBUTING.md) for guidelines.

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## Acknowledgments

- Inspired by [Team Topologies](https://teamtopologies.com/) by Matthew Skelton and Manuel Pais
- Built with [gg](https://github.com/fogleman/gg) for 2D graphics
