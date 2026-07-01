package blackjack

import (
	"math"
	"math/rand"
	"testing"
)

func card(r Rank, s Suit) Card { return Card{Rank: r, Suit: s} }

func mkHand(cards ...Card) *Hand { return &Hand{Cards: cards, Bet: 10} }

func TestShoeIntegrity(t *testing.T) {
	rng := rand.New(rand.NewSource(1))
	s := NewShoe(6, 0.75, rng)
	if got := len(s.cards); got != 6*52 {
		t.Fatalf("shoe size = %d, want %d", got, 6*52)
	}
	comp := s.RemainingComposition()
	if comp.Total() != 6*52 {
		t.Fatalf("remaining total = %d, want %d", comp.Total(), 6*52)
	}
	if comp[0] != 24 { // 4 aces * 6 decks
		t.Errorf("aces = %d, want 24", comp[0])
	}
	if comp[9] != 96 { // 16 ten-valued * 6 decks
		t.Errorf("tens = %d, want 96", comp[9])
	}
	// Drawing all cards then one more should reshuffle without panic.
	for i := 0; i < 6*52+1; i++ {
		s.Draw()
	}
}

func TestHandTotals(t *testing.T) {
	cases := []struct {
		name  string
		cards []Card
		total int
		soft  bool
	}{
		{"A+6 soft 17", []Card{card(Ace, Spades), card(Six, Hearts)}, 17, true},
		{"A+6+10 hard 17", []Card{card(Ace, Spades), card(Six, Hearts), card(Ten, Clubs)}, 17, false},
		{"A+A soft 12", []Card{card(Ace, Spades), card(Ace, Hearts)}, 12, true},
		{"K+Q hard 20", []Card{card(King, Spades), card(Queen, Hearts)}, 20, false},
		{"A+K blackjack", []Card{card(Ace, Spades), card(King, Hearts)}, 21, true},
		{"10+6+9 bust", []Card{card(Ten, Spades), card(Six, Hearts), card(Nine, Clubs)}, 25, false},
		{"A+A+9 soft 21", []Card{card(Ace, Spades), card(Ace, Hearts), card(Nine, Clubs)}, 21, true},
	}
	for _, c := range cases {
		total, soft := handTotal(c.cards)
		if total != c.total || soft != c.soft {
			t.Errorf("%s: got (%d,%v), want (%d,%v)", c.name, total, soft, c.total, c.soft)
		}
	}
}

func TestBlackjackDetection(t *testing.T) {
	bj := mkHand(card(Ace, Spades), card(King, Hearts))
	if !bj.IsBlackjack() {
		t.Error("A+K should be blackjack")
	}
	notBJ := mkHand(card(Ace, Spades), card(Five, Hearts), card(Five, Clubs))
	if notBJ.IsBlackjack() {
		t.Error("three-card 21 is not a blackjack")
	}
	split := &Hand{Cards: []Card{card(Ace, Spades), card(King, Hearts)}, FromSplit: true}
	if split.IsBlackjack() {
		t.Error("21 after split is not a blackjack")
	}
}

