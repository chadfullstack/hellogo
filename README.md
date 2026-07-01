# ♠ ♥ ♦ ♣ Offline Blackjack

A fully playable, **100% offline** blackjack simulator written in Go. Sit at a
Vegas table and play against the dealer plus up to four bot players, with a
built‑in "coach" mode that teaches you the mathematically correct play and shows
live probabilities and a card count as you go.

No internet connection. No external dependencies. Just the Go standard library.

```
  ═══ BLACKJACK TABLE ═══   Round 4

  DEALER   showing 6
  ┌───┐ ┌───┐
  │6♦ │ │▒▒▒│
  └───┘ └───┘

  You   $975  ← you
 ► bet $25   hard 11
     ┌───┐ ┌───┐
     │7♥ │ │4♠ │
     └───┘ └───┘

  ┌─ COACH ─────────────────────────────────
  │ Suggested play: DOUBLE  (11 — the classic double down)
  │ If you HIT, you cannot bust on the next card
  │ Dealer showing 6 busts 42% of the time
  │ Stand now → win 43% · push 0% · lose 57%
  │ Count: running +3 · true +1.2 (you have the edge)
  └────────────────────────────────────────

  What's your move?
    [H] Hit       take another card
    [S] Stand     keep your total, end your turn
    [D] Double    double your bet, take exactly one card  (+$25)
    [P] Split     ...
    [T] toggle coach    [Q] quit to menu
  >
```

## Requirements

- **Go 1.21 or newer** ([install Go](https://go.dev/dl/)). That's it.

Check your version:

```sh
go version
```

## Run it

From the repository root:

```sh
go run .
```

Or build a standalone binary you can run anywhere (still fully offline):

```sh
go build -o blackjack .
./blackjack
```

You'll land in the main menu:

```
   1) Play blackjack
   2) Table settings
   3) View basic-strategy chart
   4) How to play
   5) Quit
```

### Command-line flags

| Flag | Description | Default |
|------|-------------|---------|
| `--learn` | Start with the coach (learning) panel on | off |
| `--bots N` | Number of bot players at the table (0–4) | 3 |
| `--no-color` | Disable ANSI colors and screen clearing | off |
| `--seed N` | Fixed shuffle seed for a reproducible shoe | random |
| `--auto N` | Auto-play N rounds with basic strategy, print the table, then exit (demo/no input) | 0 |

Examples:

```sh
go run . --learn            # start with the coach on
go run . --bots 4           # a full table of 4 bots + you
go run . --learn --bots 0   # heads-up vs the dealer, coach on (great for practice)
go run . --auto 20 --bots 4 # watch a fast auto-played demo
```

Colors are also disabled automatically if the `NO_COLOR` environment variable is set.

## How to play

The goal is to beat the dealer's hand without going over 21. Cards 2–10 are face
value, J/Q/K are worth 10, and an Ace is worth 1 or 11 (whichever helps).

Each round:

1. **Place a bet.** Press Enter to use your default bet, or type an amount.
2. **Cards are dealt.** You and the dealer each get two cards; one dealer card
   stays face down.
3. **Play your hand.** Type the letter for a move and press Enter:
   - **[H] Hit** – take another card
   - **[S] Stand** – keep your total and end your turn
   - **[D] Double** – double your bet and take exactly one more card
   - **[P] Split** – if your two cards match, split them into two separate hands
   - **[R] Surrender** – give up the hand and get half your bet back
4. **Insurance.** If the dealer shows an Ace you may buy insurance (a side bet
   that the dealer has blackjack, paying 2:1). If you already have a blackjack
   this is offered as "even money."
5. **Dealer plays.** The hidden card is revealed and the dealer draws to 17.
6. **Payout.** Closest to 21 without busting wins. A two-card 21 is a *blackjack*
   and pays 3:2 by default.

Any time during your turn:

- **[?]** shows a one-time tip and the odds (even if the coach is off)
- **[T]** toggles the coach panel on/off
- **[Q]** quits back to the menu (the current round is settled first)

## Learning / coach mode

Turn it on with `--learn`, from **Table settings**, or with **[T]** mid-hand.
For every decision it shows:

- **Suggested play** – the mathematically correct basic-strategy move, with a
  short explanation of *why*.
- **Bust chance if you hit** – computed from the exact cards remaining.
- **Dealer bust chance** – a full recursive calculation of the dealer's outcome
  distribution, conditioned on the dealer not already having blackjack.
- **Win / push / lose if you stand** – your odds right now.
- **Card count** – a live Hi‑Lo running count and true count, so you can learn
  to count cards. (`+` counts favor the player.)

You can also view the complete basic-strategy chart from the main menu; it is
generated directly from the same engine the coach uses and automatically adapts
to your table rules (H17/S17, DAS, surrender).

## The bots

Up to four bots can join your table, each with its own temperament:

| Bot | Style | Behavior |
|-----|-------|----------|
| Ace | Pro | Perfect basic strategy, counts cards, and spreads its bets with the true count |
| Rocky | Aggressive | Bets big and doubles down eagerly |
| Nana | Cautious | Small flat bets, never surrenders |
| Lucky | Wild | Unpredictable bet sizes and the occasional hunch |

## Table rules (configurable in Settings)

- 1–8 deck shoe with a cut card and reshuffle (default 6 decks)
- Dealer hits or stands on soft 17 (default: **hits** — H17)
- Blackjack pays 3:2 or 6:5 (default 3:2)
- Double down on any two cards
- Double after split (DAS)
- Split up to four hands; split aces receive one card each
- Late surrender
- Insurance / even money
- Adjustable bankroll and table bet limits

## Project layout

```
.
├── main.go              # terminal UI, menus, game loop, coach panel
├── render.go            # card / table rendering and ANSI styling
├── blackjack/           # the reusable, UI-agnostic game engine
│   ├── card.go          #   cards, suits, ranks, Hi-Lo tags
│   ├── deck.go          #   multi-deck shoe, shuffle, composition
│   ├── hand.go          #   hand evaluation (soft/hard, blackjack, bust)
│   ├── rules.go         #   configurable table rules & outcomes
│   ├── actions.go       #   legal-action logic
│   ├── strategy.go      #   full Vegas basic-strategy engine
│   ├── odds.go          #   dealer outcome distribution & probabilities
│   ├── bot.go           #   bot personalities and decisions
│   ├── player.go        #   player/seat state
│   ├── game.go          #   round state machine, dealing, settlement, counting
│   └── blackjack_test.go
└── README.md
```

## Running the tests

```sh
go test ./...            # full suite
go test -race ./...      # with the race detector
go test -short ./...     # skip the long statistical test
```

The suite covers shoe integrity, hand evaluation, blackjack/insurance/surrender
settlement, the basic-strategy chart against known plays, the dealer probability
model, a 3,000-round stress test, and a 200,000-hand statistical check that the
house edge lands in a realistic band (about **−0.7%** for the default rules).

Enjoy, and remember: the house always has an edge — but now so do you. 🃏
