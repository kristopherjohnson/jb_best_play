The goal is to create a command-line application, written in Go, that will determine the optimal set of cards to hold after the deal for a Jacks-or-Better casino machine.

In Jacks-or-Better, the player is dealt a poker hand of five cards from a randomly shuffled deck. The player chooses which cards to hold, and then draws replacement cards for the others. The payout for each resulting hand is as follows:

- Royal flush: 800
- Straight flush: 40
- Four of a Kind: 20
- Full House: 9
- Flush: 6
- Straight: 5
- Three of a kind: 3
- Two pair: 2
- Pair of Jacks, Queens, Kings, or Aces: 1
- Other: 0

For each hand, the program will take a line of input consisting of five cards, each specified by two characters, like this:

    2H 9D QS KD KC

This example specifies the two of heards, nine of diamonds, queen of spades, king of diamonds, and king of clubs.

The two characters are the rank and the suit. Ranks are

- 2
- 3
- 4
- 5
- 6
- 7
- 8
- 9
- T (for Ten)
- J (for Jack)
- Q (for Queen)
- K (for King)
- A (for Ace)

The suits are

- C (clubs)
- D (diamonds)
- H (hearts)
- S (spades)

Both uppercase and lowercase letters are accepted for ranks and suits.

The program's output for each line is a five-character strings of zeros and ones indicating which cards to hold. For example, after the example input above, the program should produce this output:

    Hand: 2H 9D QS KD KC; Hold: 00011

This signifies that the fourth and fifth cards (KD and KC) should be held, and the other three cards discarded, to maximize the expected payout.

The writer of the program may use any algorithm they deem appropriate, provided that it can provide an answer within two seconds on a typical modern computer.

Provide unit tests for the input and output routines, and for the accuracy of the results.

Use `go fmt` and `go vet` to ensure that the implementation adheres to Go standards for formatting, style, and safety.

You may use Internet resources and web searches to assist. However, do not simply copy any existing tables or implementations; derive the code and any necessary tables yourself.