func TestBasicStrategyKnownPlays(t *testing.T) {
	r := DefaultRules() // H17, DAS, surrender allowed
	cases := []struct {
		name string
		hand *Hand
		up   Card
		want Action
	}{
		{"hard 16 vs 10 -> surrender", mkHand(card(Ten, Spades), card(Six, Hearts)), card(Ten, Clubs), Surrender},
		{"hard 12 vs 6 -> stand", mkHand(card(Seven, Spades), card(Five, Hearts)), card(Six, Clubs), Stand},
		{"hard 12 vs 2 -> hit", mkHand(card(Seven, Spades), card(Five, Hearts)), card(Two, Clubs), Hit},
		{"hard 11 vs 10 -> double", mkHand(card(Six, Spades), card(Five, Hearts)), card(Ten, Clubs), Double},
		{"hard 9 vs 4 -> double", mkHand(card(Five, Spades), card(Four, Hearts)), card(Four, Clubs), Double},
		{"hard 13 vs 2 -> stand", mkHand(card(Nine, Spades), card(Four, Hearts)), card(Two, Clubs), Stand},
		{"soft 18 vs 9 -> hit", mkHand(card(Ace, Spades), card(Seven, Hearts)), card(Nine, Clubs), Hit},
		{"soft 18 vs 6 -> double", mkHand(card(Ace, Spades), card(Seven, Hearts)), card(Six, Clubs), Double},
		{"soft 13 vs 6 -> double", mkHand(card(Ace, Spades), card(Two, Hearts)), card(Six, Clubs), Double},
		{"pair 8s vs 6 -> split", mkHand(card(Eight, Spades), card(Eight, Hearts)), card(Six, Clubs), Split},
		{"pair 8s vs A -> surrender (H17)", mkHand(card(Eight, Spades), card(Eight, Hearts)), card(Ace, Clubs), Surrender},
		{"pair 10s vs 6 -> stand", mkHand(card(Ten, Spades), card(Queen, Hearts)), card(Six, Clubs), Stand},
		{"pair aces -> split", mkHand(card(Ace, Spades), card(Ace, Hearts)), card(Seven, Clubs), Split},
		{"pair 9s vs 7 -> stand", mkHand(card(Nine, Spades), card(Nine, Hearts)), card(Seven, Clubs), Stand},
		{"pair 9s vs 9 -> split", mkHand(card(Nine, Spades), card(Nine, Hearts)), card(Nine, Clubs), Split},
		{"pair 5s vs 6 -> double (as 10)", mkHand(card(Five, Spades), card(Five, Hearts)), card(Six, Clubs), Double},
		{"hard 17 vs 10 -> stand", mkHand(card(Ten, Spades), card(Seven, Hearts)), card(Ten, Clubs), Stand},
	}
	for _, c := range cases {
		got := StrategyAdvice(c.hand, c.up, r).Best
		if got != c.want {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
}

func TestBasicStrategyNoSurrender(t *testing.T) {
	r := DefaultRules()
	r.AllowSurrender = false
	// hard 16 vs 10 with no surrender -> hit
	got := StrategyAdvice(mkHand(card(Ten, Spades), card(Six, Hearts)), card(Ten, Clubs), r).Best
	if got != Hit {
		t.Errorf("16 vs 10 no-surrender: got %v, want Hit", got)
	}
}

func TestDealerOutcomesDistribution(t *testing.T) {
	rng := rand.New(rand.NewSource(2))
	s := NewShoe(1, 0.75, rng)
	comp := s.RemainingComposition()
	r := DefaultRules()

	for _, up := range []Card{card(Six, Spades), card(Ten, Spades), card(Ace, Spades)} {
		unseen := comp
		unseen[up.compIndex()]-- // remove the up card from the pool
		dist, bj := DealerOutcomes(up, unseen, r)
		sum := bj
		for _, p := range dist {
			sum += p * (1 - bj)
		}
		if math.Abs(sum-1) > 1e-9 {
			t.Errorf("up %v: probabilities sum to %v, want 1", up, sum)
		}
		if up.Rank == Six && dist[5] < 0.30 { // dealer busts a lot showing 6
			t.Errorf("dealer bust vs 6 = %v, expected > 0.30", dist[5])
		}
	}
}

func TestBustIfHit(t *testing.T) {
	rng := rand.New(rand.NewSource(3))
	s := NewShoe(6, 0.75, rng)
	comp := s.RemainingComposition()

	// Soft hands never bust on one card.
	if p := BustIfHit(mkHand(card(Ace, Spades), card(Six, Hearts)), comp); p != 0 {
		t.Errorf("soft 17 bust prob = %v, want 0", p)
	}
	// Totals <= 11 never bust.
	if p := BustIfHit(mkHand(card(Five, Spades), card(Six, Hearts)), comp); p != 0 {
		t.Errorf("hard 11 bust prob = %v, want 0", p)
	}
	// Hard 20 busts on almost everything (only an Ace survives).
	if p := BustIfHit(mkHand(card(Ten, Spades), card(King, Hearts)), comp); p < 0.9 {
		t.Errorf("hard 20 bust prob = %v, want > 0.9", p)
	}
}

func TestSettlementScenarios(t *testing.T) {
	g := NewGame(DefaultRules(), "Test", 1000, 10, 0, 42)
	p := g.Human

	// Player blackjack vs dealer 20 -> pays 3:2.
	p.Bankroll = 1000
	p.Hands = []*Hand{{Cards: []Card{card(Ace, Spades), card(King, Hearts)}, Bet: 10}}
	g.Dealer = &Hand{Cards: []Card{card(Ten, Clubs), card(Ten, Diamonds)}}
	g.Settle()
	if p.Hands[0].Outcome != Blackjack || p.Hands[0].Payout != 15 {
		t.Errorf("blackjack payout: outcome=%v payout=%d, want Blackjack/15", p.Hands[0].Outcome, p.Hands[0].Payout)
	}
	if p.Bankroll != 1000+10+15 {
		t.Errorf("bankroll after blackjack = %d, want %d", p.Bankroll, 1025)
	}

	// Player bust -> loss (bet already off the bankroll).
	p.Bankroll = 990 // 10 already wagered
	p.Hands = []*Hand{{Cards: []Card{card(Ten, Spades), card(Six, Hearts), card(King, Clubs)}, Bet: 10}}
	g.Dealer = &Hand{Cards: []Card{card(Ten, Clubs), card(Seven, Diamonds)}}
	g.Settle()
	if p.Hands[0].Outcome != Loss || p.Bankroll != 990 {
		t.Errorf("bust: outcome=%v bankroll=%d, want Loss/990", p.Hands[0].Outcome, p.Bankroll)
	}

	// Push.
	p.Bankroll = 990
	p.Hands = []*Hand{{Cards: []Card{card(Ten, Spades), card(Nine, Hearts)}, Bet: 10}}
	g.Dealer = &Hand{Cards: []Card{card(Ten, Clubs), card(Nine, Diamonds)}}
	g.Settle()
	if p.Hands[0].Outcome != Push || p.Bankroll != 1000 {
		t.Errorf("push: outcome=%v bankroll=%d, want Push/1000", p.Hands[0].Outcome, p.Bankroll)
	}
}

func TestInsuranceAndEvenMoney(t *testing.T) {
	g := NewGame(DefaultRules(), "Test", 1000, 10, 0, 42)
	p := g.Human

	// Normal hand + insurance, dealer has blackjack: main bet lost, insurance
	// pays 2:1, so the round nets zero.
	p.Bankroll = 1000
	g.SeatBet(p, 10) // 990
	h := p.Hands[0]
	h.Cards = []Card{card(Ten, Spades), card(Seven, Hearts)}
	g.BuyInsurance(p, h, 5) // 985
	g.Dealer = &Hand{Cards: []Card{card(Ace, Clubs), card(King, Diamonds)}}
	g.Settle()
	if p.Bankroll != 1000 {
		t.Errorf("insurance vs dealer BJ: bankroll = %d, want 1000 (net 0)", p.Bankroll)
	}

	// Player blackjack, takes insurance ("even money"), dealer also has blackjack:
	// main pushes, insurance pays, net = +bet.
	p.Bankroll = 1000
	g.SeatBet(p, 10) // 990
	h = p.Hands[0]
	h.Cards = []Card{card(Ace, Spades), card(King, Hearts)}
	g.BuyInsurance(p, h, 5) // 985
	g.Dealer = &Hand{Cards: []Card{card(Ace, Clubs), card(Queen, Diamonds)}}
	g.Settle()
	if p.Bankroll != 1010 {
		t.Errorf("even money vs dealer BJ: bankroll = %d, want 1010 (net +10)", p.Bankroll)
	}

	// Player blackjack, takes insurance, dealer does NOT have blackjack:
	// blackjack pays 3:2 (+15) but insurance is lost (-5), net = +10 (even money).
	p.Bankroll = 1000
	g.SeatBet(p, 10) // 990
	h = p.Hands[0]
	h.Cards = []Card{card(Ace, Spades), card(King, Hearts)}
	g.BuyInsurance(p, h, 5) // 985
	g.Dealer = &Hand{Cards: []Card{card(Ace, Clubs), card(Nine, Diamonds), card(Nine, Spades)}}
	g.Settle()
	if p.Bankroll != 1010 {
		t.Errorf("even money vs no dealer BJ: bankroll = %d, want 1010 (net +10)", p.Bankroll)
	}
}

func TestSurrenderRefund(t *testing.T) {
	g := NewGame(DefaultRules(), "Test", 1000, 10, 0, 1)
	p := g.Human
	p.Bankroll = 1000
	g.SeatBet(p, 20) // 980
	h := p.Hands[0]
	h.Cards = []Card{card(Ten, Spades), card(Six, Hearts)}
	g.Surrender(h)
	g.Dealer = &Hand{Cards: []Card{card(Ten, Clubs), card(Eight, Diamonds)}}
	g.Settle()
	if p.Bankroll != 990 { // half of the 20 bet returned
		t.Errorf("surrender: bankroll = %d, want 990", p.Bankroll)
	}
	if h.Outcome != Surrendered {
		t.Errorf("surrender outcome = %v, want Surrendered", h.Outcome)
	}
}

// TestFullRoundsSmoke plays many automated rounds using basic strategy for the
// human and bots for the rest, verifying the engine never panics, never lets a
// bankroll go negative, and keeps per-hand statistics consistent.
func TestFullRoundsSmoke(t *testing.T) {
	g := NewGame(DefaultRules(), "Auto", 100000, 10, 4, 7)

	for round := 0; round < 3000; round++ {
		g.BeginRound()
		anyBet := false
		for _, p := range g.Players {
			bet := p.BaseBet
			if p.IsBot {
				bet = p.Bot.DecideBet(p, g.Rules, g.TrueCount(), g.Rng)
			}
			if p.CanBet(bet) && bet >= g.Rules.MinBet {
				if err := g.SeatBet(p, bet); err != nil {
					t.Fatalf("seat bet: %v", err)
				}
				anyBet = true
			}
		}
		if !anyBet {
			continue
		}
		g.Deal()

		// Insurance / dealer blackjack handling.
		if g.DealerPeeks() && g.DealerHasBlackjack() {
			g.RevealHole()
			g.Settle()
			checkBankrolls(t, g)
			continue
		}

		// Player turns.
		for _, p := range g.Players {
			for hi := 0; hi < len(p.Hands); hi++ {
				h := p.Hands[hi]
				guard := 0
				for h.CanAct() {
					guard++
					if guard > 25 {
						t.Fatalf("action loop did not terminate for %s", p.Name)
					}
					var act Action
					if p.IsBot {
						act = p.Bot.DecideAction(h, g.DealerUp(), g.Rules, p.Bankroll, len(p.Hands), g.TrueCount(), g.Rng)
					} else {
						act, _ = Recommend(h, g.DealerUp(), g.Rules, p.Bankroll, len(p.Hands))
					}
					switch act {
					case Hit:
						g.Hit(h)
					case Stand:
						g.Stand(h)
					case Double:
						if _, err := g.Double(p, h); err != nil {
							g.Hit(h)
						}
					case Split:
						if err := g.Split(p, hi); err != nil {
							g.Stand(h)
						}
					case Surrender:
						g.Surrender(h)
					}
				}
			}
		}

		g.PlayDealer()
		g.Settle()
		checkBankrolls(t, g)
	}

	// Statistics must be internally consistent.
	for _, p := range g.Players {
		if p.HandsWon+p.HandsLost+p.HandsPushed != p.HandsPlayed {
			t.Errorf("%s: won+lost+pushed (%d) != played (%d)",
				p.Name, p.HandsWon+p.HandsLost+p.HandsPushed, p.HandsPlayed)
		}
	}
}

// TestHouseEdgeReasonable plays a large number of heads-up hands with perfect
// basic strategy and confirms the return lands in a realistic band. A grossly
// wrong payout (e.g. inverted odds) would push the edge far outside it.
func TestHouseEdgeReasonable(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping statistical test in -short mode")
	}
	g := NewGame(DefaultRules(), "Auto", 1_000_000_000, 10, 0, 12345)
	var wagered, net int64

	for round := 0; round < 200000; round++ {
		g.BeginRound()
		if !g.Human.CanBet(10) {
			break
		}
		g.SeatBet(g.Human, 10)
		g.Deal()

		if g.DealerPeeks() && g.DealerHasBlackjack() {
			g.RevealHole()
			g.Settle()
		} else {
			p := g.Human
			for hi := 0; hi < len(p.Hands); hi++ {
				h := p.Hands[hi]
				for h.CanAct() {
					act, _ := Recommend(h, g.DealerUp(), g.Rules, p.Bankroll, len(p.Hands))
					switch act {
					case Hit:
						g.Hit(h)
					case Stand:
						g.Stand(h)
					case Double:
						if _, err := g.Double(p, h); err != nil {
							g.Hit(h)
						}
					case Split:
						if err := g.Split(p, hi); err != nil {
							g.Stand(h)
						}
					case Surrender:
						g.Surrender(h)
					}
				}
			}
			g.PlayDealer()
			g.Settle()
		}

		for _, h := range g.Human.Hands {
			wagered += int64(h.Bet)
			net += int64(h.Payout)
		}
	}

	edge := float64(net) / float64(wagered) * 100
	t.Logf("played, wagered=%d net=%d, return=%.3f%%", wagered, net, edge)
	if edge < -3.0 || edge > 1.0 {
		t.Errorf("house edge %.3f%% is outside the realistic band [-3%%, +1%%]", edge)
	}
}

func checkBankrolls(t *testing.T, g *Game) {
	t.Helper()
	for _, p := range g.Players {
		if p.Bankroll < 0 {
			t.Fatalf("%s bankroll went negative: %d", p.Name, p.Bankroll)
		}
	}
}
