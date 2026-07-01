package blackjack

import "math/rand"

// BotStyle selects a bot's temperament.
type BotStyle int

const (
	StylePro        BotStyle = iota // perfect basic strategy, counts, spreads bets
	StyleAggressive                 // big bets, doubles down eagerly
	StyleCautious                   // small flat bets, avoids risky plays
	StyleWild                       // erratic bets and the occasional hunch
)

// BotProfile describes how a bot bets and plays.
type BotProfile struct {
	Style BotStyle
	Blurb string
}

// botRoster is the pool of table-mates, chosen in order.
var botRoster = []struct {
	Name    string
	Profile BotProfile
}{
	{"Ace", BotProfile{StylePro, "card counter — bets with the odds"}},
	{"Rocky", BotProfile{StyleAggressive, "high roller — bets big, doubles hard"}},
	{"Nana", BotProfile{StyleCautious, "plays it safe with small flat bets"}},
	{"Lucky", BotProfile{StyleWild, "unpredictable — plays hunches"}},
}

// StyleName returns a short label for the bot's style.
func (b BotProfile) StyleName() string {
	switch b.Style {
	case StylePro:
		return "Pro"
	case StyleAggressive:
		return "Aggressive"
	case StyleCautious:
		return "Cautious"
	case StyleWild:
		return "Wild"
	}
	return "?"
}

// DecideBet returns the bot's wager for the round given the true count. The
// result is clamped to the table limits and the bot's bankroll; if it comes back
// below the table minimum the bot cannot afford to play.
func (b BotProfile) DecideBet(p *Player, r Rules, trueCount float64, rng *rand.Rand) int {
	base := p.BaseBet
	if base < r.MinBet {
		base = r.MinBet
	}
	var bet int
	switch b.Style {
	case StylePro:
		units := 1
		if trueCount >= 2 {
			units = int(trueCount)
		}
		bet = base * units
	case StyleAggressive:
		bet = base * (2 + rng.Intn(2)) // 2x–3x
	case StyleCautious:
		bet = base
	case StyleWild:
		bet = base * (1 + rng.Intn(4)) // 1x–4x
	default:
		bet = base
	}
	if bet > r.MaxBet {
		bet = r.MaxBet
	}
	if bet < r.MinBet {
		bet = r.MinBet
	}
	if bet > p.Bankroll {
		bet = p.Bankroll
	}
	return bet
}

// DecideAction returns the bot's play for a hand.
func (b BotProfile) DecideAction(h *Hand, up Card, r Rules, bankroll, handCount int, trueCount float64, rng *rand.Rand) Action {
	act, _ := Recommend(h, up, r, bankroll, handCount)
	legal := LegalActions(h, r, bankroll, handCount)

	switch b.Style {
	case StylePro:
		total, soft := h.Total()
		uk := upKey(up)
		if !soft && containsAction(legal, Stand) {
			switch {
			case total == 16 && uk == 10 && trueCount >= 0:
				return Stand
			case total == 15 && uk == 10 && trueCount >= 4:
				return Stand
			case total == 12 && uk == 3 && trueCount >= 2:
				return Stand
			case total == 12 && uk == 2 && trueCount >= 3:
				return Stand
			}
		}
		return act

	case StyleCautious:
		if act == Surrender { // grandma never gives up
			return StrategyAdvice(h, up, r).plain()
		}
		return act

	case StyleAggressive:
		if act == Hit && containsAction(legal, Double) {
			if total, _ := h.Total(); total >= 9 && total <= 11 {
				return Double
			}
		}
		return act

	case StyleWild:
		if rng.Intn(100) < 12 && containsAction(legal, Hit) && h.Value() <= 16 {
			return Hit
		}
		return act
	}
	return act
}

// WantsInsurance reports whether the bot buys insurance at the given true count.
func (b BotProfile) WantsInsurance(trueCount float64) bool {
	return b.Style == StylePro && trueCount >= 3
}
