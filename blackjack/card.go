package blackjack

// Suit is one of the four card suits.
type Suit int

const (
	Spades Suit = iota
	Hearts
	Diamonds
	Clubs
)

// Symbol returns the unicode pip for the suit.
func (s Suit) Symbol() string {
	switch s {
	case Spades:
		return "♠"
	case Hearts:
		return "♥"
	case Diamonds:
		return "♦"
	case Clubs:
		return "♣"
	}
	return "?"
}

// IsRed reports whether the suit is drawn in red (hearts / diamonds).
func (s Suit) IsRed() bool { return s == Hearts || s == Diamonds }

// Rank is the face value of a card, Ace..King (1..13).
type Rank int

const (
	Ace   Rank = 1
	Two   Rank = 2
	Three Rank = 3
	Four  Rank = 4
	Five  Rank = 5
	Six   Rank = 6
	Seven Rank = 7
	Eight Rank = 8
	Nine  Rank = 9
	Ten   Rank = 10
	Jack  Rank = 11
	Queen Rank = 12
	King  Rank = 13
)

// Label returns the short display label for the rank (A, 2..10, J, Q, K).
func (r Rank) Label() string {
	switch r {
	case Ace:
		return "A"
	case Jack:
		return "J"
	case Queen:
		return "Q"
	case King:
		return "K"
	default:
		switch r {
		case Two:
			return "2"
		case Three:
			return "3"
		case Four:
			return "4"
		case Five:
			return "5"
		case Six:
			return "6"
		case Seven:
			return "7"
		case Eight:
			return "8"
		case Nine:
			return "9"
		case Ten:
			return "10"
		}
	}
	return "?"
}

// Card is a single playing card.
type Card struct {
	Rank Rank
	Suit Suit
}

// String renders a compact "A♠" style label.
func (c Card) String() string { return c.Rank.Label() + c.Suit.Symbol() }

// BaseValue returns the blackjack value of a card. Face cards are 10, and an
// Ace is reported as 11 here; the soft/hard reduction happens at the hand level.
func (c Card) BaseValue() int {
	if c.Rank >= Ten {
		return 10
	}
	if c.Rank == Ace {
		return 11
	}
	return int(c.Rank)
}

// compIndex maps a card into a Composition bucket:
//
//	0      -> Ace
//	1..8   -> ranks 2..9
//	9      -> ten-valued cards (10, J, Q, K)
func (c Card) compIndex() int {
	if c.Rank == Ace {
		return 0
	}
	if c.Rank >= Ten {
		return 9
	}
	return int(c.Rank) - 1
}

// HiLo returns the Hi-Lo card-counting tag for the card:
//
//	2..6            -> +1
//	7..9            ->  0
//	10, J, Q, K, A  -> -1
func (c Card) HiLo() int {
	switch {
	case c.Rank >= Two && c.Rank <= Six:
		return 1
	case c.Rank >= Ten || c.Rank == Ace:
		return -1
	default:
		return 0
	}
}
