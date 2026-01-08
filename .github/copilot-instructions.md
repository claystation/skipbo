# GitHub Copilot Instructions for Skip-Bo Repository

## Tech Stack

- **Language**: Go 1.25.4
- **Testing Framework**: Go's built-in testing package
- **Linting**: golangci-lint (latest version)
- **Build System**: Standard Go toolchain

## Project Context

This repository implements a Skip-Bo card game in Go. Skip-Bo is a sequencing card game where players build piles from 1 to 12.

### Game Rules Reference
- **Deck**: 162 cards (144 numbered cards: 12 each of 1-12, plus 18 Skip-Bo wild cards)
- **Players**: 2-6 players
- **Stockpile**: 30 cards per player
- **Hand**: Maximum 5 cards
- **Discard piles**: 4 per player
- **Build piles**: 4 shared piles (sequences from 1-12)

## Coding Conventions

### Code Style
- Follow standard Go conventions and idioms
- Use `gofmt` for all code formatting (automatically enforced by golangci-lint)
- Use meaningful variable and function names that reflect the game domain (e.g., `Stockpile`, `BuildPiles`, `DiscardPiles`)
- Keep functions focused and single-purpose

### Naming Conventions
- **Types**: PascalCase (e.g., `CardValue`, `GameBoard`, `Player`)
- **Constants**: PascalCase (e.g., `SkipBo`, `One`, `Two`)
- **Functions/Methods**: PascalCase for exported, camelCase for unexported
- **Variables**: camelCase (e.g., `numPlayers`, `cardCounts`)
- **Packages**: All lowercase, single word when possible (package name is `skipbo`)

### Code Organization
- Game domain types and logic in separate files (`deck.go`, `gameboard.go`)
- Corresponding test files use `_test.go` suffix (`deck_test.go`, `gameboard_test.go`)
- All exported types and functions must have documentation comments
- Document comments should start with the name of the item being documented

### Error Handling
- Return errors explicitly using Go's error interface
- Use `fmt.Errorf` for creating descriptive error messages
- Validate input parameters and return errors for invalid states
- Example: Check player count bounds in `NewGameBoard`

## Testing Requirements

### Test Coverage
- Write tests for all new functionality
- Use table-driven tests for testing multiple scenarios (see existing tests for examples)
- Test both success and failure cases
- Test edge cases and boundary conditions

### Test Structure
- Use descriptive test names that explain what is being tested (e.g., `TestNewGameBoardValidPlayers`, `TestDeckDrawEmpty`)
- Use subtests with `t.Run()` for grouping related test cases
- Use clear assertion messages with `t.Errorf()` that explain what went wrong

### Running Tests
```bash
# Run all tests
go test -v ./...

# Run tests for a specific package
go test -v .

# Run a specific test
go test -v -run TestName
```

## Build and Validation

### Before Committing
Always run these commands to ensure code quality:

```bash
# Download dependencies
go mod download

# Verify dependencies haven't been tampered with
go mod verify

# Run go vet to check for suspicious code
go vet ./...

# Build the project
go build -v ./...

# Run all tests
go test -v ./...

# Run linter (if golangci-lint is installed locally)
golangci-lint run
```

### CI/CD
All pull requests must pass the automated checks defined in `.github/workflows/test.yaml`:
- `go vet` checks
- `go mod verify`
- Successful build
- All tests passing
- golangci-lint checks

## Dependencies

- Minimize external dependencies
- Use standard library whenever possible
- If adding a new dependency, ensure it's necessary and well-maintained
- Run `go mod tidy` after adding or removing dependencies

## Documentation

- Update README.md if making changes to game rules or setup instructions
- Add comments for complex game logic or non-obvious algorithms
- Keep comments concise and focused on "why" rather than "what"
- Update this instructions file if project conventions change

## Specific Guidelines

### Card and Deck Operations
- The `SkipBo` constant (value 0) represents wild cards
- Numbered cards range from 1-12 using defined constants (`One` through `Twelve`)
- Always use the `IsSkipBo()` method to check for wild cards
- Deck operations should handle empty deck scenarios gracefully

### Game State Management
- The `GameBoard` type represents the complete game state
- Player indices start at 0
- All game state mutations should maintain game rule invariants
- Validate game state before and after operations

### Type Safety
- Use type aliases and constants for game-specific values (like `CardValue`)
- Avoid using raw integers or strings for game concepts
- Prefer strongly-typed function parameters

## Common Pitfalls to Avoid

- Don't modify slices in-place without considering side effects
- Don't panic; return errors instead
- Don't use `any` type unless absolutely necessary
- Don't skip error checking
- Don't write tests that depend on random behavior without proper seeding
- Don't add functionality without corresponding tests

## Questions or Clarifications

If you're unsure about game rules, implementation details, or coding conventions:
- Check existing code for examples and patterns
- Refer to the Skip-Bo game rules in README.md
- Ask for clarification before making significant changes
