# Jacks or Better Hold Solver

This program analyzes a five‑card poker hand and determines the optimal cards to hold in a **Jacks‑or‑Better** video poker game. It computes expected values for all possible hold/discard strategies and selects the one with the highest expected payout.

## Build

Requires Go 1.20 or later.

```sh
go build -o jb_best_play
```

This will produce an executable named `job`.

## Run

The program reads poker hands (five cards) from **stdin**, one hand per line, and writes the hand along with the optimal hold mask to **stdout**.

Cards must be given as two‑character codes:

- Ranks: `2`–`9`, `T` (10), `J`, `Q`, `K`, `A`
- Suits: `C`, `D`, `H`, `S`

### Example

Input file `hands.txt`:
```
2H 9D QS KD KC
TH JH QH KH AH
```

Run:
```sh
./jb_best_play < hands.txt
```

Output:
```
Hand: 2H 9D QS KD KC; Hold: 00011
Hand: TH JH QH KH AH; Hold: 11111
```

Each hold mask is five characters, where `1` means *hold* and `0` means *discard* the corresponding card in the input order.

## Test

Unit tests are provided. Run with:

```sh
go test ./...
```

