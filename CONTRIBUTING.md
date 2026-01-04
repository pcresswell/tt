# Contributing to topo

Thank you for your interest in contributing to topo! This document provides guidelines and information for contributors.

## Code of Conduct

By participating in this project, you agree to abide by our [Code of Conduct](CODE_OF_CONDUCT.md).

## How to Contribute

### Reporting Bugs

Before submitting a bug report:

1. Check the [existing issues](https://github.com/petercresswell/topo/issues) to avoid duplicates
2. Use the latest version of topo

When reporting a bug, please include:

- A clear, descriptive title
- Steps to reproduce the issue
- Expected behavior vs actual behavior
- Your `.tt` file (if applicable)
- Go version (`go version`)
- Operating system

### Suggesting Features

Feature requests are welcome! Please:

1. Check existing issues for similar suggestions
2. Provide a clear use case
3. Explain how the feature aligns with Team Topologies concepts

### Submitting Changes

1. **Fork the repository** and create your branch from `main`
2. **Make your changes** following our coding standards
3. **Add tests** for any new functionality
4. **Run the test suite** to ensure nothing is broken
5. **Submit a pull request**

## Development Setup

### Prerequisites

- Go 1.21 or later
- Git

### Getting Started

```bash
# Clone your fork
git clone https://github.com/YOUR_USERNAME/topo.git
cd topo

# Add upstream remote
git remote add upstream https://github.com/petercresswell/topo.git

# Install dependencies
go mod download

# Build
make build

# Run tests
make test
```

### Running Tests

```bash
# Run all tests
make test

# Run tests with coverage
make coverage

# Run specific package tests
go test ./internal/parser -v

# Run golden image tests
go test ./internal/render -run TestGoldenImages -v
```

## Coding Standards

### Go Style

- Follow standard Go conventions and idioms
- Run `gofmt` before committing
- Run `go vet` to catch common issues
- Keep functions focused and reasonably sized

### Code Organization

```
internal/
├── cli/      # Command-line interface
├── layout/   # Layout algorithm
├── model/    # Data structures
├── parser/   # DSL parser
└── render/   # Image rendering
```

### Testing

- Write table-driven tests where appropriate
- Aim for meaningful test coverage
- Include both positive and negative test cases
- Golden image tests protect against visual regressions

### Commits

- Use clear, descriptive commit messages
- Keep commits focused on a single change
- Reference issues when applicable (e.g., "Fixes #123")

Example commit message:
```
Add support for custom team colors

- Add color field to Team struct
- Update parser to handle color syntax
- Add tests for color parsing

Fixes #42
```

## Pull Request Process

1. **Update documentation** if you're changing functionality
2. **Add tests** for new features or bug fixes
3. **Ensure CI passes** - all tests must pass
4. **Request review** from maintainers

### PR Checklist

- [ ] Code follows project style guidelines
- [ ] Tests added/updated and passing
- [ ] Documentation updated (if applicable)
- [ ] Commit messages are clear and descriptive
- [ ] Golden tests pass (no unintended visual changes)

## Golden Image Tests

When making changes to layout or rendering:

1. Run golden tests to check for visual changes:
   ```bash
   go test ./internal/render -run TestGoldenImages -v
   ```

2. If changes are intentional, update golden images:
   ```bash
   go test ./internal/render -run TestGoldenImages -update-golden
   ```

3. Visually review the updated images before committing

4. Include updated golden images in your PR

## Project Architecture

### Parser (`internal/parser`)

Converts `.tt` files into an AST. The lexer tokenizes input, and the parser builds the diagram model.

### Model (`internal/model`)

Defines core data structures: Team, Interaction, Dependency, Diagram.

### Layout (`internal/layout`)

Positions teams on the canvas using a fitness-based optimization algorithm.

### Render (`internal/render`)

Draws the final PNG image using the positioned layout.

## Questions?

Feel free to open an issue for questions or discussions about the project.

Thank you for contributing!
