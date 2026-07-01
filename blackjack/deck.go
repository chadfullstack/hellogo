package blackjack

import "math/rand"

// Composition counts unseen cards by bucket. Index 0 is Ace, 1..8 are ranks
// 2..9, and index 9 is the ten-valued group (10/J/Q/K).
type Composition [10]int

// Total returns the number of cards represented by the composition.
func (c Composition) Total() int {
	n := 0
	for _, v := range c {
		n += v
	}
	return n
}

// Shoe is a multi-deck shoe with a cut card that triggers a reshuffle.
type Shoe struct {
	cards    []Card
	pos      int // index of the next card to deal
	numDecks int
	cutCard  int // deal position at/after which we reshuffle before the next round
	rng      *rand.Rand
}

// NewShoe builds a shoe of numDecks decks. penetration is the fraction of the
// shoe dealt before the cut card is reached (e.g. 0.75 = deal ~75%).
func NewShoe(numDecks int, penetration float64, rng *rand.Rand) *Shoe {
	if numDecks < 1 {
		numDecks = 1
	}
	if penetration <= 0 || penetration >= 1 {
		penetration = 0.75
	}
	s := &Shoe{numDecks: numDecks, rng: rng}
	s.build()
	s.cutCard = int(float64(len(s.cards)) * penetration)
	s.Shuffle()
	return s
}

func (s *Shoe) build() {
	s.cards = make([]Card, 0, s.numDecks*52)
	for d := 0; d < s.numDecks; d++ {
		for suit := Spades; suit <= Clubs; suit++ {
			for rank := Ace; rank <= King; rank++ {
				s.cards = append(s.cards, Card{Rank: rank, Suit: suit})
			}
		}
	}
}

// Shuffle randomizes the shoe and resets the deal position.
func (s *Shoe) Shuffle() {
	s.rng.Shuffle(len(s.cards), func(i, j int) {
		s.cards[i], s.cards[j] = s.cards[j], s.cards[i]
	})
	s.pos = 0
}

// Draw removes and returns the next card, reshuffling if the shoe runs dry.
func (s *Shoe) Draw() Card {
	if s.pos >= len(s.cards) {
		s.Shuffle()
	}
	c := s.cards[s.pos]
	s.pos++
	return c
}

// NeedsShuffle reports whether the cut card has been reached, meaning the shoe
// should be reshuffled before the next round.
func (s *Shoe) NeedsShuffle() bool { return s.pos >= s.cutCard }

// Remaining returns the number of cards left to be dealt.
func (s *Shoe) Remaining() int { return len(s.cards) - s.pos }

// DecksRemaining estimates the number of 52-card decks still in the shoe.
func (s *Shoe) DecksRemaining() float64 { return float64(s.Remaining()) / 52.0 }

// NumDecks returns how many decks make up the shoe.
func (s *Shoe) NumDecks() int { return s.numDecks }

// FullComposition returns the composition of a freshly built shoe (all cards,
// nothing dealt). Useful for reasoning about unseen cards.
func (s *Shoe) FullComposition() Composition {
	var c Composition
	c[0] = 4 * s.numDecks     // aces
	for i := 1; i <= 8; i++ { // ranks 2..9
		c[i] = 4 * s.numDecks
	}
	c[9] = 16 * s.numDecks // ten-valued (10, J, Q, K)
	return c
}

// RemainingComposition returns the composition of the cards still to be dealt.
func (s *Shoe) RemainingComposition() Composition {
	var c Composition
	for i := s.pos; i < len(s.cards); i++ {
		c[s.cards[i].compIndex()]++
	}
	return c
}
