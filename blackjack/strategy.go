package blackjack

// Advice is a basic-strategy recommendation. Best is the ideal play; Fallback
// is always a plain Hit or Stand to use when Best is not permitted (e.g. a
// double on three cards, or a split you cannot afford).
type Advice struct {
	Best     Action
	Fallback Action
	Note     string
}

// Resolve returns the recommended action limited to the legal set.
func (a Advice) Resolve(legal []Action) Action {
	if containsAction(legal, a.Best) {
		return a.Best
	}
	if containsAction(legal, a.Fallback) {
		return a.Fallback
	}
	if containsAction(legal, Stand) {
		return Stand
	}
	if containsAction(legal, Hit) {
		return Hit
	}
	return Stand
}

func containsAction(as []Action, a Action) bool {
	for _, x := range as {
		if x == a {
			return true
		}
	}
	return false
}

// upKey returns the dealer up-card value used by the strategy charts, with an
// Ace counted as 11 (so the range is 2..11).
func upKey(up Card) int {
	if up.Rank == Ace {
		return 11
	}
	return up.BaseValue()
}

// StrategyAdvice returns the basic-strategy advice for a hand against the
// dealer's up card under the given rules.
func StrategyAdvice(h *Hand, up Card, r Rules) Advice {
	uk := upKey(up)
	total, soft := h.Total()
	twoCards := len(h.Cards) == 2 && !h.Doubled

	totalAdvice := func() Advice {
		if soft {
			return softAdvice(total, uk, r)
		}
		return hardAdvice(total, uk, r)
	}

	// Pair splitting decisions come first on a fresh two-card hand.
	if twoCards && h.IsPair() {
		pv := h.Cards[0].BaseValue()
		// Known exception: a pair of 8s vs an Ace is a surrender in H17 games.
		if pv == 8 && uk == 11 && r.HitSoft17 && r.AllowSurrender && !h.FromSplit {
			return Advice{Best: Surrender, Fallback: Split, Note: "16 vs Ace: surrender if allowed, otherwise split 8s"}
		}
		if shouldSplit(pv, uk, r) {
			ta := totalAdvice()
			return Advice{Best: Split, Fallback: ta.plain(), Note: splitNote(pv)}
		}
		// Not a split; fall through and play the total (handles 5s, 10s, etc.).
	}

	// Late surrender on the opening two cards of an unsplit hard hand.
	if twoCards && !h.FromSplit && !soft && r.AllowSurrender && surrenderHard(total, uk, r) {
		return Advice{Best: Surrender, Fallback: Hit, Note: "too weak to play, too likely to lose: surrender"}
	}

	return totalAdvice()
}

// Recommend returns the strategy action limited to the legal set, plus a note.
func Recommend(h *Hand, up Card, r Rules, bankroll, handCount int) (Action, string) {
	adv := StrategyAdvice(h, up, r)
	legal := LegalActions(h, r, bankroll, handCount)
	return adv.Resolve(legal), adv.Note
}

// plain reduces advice to a Hit or Stand (used as a split fallback).
func (a Advice) plain() Action {
	if a.Best == Hit || a.Best == Stand {
		return a.Best
	}
	return a.Fallback
}

func shouldSplit(pv, up int, r Rules) bool {
	das := r.DoubleAfterSplit
	switch pv {
	case 11: // aces
		return true
	case 10:
		return false
	case 9:
		return (up >= 2 && up <= 6) || up == 8 || up == 9
	case 8:
		return true
	case 7:
		return up >= 2 && up <= 7
	case 6:
		if das {
			return up >= 2 && up <= 6
		}
		return up >= 3 && up <= 6
	case 5:
		return false
	case 4:
		return das && (up == 5 || up == 6)
	case 3, 2:
		if das {
			return up >= 2 && up <= 7
		}
		return up >= 4 && up <= 7
	}
	return false
}

