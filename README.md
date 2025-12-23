# Texas Hold'em Hand Evaluator (Go)

This project implements a Texas Hold'em poker hand evaluator and comparator in Go, structured using Object-Oriented principles.

## Features

- **Object-Oriented Design**: Utilizes `Card` and `Hand` structs with methods.
- **Hand Evaluation**: Identifies hand types from High Card to Royal Flush.
- **Texas Hold'em Logic**: Finds the best 5-card hand from 7 cards (2 hole + 5 community).
- **Comparison**: Compares two hands to determine the winner (including kickers).
- **Robust Testing**: extensive test suite covering standard hands and Texas Hold'em scenarios.

## Usage

To run the main program:

-   **Evaluate a single hand:**
    ```bash
    go run . "H2 SQ C2 D2 CQ"
    ```
    (This will output the name of the hand, e.g., "Full House")

-   **Compare two hands:**
    ```bash
    go run . "H2 SQ C2 D2 CQ" "HK HQ H2 H4 H5"
    ```
    (This will output the hand names and the winner, e.g., "Result: Hand 1 wins.")


## Testing

Run the tests with coverage:

```bash
go test -v -coverprofile coverage.out .
```

To view coverage:
```bash
go tool cover -func coverage.out
```

## Structure

- `card.go`: Definitions for `Card`, `Suit`, `Rank`.
- `hand.go`: Definitions for `Hand`, `HandVal`, Evaluation and Comparison logic.
- `hand_test.go`: Test suite.
- `main.go`: CLI entry point.

## License
MIT
