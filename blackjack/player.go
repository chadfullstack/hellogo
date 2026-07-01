package blackjack

// Player is a seat at the table: the human or a bot.
type Player struct {
	Name     string
	IsBot    bool
	Bot      *BotProfile
	Bankroll int
	BaseBet  int
	Hands    []*Hand

	// lifetime statistics
	HandsPlayed int
	HandsWon    int
	HandsLost   int
	HandsPushed int
	Blackjacks  int
	Peak        int // highest bankroll reached
}

// newPlayer builds a seat with a starting bankroll.
func newPlayer(name string, isBot bool, bankroll, baseBet int) *Player {
	return &Player{
		Name:     name,
		IsBot:    isBot,
		Bankroll: bankroll,
		BaseBet:  baseBet,
		Peak:     bankroll,
	}
}

// CanBet reports whether the player can cover a wager of amount.
func (p *Player) CanBet(amount int) bool { return p.Bankroll >= amount }

// recordPeak updates the peak-bankroll statistic.
func (p *Player) recordPeak() {
	if p.Bankroll > p.Peak {
		p.Peak = p.Bankroll
	}
}