func surrenderHard(total, up int, r Rules) bool {
	switch total {
	case 16:
		return up == 9 || up == 10 || up == 11
	case 15:
		if up == 10 {
			return true
		}
		return up == 11 && r.HitSoft17
	case 17:
		return up == 11 && r.HitSoft17
	}
	return false
}

func hardAdvice(total, up int, r Rules) Advice {
	hit := Advice{Best: Hit, Fallback: Hit, Note: "hit"}
	stand := Advice{Best: Stand, Fallback: Stand, Note: "stand"}
	dbl := func(note string) Advice { return Advice{Best: Double, Fallback: Hit, Note: note} }

	switch {
	case total <= 8:
		return Advice{Best: Hit, Fallback: Hit, Note: "low total — no bust risk, always hit"}
	case total == 9:
		if up >= 3 && up <= 6 {
			return dbl("9 vs a weak dealer card — double down")
		}
		return hit
	case total == 10:
		if up >= 2 && up <= 9 {
			return dbl("10 beats most dealer cards — double down")
		}
		return hit
	case total == 11:
		if up <= 10 {
			return dbl("11 — the classic double down")
		}
		if r.HitSoft17 {
			return dbl("11 vs Ace — double in an H17 game")
		}
		return Advice{Best: Hit, Fallback: Hit, Note: "11 vs Ace — just hit (S17)"}
	case total == 12:
		if up >= 4 && up <= 6 {
			return Advice{Best: Stand, Fallback: Stand, Note: "let the weak dealer bust — stand"}
		}
		return Advice{Best: Hit, Fallback: Hit, Note: "12 vs a strong card — hit"}
	case total >= 13 && total <= 16:
		if up >= 2 && up <= 6 {
			return Advice{Best: Stand, Fallback: Stand, Note: "stiff hand vs weak dealer — stand and hope for a bust"}
		}
		return Advice{Best: Hit, Fallback: Hit, Note: "stiff hand vs strong dealer — you must hit"}
	default: // 17..21
		return stand
	}
}

func softAdvice(total, up int, r Rules) Advice {
	if total <= 12 { // e.g. a lone A,A being played out rather than split
		return Advice{Best: Hit, Fallback: Hit, Note: "hit"}
	}
	dblHit := func(note string) Advice { return Advice{Best: Double, Fallback: Hit, Note: note} }
	dblStand := func(note string) Advice { return Advice{Best: Double, Fallback: Stand, Note: note} }
	stand := Advice{Best: Stand, Fallback: Stand, Note: "stand"}
	hit := Advice{Best: Hit, Fallback: Hit, Note: "hit"}

	switch total {
	case 13, 14: // A2, A3
		if up == 5 || up == 6 {
			return dblHit("soft hand vs a bust card — double, otherwise hit")
		}
		return hit
	case 15, 16: // A4, A5
		if up >= 4 && up <= 6 {
			return dblHit("soft hand vs a bust card — double, otherwise hit")
		}
		return hit
	case 17: // A6
		if up >= 3 && up <= 6 {
			return dblHit("soft 17 vs a weak card — double, otherwise hit")
		}
		return hit
	case 18: // A7
		switch {
		case up == 2:
			if r.HitSoft17 {
				return dblStand("soft 18 vs 2 — double if allowed, else stand (H17)")
			}
			return stand
		case up >= 3 && up <= 6:
			return dblStand("soft 18 vs weak card — double if allowed, else stand")
		case up == 7 || up == 8:
			return stand
		default: // 9, 10, A
			return hit
		}
	case 19: // A8
		if up == 6 && r.HitSoft17 {
			return dblStand("soft 19 vs 6 — double if allowed, else stand (H17)")
		}
		return stand
	default: // 20, 21
		return stand
	}
}

func splitNote(pv int) string {
	switch pv {
	case 11:
		return "always split Aces — two chances at 21"
	case 8:
		return "always split 8s — turn a bad 16 into two fresh hands"
	default:
		return "favorable split vs this dealer card"
	}
}
