package blackjack

import (
	"errors"
	"math/rand"
)

// Game holds the full table state for a session.
type Game struct {
	Rules   Rules
	Shoe    *Shoe
	Rng     *rand.Rand
	Players []*Player
	Human   *Player
	Dealer  *Hand

	RunningCount int
	Round        int

	holeRevealed bool
}

// NewGame builds a table with the human seat plus numBots bot seats. seed makes
// the shuffle reproducible; pass a time-based seed for a fresh game.
func NewGame(rules Rules, humanName string, bankroll, baseBet, numBots int, seed int64) *Game {
	rng := rand.New(rand.NewSource(seed))
	g := &Game{
		Rules: rules,
		Shoe:  NewShoe(rules.NumDecks, rules.Penetration, rng),
		Rng:   rng,
	}
	human := newPlayer(humanName, false, bankroll, baseBet)
	g.Players = append(g.Players, human)
	g.Human = human

	if numBots > len(botRoster) {
		numBots = len(botRoster)
	}
	for i := 0; i < numBots; i++ {
		entry := botRoster[i]
		base := baseBet
		switch entry.Profile.Style {
		case StyleCautious:
			base = rules.MinBet
		case StyleAggressive:
			base = baseBet * 2
			if base < rules.MinBet {
				base = rules.MinBet
			}
		}
		pl := newPlayer(entry.Name, true, bankroll, base)
		prof := entry.Profile
		pl.Bot = &prof
		g.Players = append(g.Players, pl)
	}
	return g
}

// BeginRound clears the table and reshuffles if the cut card was reached.
// It reports whether a reshuffle happened.
func (g *Game) BeginRound() bool {
	shuffled := false
	if g.Shoe.NeedsShuffle() {
		g.Shoe.Shuffle()
		g.RunningCount = 0
		shuffled = true
	}
	for _, p := range g.Players {
		p.Hands = nil
	}
	g.Dealer = nil
	g.holeRevealed = false
	g.Round++
	return shuffled
}

// SeatBet places the player's opening wager and creates their hand.
func (g *Game) SeatBet(p *Player, amount int) error {
	if amount < g.Rules.MinBet {
		return errors.New("below table minimum")
	}
	if amount > g.Rules.MaxBet {
		amount = g.Rules.MaxBet
	}
	if !p.CanBet(amount) {
		return errors.New("insufficient bankroll")
	}
	p.Bankroll -= amount
	p.Hands = []*Hand{{Bet: amount}}
	return nil
}

func (g *Game) drawCounted() Card {
	c := g.Shoe.Draw()
	g.RunningCount += c.HiLo()
	return c
}

// Deal deals the opening two cards to every seated player and the dealer.
func (g *Game) Deal() {
	for _, p := range g.Players {
		if len(p.Hands) > 0 {
			p.Hands[0].Cards = append(p.Hands[0].Cards, g.drawCounted())
		}
	}
	g.Dealer = &Hand{}
	g.Dealer.Cards = append(g.Dealer.Cards, g.drawCounted()) // up card

	for _, p := range g.Players {
		if len(p.Hands) > 0 {
			p.Hands[0].Cards = append(p.Hands[0].Cards, g.drawCounted())
		}
	}
	g.Dealer.Cards = append(g.Dealer.Cards, g.Shoe.Draw()) // hole card, not counted yet
}

// DealerUp returns the dealer's face-up card.
func (g *Game) DealerUp() Card { return g.Dealer.Cards[0] }

// DealerPeeks reports whether the dealer checks the hole card for a natural
// (only when the up card is an Ace or a ten-valued card).
func (g *Game) DealerPeeks() bool {
	up := g.DealerUp()
	return up.Rank == Ace || up.BaseValue() == 10
}

// DealerHasBlackjack reports whether the dealer holds a natural.
func (g *Game) DealerHasBlackjack() bool { return g.Dealer.IsBlackjack() }

// DealerShowsAce reports whether the up card is an Ace (insurance is offered).
func (g *Game) DealerShowsAce() bool { return g.DealerUp().Rank == Ace }

// RevealHole exposes the dealer's hole card and folds it into the count once.
func (g *Game) RevealHole() {
	if !g.holeRevealed && len(g.Dealer.Cards) > 1 {
		g.RunningCount += g.Dealer.Cards[1].HiLo()
		g.holeRevealed = true
	}
}

// HoleRevealed reports whether the hole card is exposed.
func (g *Game) HoleRevealed() bool { return g.holeRevealed }

// BuyInsurance places an insurance side bet (capped at half the main bet).
func (g *Game) BuyInsurance(p *Player, h *Hand, amount int) error {
	max := h.Bet / 2
	if amount <= 0 {
		return nil
	}
	if amount > max {
		amount = max
	}
	if !p.CanBet(amount) {
		return errors.New("insufficient bankroll for insurance")
	}
	p.Bankroll -= amount
	h.Insurance = amount
	return nil
}

// Hit draws one card into the hand and returns it.
func (g *Game) Hit(h *Hand) Card {
	c := g.drawCounted()
	h.Cards = append(h.Cards, c)
	if h.IsBust() || h.Value() >= 21 {
		h.Done = true
	}
	return c
}

// Stand ends action on the hand.
func (g *Game) Stand(h *Hand) { h.Done = true }

// Double doubles the wager, draws exactly one card, and ends the hand.
func (g *Game) Double(p *Player, h *Hand) (Card, error) {
	if !p.CanBet(h.Bet) {
		return Card{}, errors.New("cannot afford to double")
	}
	p.Bankroll -= h.Bet
	h.Bet *= 2
	c := g.drawCounted()
	h.Cards = append(h.Cards, c)
	h.Doubled = true
	h.Done = true
	return c, nil
}

