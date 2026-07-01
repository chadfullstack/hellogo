package blackjack

// handTotal computes the best blackjack total for a set of cards and reports
// whether the hand is soft (an Ace is still counted as 11).
func handTotal(cards []Card) (total int, soft bool) {
	aces := 0
	for _, c := range cards {
		total += c.BaseValue()
		if c.Rank == Ace {
			aces++
		}
	}
	// Aces start counted as 11; drop them to 1 while we would otherwise bust.
	softAces := aces
	for total > 21 && softAces > 0 {
		total -= 10
		softAces--
	}
	return total, softAces > 0
}

// Hand is a single playable hand belonging to a seat. A player may hold several
// hands at once after splitting.
type Hand struct {
	Cards []Card
	Bet   int

	Doubled     bool
	Surrendered bool
	Insurance   int // amount wagered on the insurance side bet

	FromSplit bool // this hand was produced by a split
	SplitAces bool // this hand came from splitting aces (draws one card only)
	Done      bool // no further actions allowed

	Outcome Outcome
	Payout  int // net chips won (+) or lost (-) once settled
}

// Value returns the hand's best total.
func (h *Hand) Value() int { v, _ := handTotal(h.Cards); return v }

// Total returns the best total and whether the hand is soft.
func (h *Hand) Total() (int, bool) { return handTotal(h.Cards) }

// IsSoft reports whether the hand currently counts an Ace as 11.
func (h *Hand) IsSoft() bool { _, soft := handTotal(h.Cards); return soft }

// IsBust reports whether the hand is over 21.
func (h *Hand) IsBust() bool { return h.Value() > 21 }

// IsBlackjack reports a natural 21: exactly two cards totaling 21, and not the
// result of a split.
func (h *Hand) IsBlackjack() bool {
	return !h.FromSplit && len(h.Cards) == 2 && h.Value() == 21
}

// IsPair reports whether the hand is two cards of equal blackjack value, which
// is what matters for splitting (e.g. K+10 is a splittable pair).
func (h *Hand) IsPair() bool {
	return len(h.Cards) == 2 && h.Cards[0].BaseValue() == h.Cards[1].BaseValue()
}

// PairRank returns the rank of the paired cards (only meaningful when IsPair).
func (h *Hand) PairRank() Rank {
	if len(h.Cards) == 0 {
		return 0
	}
	return h.Cards[0].Rank
}

// CanAct reports whether the hand can still take an action this round.
func (h *Hand) CanAct() bool {
	return !h.Done && !h.Surrendered && !h.IsBust() && h.Value() < 21
}
