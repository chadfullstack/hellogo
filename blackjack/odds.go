package blackjack

// addCard folds a card (given by its composition index) into a running total /
// soft-ace count, dropping aces from 11 to 1 as needed to avoid busting.
func addCard(total, aces, idx int) (int, int) {
	switch {
	case idx == 0: // ace
		total += 11
		aces++
	case idx == 9: // ten-valued
		total += 10
	default:
		total += idx + 1
	}
	for total > 21 && aces > 0 {
		total -= 10
		aces--
	}
	return total, aces
}

// dealerPlay returns the dealer's final-total distribution starting from a known
// (total, soft-ace count), drawing from comp under the dealer's fixed rules.
// The result is indexed [17,18,19,20,21,bust].
func dealerPlay(total, aces int, comp Composition, hitSoft17 bool) [6]float64 {
	var r [6]float64
	if total > 21 {
		r[5] = 1
		return r
	}
	soft := aces > 0
	stand := total >= 18 || (total == 17 && !(soft && hitSoft17))
	if stand && total >= 17 {
		r[total-17] = 1
		return r
	}
	n := comp.Total()
	if n == 0 {
		if total >= 17 {
			r[total-17] = 1
		} else {
			r[5] = 1
		}
		return r
	}
	for idx := 0; idx < 10; idx++ {
		c := comp[idx]
		if c == 0 {
			continue
		}
		p := float64(c) / float64(n)
		nc := comp
		nc[idx]--
		nt, na := addCard(total, aces, idx)
		sub := dealerPlay(nt, na, nc, hitSoft17)
		for i := 0; i < 6; i++ {
			r[i] += p * sub[i]
		}
	}
	return r
}

// DealerOutcomes returns the dealer's final-total distribution ([17,18,19,20,21,
// bust]) given the up card, drawing the hole card and subsequent cards from the
// unseen composition. The distribution is conditioned on the dealer NOT holding
// a natural (the state at every player decision after the peek). The second
// return value is the unconditional probability the dealer's peek reveals a
// natural blackjack.
func DealerOutcomes(up Card, unseen Composition, r Rules) ([6]float64, float64) {
	uIdx := up.compIndex()
	startTotal, startAces := addCard(0, 0, uIdx)

	var res [6]float64
	var bj float64
	n := unseen.Total()
	if n == 0 {
		return res, 0
	}
	for idx := 0; idx < 10; idx++ {
		c := unseen[idx]
		if c == 0 {
			continue
		}
		p := float64(c) / float64(n)
		// Natural blackjack: Ace up + ten hole, or ten up + Ace hole.
		if (uIdx == 0 && idx == 9) || (uIdx == 9 && idx == 0) {
			bj += p
			continue
		}
		nc := unseen
		nc[idx]--
		nt, na := addCard(startTotal, startAces, idx)
		sub := dealerPlay(nt, na, nc, r.HitSoft17)
		for i := 0; i < 6; i++ {
			res[i] += p * sub[i]
		}
	}
	if bj > 0 && bj < 1 {
		for i := range res {
			res[i] /= (1 - bj)
		}
	}
	return res, bj
}

// BustIfHit returns the probability the next card busts the hand. Soft hands and
// totals of 11 or less can never bust on a single card.
func BustIfHit(h *Hand, unseen Composition) float64 {
	total, soft := h.Total()
	if soft || total <= 11 {
		return 0
	}
	n := unseen.Total()
	if n == 0 {
		return 0
	}
	bust := 0
	for idx := 0; idx < 10; idx++ {
		v := idx + 1
		switch idx {
		case 0:
			v = 1 // an ace would be taken as 1, so it only busts a 21+
		case 9:
			v = 10
		}
		if total+v > 21 {
			bust += unseen[idx]
		}
	}
	return float64(bust) / float64(n)
}

// Odds bundles the probabilities shown in learning mode.
type Odds struct {
	PlayerTotal int
	PlayerSoft  bool
	BustIfHit   float64 // chance your next card busts you
	DealerBust  float64 // chance the dealer busts
	DealerBJ    float64 // chance the dealer's hole card makes a natural
	Dealer      [6]float64
	WinStand    float64 // chance you win if you stand right now
	PushStand   float64
	LoseStand   float64
}

// ComputeOdds evaluates the odds for a hand vs the dealer up card given the
// unseen-card composition.
func ComputeOdds(h *Hand, up Card, unseen Composition, r Rules) Odds {
	total, soft := h.Total()
	dealer, bj := DealerOutcomes(up, unseen, r)

	var win, push, lose float64
	for f := 17; f <= 21; f++ {
		p := dealer[f-17]
		switch {
		case f < total:
			win += p
		case f == total:
			push += p
		default:
			lose += p
		}
	}
	win += dealer[5] // dealer bust
	if total > 21 {
		win, push, lose = 0, 0, 1
	}

	return Odds{
		PlayerTotal: total,
		PlayerSoft:  soft,
		BustIfHit:   BustIfHit(h, unseen),
		DealerBust:  dealer[5],
		DealerBJ:    bj,
		Dealer:      dealer,
		WinStand:    win,
		PushStand:   push,
		LoseStand:   lose,
	}
}