// Surrender forfeits the hand for half the bet back.
func (g *Game) Surrender(h *Hand) {
	h.Surrendered = true
	h.Done = true
}

// Split divides a pair (at index hi in the player's hands) into two hands, deals
// a card to each, and inserts the new hand right after the original.
func (g *Game) Split(p *Player, hi int) error {
	h := p.Hands[hi]
	if !h.IsPair() {
		return errors.New("not a pair")
	}
	if !p.CanBet(h.Bet) {
		return errors.New("cannot afford to split")
	}
	if len(p.Hands) >= g.Rules.MaxSplitHands {
		return errors.New("maximum split hands reached")
	}
	p.Bankroll -= h.Bet

	moved := h.Cards[1]
	isAces := h.Cards[0].Rank == Ace
	h.Cards = h.Cards[:1]
	h.FromSplit = true

	nh := &Hand{Cards: []Card{moved}, Bet: h.Bet, FromSplit: true}

	h.Cards = append(h.Cards, g.drawCounted())
	nh.Cards = append(nh.Cards, g.drawCounted())

	if isAces {
		// Split aces receive one card each and cannot act further.
		h.SplitAces, nh.SplitAces = true, true
		h.Done, nh.Done = true, true
	}

	// Insert nh immediately after hi.
	p.Hands = append(p.Hands, nil)
	copy(p.Hands[hi+2:], p.Hands[hi+1:])
	p.Hands[hi+1] = nh
	return nil
}

// PlayDealer reveals the hole card and draws for the dealer per the house rules,
// but only if at least one player hand still needs a comparison.
func (g *Game) PlayDealer() {
	g.RevealHole()

	live := false
	for _, p := range g.Players {
		for _, h := range p.Hands {
			if !h.IsBust() && !h.Surrendered && !h.IsBlackjack() {
				live = true
			}
		}
	}
	if !live {
		return
	}

	for {
		total, soft := g.Dealer.Total()
		if total > 21 || total >= 18 {
			break
		}
		if total == 17 {
			if soft && g.Rules.HitSoft17 {
				g.Dealer.Cards = append(g.Dealer.Cards, g.drawCounted())
				continue
			}
			break
		}
		g.Dealer.Cards = append(g.Dealer.Cards, g.drawCounted())
	}
}

// Settle resolves every player hand against the dealer, paying out and updating
// statistics. Call after PlayDealer (or after revealing a dealer blackjack).
func (g *Game) Settle() {
	dbj := g.Dealer.IsBlackjack()
	dealerVal := g.Dealer.Value()
	dealerBust := dealerVal > 21

	for _, p := range g.Players {
		for _, h := range p.Hands {
			g.settleHand(p, h, dbj, dealerVal, dealerBust)
		}
		p.recordPeak()
	}
}

func (g *Game) settleHand(p *Player, h *Hand, dbj bool, dealerVal int, dealerBust bool) {
	p.HandsPlayed++

	// Insurance side bet resolves first.
	if h.Insurance > 0 && dbj {
		p.Bankroll += h.Insurance * 3 // stake back + 2:1 winnings
	}

	bet := h.Bet
	switch {
	case h.Surrendered:
		refund := bet / 2
		p.Bankroll += refund
		h.Outcome = Surrendered
		h.Payout = refund - bet
		p.HandsLost++

	case h.IsBlackjack() && !dbj:
		win := g.Rules.BlackjackPayout(bet)
		p.Bankroll += bet + win
		h.Outcome = Blackjack
		h.Payout = win
		p.HandsWon++
		p.Blackjacks++

	case dbj:
		if h.IsBlackjack() {
			p.Bankroll += bet
			h.Outcome = Push
			h.Payout = 0
			p.HandsPushed++
		} else {
			h.Outcome = DealerBlackjack
			h.Payout = -bet
			p.HandsLost++
		}

	case h.IsBust():
		h.Outcome = Loss
		h.Payout = -bet
		p.HandsLost++

	default:
		pv := h.Value()
		switch {
		case dealerBust || pv > dealerVal:
			p.Bankroll += bet * 2
			h.Outcome = Win
			h.Payout = bet
			p.HandsWon++
		case pv == dealerVal:
			p.Bankroll += bet
			h.Outcome = Push
			h.Payout = 0
			p.HandsPushed++
		default:
			h.Outcome = Loss
			h.Payout = -bet
			p.HandsLost++
		}
	}
}

// TrueCount returns the Hi-Lo true count (running count per deck remaining).
func (g *Game) TrueCount() float64 {
	decks := g.Shoe.DecksRemaining()
	if decks < 0.5 {
		decks = 0.5
	}
	return float64(g.RunningCount) / decks
}

// UnseenComposition returns the composition of all cards unknown to the player:
// the undealt shoe plus the dealer's hidden hole card. This is the basis for the
// odds shown in learning mode.
func (g *Game) UnseenComposition() Composition {
	comp := g.Shoe.RemainingComposition()
	if g.Dealer != nil && len(g.Dealer.Cards) > 1 && !g.holeRevealed {
		comp[g.Dealer.Cards[1].compIndex()]++
	}
	return comp
}

// AnyPlayerActive reports whether at least one seat has a live hand to play.
func (g *Game) AnyPlayerActive() bool {
	for _, p := range g.Players {
		for _, h := range p.Hands {
			if h.CanAct() {
				return true
			}
		}
	}
	return false
}
