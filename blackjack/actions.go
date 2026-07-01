package blackjack

// Action is a decision a player can make on a hand.
type Action int

const (
	Hit Action = iota
	Stand
	Double
	Split
	Surrender
)

func (a Action) String() string {
	switch a {
	case Hit:
		return "Hit"
	case Stand:
		return "Stand"
	case Double:
		return "Double"
	case Split:
		return "Split"
	case Surrender:
		return "Surrender"
	}
	return "?"
}

// Key returns the single-letter input key for the action.
func (a Action) Key() string {
	switch a {
	case Hit:
		return "h"
	case Stand:
		return "s"
	case Double:
		return "d"
	case Split:
		return "p"
	case Surrender:
		return "r"
	}
	return "?"
}

// Explain returns a short human description of the action.
func (a Action) Explain() string {
	switch a {
	case Hit:
		return "take another card"
	case Stand:
		return "keep your total, end your turn"
	case Double:
		return "double your bet, take exactly one card"
	case Split:
		return "split the pair into two hands"
	case Surrender:
		return "forfeit half your bet, end the hand"
	}
	return ""
}

// LegalActions returns the actions available for a hand given the table rules,
// the player's bankroll, and how many hands they already hold.
func LegalActions(h *Hand, r Rules, bankroll, handCount int) []Action {
	if !h.CanAct() {
		return nil
	}
	acts := []Action{Hit, Stand}

	firstDecision := len(h.Cards) == 2 && !h.Doubled
	canAfford := bankroll >= h.Bet

	// Split hands from aces are frozen after the single draw.
	if h.SplitAces {
		return nil
	}

	if firstDecision {
		// Double down.
		doubleOK := canAfford
		if !r.DoubleAnyTwo {
			v := h.Value()
			doubleOK = doubleOK && v >= 9 && v <= 11 && !h.IsSoft()
		}
		if h.FromSplit && !r.DoubleAfterSplit {
			doubleOK = false
		}
		if doubleOK {
			acts = append(acts, Double)
		}

		// Split.
		if h.IsPair() && canAfford && handCount < r.MaxSplitHands {
			acts = append(acts, Split)
		}

		// Surrender: only on the opening two cards of an unsplit hand.
		if r.AllowSurrender && !h.FromSplit {
			acts = append(acts, Surrender)
		}
	}
	return acts
}

// ActionAllowed reports whether action a is in the legal set for the hand.
func ActionAllowed(a Action, h *Hand, r Rules, bankroll, handCount int) bool {
	for _, la := range LegalActions(h, r, bankroll, handCount) {
		if la == a {
			return true
		}
	}
	return false
}
