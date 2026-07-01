package blackjack

// Outcome is the result of a settled hand.
type Outcome int

const (
	Pending Outcome = iota
	Win
	Loss
	Push
	Blackjack // player natural, paid at the blackjack rate
	Surrendered
	DealerBlackjack
)

func (o Outcome) String() string {
	switch o {
	case Win:
		return "WIN"
	case Loss:
		return "LOSS"
	case Push:
		return "PUSH"
	case Blackjack:
		return "BLACKJACK"
	case Surrendered:
		return "SURRENDER"
	case DealerBlackjack:
		return "DEALER BJ"
	default:
		return "-"
	}
}

// Rules captures the configurable Vegas table rules.
type Rules struct {
	NumDecks         int
	Penetration      float64 // fraction of the shoe dealt before reshuffle
	HitSoft17        bool    // dealer hits soft 17 (H17) vs stands (S17)
	BlackjackPayNum  int     // blackjack payout numerator (3 for 3:2, 6 for 6:5)
	BlackjackPayDen  int     // blackjack payout denominator
	DoubleAfterSplit bool    // DAS
	DoubleAnyTwo     bool    // double on any two cards (vs 9/10/11 only)
	AllowSurrender   bool    // late surrender
	AllowInsurance   bool
	MaxSplitHands    int // maximum number of hands after splitting (e.g. 4)
	ResplitAces      bool
	MinBet           int
	MaxBet           int
}

// DefaultRules returns a standard Las Vegas Strip 6-deck game: dealer hits soft
// 17, blackjack pays 3:2, double on any two, double after split, late surrender,
// split up to four hands.
func DefaultRules() Rules {
	return Rules{
		NumDecks:         6,
		Penetration:      0.75,
		HitSoft17:        true,
		BlackjackPayNum:  3,
		BlackjackPayDen:  2,
		DoubleAfterSplit: true,
		DoubleAnyTwo:     true,
		AllowSurrender:   true,
		AllowInsurance:   true,
		MaxSplitHands:    4,
		ResplitAces:      false,
		MinBet:           5,
		MaxBet:           500,
	}
}

// BlackjackPayout returns the winnings for a natural blackjack of the given bet.
func (r Rules) BlackjackPayout(bet int) int {
	return bet * r.BlackjackPayNum / r.BlackjackPayDen
}

// PayoutLabel renders the blackjack payout as e.g. "3:2".
func (r Rules) PayoutLabel() string {
	return itoa(r.BlackjackPayNum) + ":" + itoa(r.BlackjackPayDen)
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var b [20]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		b[i] = '-'
	}
	return string(b[i:])
}
