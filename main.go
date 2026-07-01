package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	bj "github.com/chadfullstack/hellogo/blackjack"
)

type app struct {
	in       *bufio.Reader
	rules    bj.Rules
	numBots  int
	bankroll int
	baseBet  int
	learning bool
	log      []string
	quit     bool  // set when the player quits mid-hand; the round still settles
	seed     int64 // 0 = random shuffle
}

func (a *app) gameSeed() int64 {
	if a.seed != 0 {
		return a.seed
	}
	return time.Now().UnixNano()
}

func main() {
	noColor := flag.Bool("no-color", false, "disable colors and screen clearing")
	learn := flag.Bool("learn", false, "start with learning (coach) mode on")
	bots := flag.Int("bots", 3, "number of bot players at the table (0-4)")
	auto := flag.Int("auto", 0, "auto-play N rounds with basic strategy, print the table, then exit")
	seed := flag.Int64("seed", 0, "shuffle seed for a reproducible shoe (0 = random)")
	flag.Parse()

	if *noColor || os.Getenv("NO_COLOR") != "" {
		colorOn = false
	}

	a := &app{
		in:       bufio.NewReader(os.Stdin),
		rules:    bj.DefaultRules(),
		numBots:  clampInt(*bots, 0, 4),
		bankroll: 1000,
		baseBet:  25,
		learning: *learn,
		seed:     *seed,
	}

	if *auto > 0 {
		a.autoDemo(*auto)
		return
	}
	a.mainMenu()
}

// ---------- input helpers ----------

func (a *app) readLine(prompt string) string {
	fmt.Print(prompt)
	line, err := a.in.ReadString('\n')
	if err != nil && strings.TrimSpace(line) == "" {
		return "q" // EOF / no more input: behave like a quit
	}
	return strings.TrimSpace(line)
}

func (a *app) readInt(prompt string, def, min, max int) int {
	for {
		in := a.readLine(prompt)
		if in == "" || in == "q" {
			return def
		}
		v, err := strconv.Atoi(in)
		if err != nil {
			fmt.Println(col("  Please enter a number.", cRed))
			continue
		}
		if v < min {
			v = min
		}
		if v > max {
			v = max
		}
		return v
	}
}

func (a *app) pause() { a.readLine(col("\n  Press Enter to continue... ", cDim)) }

func clampInt(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// ---------- menus ----------

func (a *app) printBanner() {
	fmt.Println(col("  ♠ ♥ ♦ ♣   O F F L I N E   B L A C K J A C K   ♣ ♦ ♥ ♠", cGreen+cBold))
	fmt.Println(col("  Vegas rules · you vs the dealer and up to 4 bots · 100% offline", cDim))
}

func (a *app) mainMenu() {
	for {
		fmt.Print(clearScreen())
		a.printBanner()
		fmt.Println()
		fmt.Println("   1) Play blackjack")
		fmt.Println("   2) Table settings")
		fmt.Println("   3) View basic-strategy chart")
		fmt.Println("   4) How to play")
		fmt.Println("   5) Quit")
		fmt.Println()
		switch strings.ToLower(a.readLine("   Choose > ")) {
		case "1", "play", "p":
			a.play()
		case "2", "settings", "s":
			a.settingsMenu()
		case "3", "chart", "c":
			fmt.Print(clearScreen())
			a.printChart()
			a.pause()
		case "4", "help", "h", "?":
			fmt.Print(clearScreen())
			a.printHelp()
			a.pause()
		case "5", "quit", "q", "exit":
			fmt.Println(col("\n  Thanks for playing. Cash out and see you next time!\n", cGreen))
			return
		}
	}
}

func onOff(b bool) string {
	if b {
		return col("ON", cGreen)
	}
	return col("OFF", cGrey)
}

func (a *app) settingsMenu() {
	for {
		fmt.Print(clearScreen())
		fmt.Println(col("  ═══ TABLE SETTINGS ═══", cBold))
		fmt.Println()
		dealer := "stands on soft 17 (S17)"
		if a.rules.HitSoft17 {
			dealer = "hits soft 17 (H17)"
		}
		fmt.Printf("   1) Bots at the table ...... %d\n", a.numBots)
		fmt.Printf("   2) Number of decks ........ %d\n", a.rules.NumDecks)
		fmt.Printf("   3) Dealer .................. %s\n", dealer)
		fmt.Printf("   4) Blackjack pays ......... %s\n", a.rules.PayoutLabel())
		fmt.Printf("   5) Late surrender ......... %s\n", onOff(a.rules.AllowSurrender))
		fmt.Printf("   6) Insurance offered ...... %s\n", onOff(a.rules.AllowInsurance))
		fmt.Printf("   7) Double after split ..... %s\n", onOff(a.rules.DoubleAfterSplit))
		fmt.Printf("   8) Starting bankroll ...... $%d\n", a.bankroll)
		fmt.Printf("   9) Default bet ............ $%d\n", a.baseBet)
		fmt.Printf("  10) Bet limits ............. $%d – $%d\n", a.rules.MinBet, a.rules.MaxBet)
		fmt.Printf("  11) Learning (coach) mode .. %s\n", onOff(a.learning))
		fmt.Println("   0) Back to main menu")
		fmt.Println()
		switch strings.ToLower(a.readLine("   Change which? > ")) {
		case "1":
			a.numBots = a.readInt("   Bots (0-4) > ", a.numBots, 0, 4)
		case "2":
			a.rules.NumDecks = a.readInt("   Decks (1-8) > ", a.rules.NumDecks, 1, 8)
		case "3":
			a.rules.HitSoft17 = !a.rules.HitSoft17
		case "4":
			if a.rules.BlackjackPayNum == 3 {
				a.rules.BlackjackPayNum, a.rules.BlackjackPayDen = 6, 5 // 6:5
			} else {
				a.rules.BlackjackPayNum, a.rules.BlackjackPayDen = 3, 2 // 3:2
			}
		case "5":
			a.rules.AllowSurrender = !a.rules.AllowSurrender
		case "6":
			a.rules.AllowInsurance = !a.rules.AllowInsurance
		case "7":
			a.rules.DoubleAfterSplit = !a.rules.DoubleAfterSplit
		case "8":
			a.bankroll = a.readInt("   Starting bankroll > ", a.bankroll, 10, 1000000)
		case "9":
			a.baseBet = a.readInt("   Default bet > ", a.baseBet, a.rules.MinBet, a.rules.MaxBet)
		case "10":
			a.rules.MinBet = a.readInt("   Minimum bet > ", a.rules.MinBet, 1, 100000)
			a.rules.MaxBet = a.readInt("   Maximum bet > ", a.rules.MaxBet, a.rules.MinBet, 1000000)
			if a.baseBet < a.rules.MinBet {
				a.baseBet = a.rules.MinBet
			}
		case "11":
			a.learning = !a.learning
		case "0", "q", "back", "":
			return
		}
	}
}

// ---------- gameplay ----------

func (a *app) play() {
	if a.baseBet < a.rules.MinBet {
		a.baseBet = a.rules.MinBet
	}
	g := bj.NewGame(a.rules, "You", a.bankroll, a.baseBet, a.numBots, a.gameSeed())
	a.log = nil

	for {
		if g.Human.Bankroll < a.rules.MinBet {
			a.render(g, nil, 0, true)
			fmt.Println(col("\n  You're out of chips!", cRed+cBold))
			if strings.HasPrefix(strings.ToLower(a.readLine("  Buy back in for $"+itoa(a.bankroll)+"? (y/n) > ")), "y") {
				g.Human.Bankroll += a.bankroll
				continue
			}
			return
		}
		if !a.playRound(g) {
			return
		}
	}
}

func (a *app) playRound(g *bj.Game) bool {
	shuffled := g.BeginRound()
	if shuffled {
		a.pushLog(col("— dealer reshuffles the shoe —", cCyan))
	}

	bet := a.promptBet(g)
	if bet < 0 {
		return false // quit to menu
	}
	g.SeatBet(g.Human, bet)

	for _, p := range g.Players {
		if !p.IsBot {
			continue
		}
		b := p.Bot.DecideBet(p, g.Rules, g.TrueCount(), g.Rng)
		if p.CanBet(b) && b >= a.rules.MinBet {
			g.SeatBet(p, b)
		}
	}

	g.Deal()
	a.render(g, nil, 0, false)

	if g.DealerShowsAce() && a.rules.AllowInsurance {
		a.offerInsurance(g)
	}

	if g.DealerPeeks() && g.DealerHasBlackjack() {
		g.RevealHole()
		g.Settle()
		a.pushLog(col("Dealer turns over a blackjack.", cRed))
		a.render(g, nil, 0, true)
		a.showResults(g)
		return a.endRoundPrompt(g)
	}

	for _, p := range g.Players {
		if len(p.Hands) == 0 {
			continue
		}
		if p.IsBot {
			a.playBotSeat(g, p)
			a.render(g, nil, 0, false)
		} else {
			a.playHumanSeat(g, p)
		}
	}

	g.PlayDealer()
	g.Settle()
	a.render(g, nil, 0, true)
	a.showResults(g)
	if a.quit {
		a.quit = false
		return false
	}
	return a.endRoundPrompt(g)
}

func (a *app) promptBet(g *bj.Game) int {
	fmt.Print(clearScreen())
	fmt.Println(col("  ═══ BLACKJACK ═══  ", cGreen+cBold) + col("Round "+itoa(g.Round+0), cDim))
	fmt.Printf("  Your chips: %s   Table: $%d–$%d, blackjack pays %s\n",
		col("$"+itoa(g.Human.Bankroll), cGreen+cBold), a.rules.MinBet, a.rules.MaxBet, a.rules.PayoutLabel())
	if a.learning {
		tc := g.TrueCount()
		fmt.Println(col(fmt.Sprintf("  Count: running %+d · true %+.1f (%s)", g.RunningCount, tc, countLabel(tc)), cGrey))
	}
	def := a.baseBet
	if def > g.Human.Bankroll {
		def = g.Human.Bankroll
	}
	for {
		in := strings.ToLower(a.readLine(fmt.Sprintf("  Bet amount (Enter=$%d, Q=quit) > ", def)))
		if in == "q" {
			return -1
		}
		bet := def
		if in != "" {
			v, err := strconv.Atoi(in)
			if err != nil {
				fmt.Println(col("  Enter a number, or Q to quit.", cRed))
				continue
			}
			bet = v
		}
		if bet < a.rules.MinBet {
			fmt.Println(col("  Table minimum is $"+itoa(a.rules.MinBet)+".", cRed))
			continue
		}
		if bet > a.rules.MaxBet {
			bet = a.rules.MaxBet
		}
		if !g.Human.CanBet(bet) {
			fmt.Println(col("  You don't have that many chips.", cRed))
			continue
		}
		a.baseBet = bet
		return bet
	}
}

func (a *app) offerInsurance(g *bj.Game) {
	// Human decision.
	if len(g.Human.Hands) > 0 {
		h := g.Human.Hands[0]
		cost := h.Bet / 2
		if cost >= 1 && g.Human.CanBet(cost) {
			prompt := "  Dealer shows an Ace. Insurance costs $" + itoa(cost) + " and pays 2:1 (y/n) > "
			if h.IsBlackjack() {
				prompt = "  Dealer shows an Ace and you have blackjack — take even money? (y/n) > "
			}
			if strings.HasPrefix(strings.ToLower(a.readLine(prompt)), "y") {
				g.BuyInsurance(g.Human, h, cost)
				a.pushLog(col("You take insurance.", cDim))
			}
		}
	}
	// Bots decide silently.
	for _, p := range g.Players {
		if !p.IsBot || len(p.Hands) == 0 {
			continue
		}
		if p.Bot.WantsInsurance(g.TrueCount()) {
			g.BuyInsurance(p, p.Hands[0], p.Hands[0].Bet/2)
			a.pushLog(col(p.Name+" takes insurance.", cDim))
		}
	}
}

func (a *app) playBotSeat(g *bj.Game, p *bj.Player) {
	for hi := 0; hi < len(p.Hands); hi++ {
		h := p.Hands[hi]
		guard := 0
		for h.CanAct() {
			guard++
			if guard > 25 {
				g.Stand(h)
				break
			}
			act := p.Bot.DecideAction(h, g.DealerUp(), g.Rules, p.Bankroll, len(p.Hands), g.TrueCount(), g.Rng)
			a.applyAction(g, p, h, hi, act)
		}
	}
}

func (a *app) playHumanSeat(g *bj.Game, p *bj.Player) {
	for hi := 0; hi < len(p.Hands); hi++ {
		h := p.Hands[hi]
		for h.CanAct() {
			if a.quit {
				g.Stand(h)
				break
			}
			a.render(g, p, hi, false)
			if a.learning {
				a.printCoach(g, h)
			}
			act := a.promptAction(g, p, h, hi)
			a.applyAction(g, p, h, hi, act)
		}
	}
}

func (a *app) promptAction(g *bj.Game, p *bj.Player, h *bj.Hand, hi int) bj.Action {
	legal := bj.LegalActions(h, g.Rules, p.Bankroll, len(p.Hands))
	for {
		fmt.Println()
		fmt.Println(col("  What's your move?", cBold))
		for _, act := range legal {
			extra := ""
			if act == bj.Double || act == bj.Split {
				extra = col("  (+$"+itoa(h.Bet)+")", cDim)
			}
			fmt.Printf("    [%s] %-9s %s%s\n",
				col(strings.ToUpper(act.Key()), cGreen+cBold), act.String(), act.Explain(), extra)
		}
		hint := "    [T] toggle coach    [Q] quit to menu"
		if !a.learning {
			hint = "    [?] tip & odds    [T] toggle coach    [Q] quit to menu"
		}
		fmt.Println(col(hint, cDim))

		in := strings.ToLower(a.readLine("  > "))
		switch in {
		case "q", "quit":
			a.quit = true // quit to menu; this hand stands and the round settles
			return bj.Stand
		case "?":
			a.printCoach(g, h)
			continue
		case "t":
			a.learning = !a.learning
			a.render(g, p, hi, false)
			if a.learning {
				a.printCoach(g, h)
			}
			continue
		}
		for _, act := range legal {
			if in == act.Key() || in == strings.ToLower(act.String()) {
				return act
			}
		}
		fmt.Println(col("  Not an option right now — pick one of the letters above.", cRed))
	}
}

func (a *app) applyAction(g *bj.Game, p *bj.Player, h *bj.Hand, hi int, act bj.Action) {
	name := p.Name
	// Conjugate for the human ("You hit") vs a bot ("Ace hits").
	v := func(third, base string) string {
		if p.IsBot {
			return third
		}
		return base
	}
	switch act {
	case bj.Hit:
		c := g.Hit(h)
		a.pushLog(name + " " + v("hits, draws", "hit, draw") + " " + cardText(c) + " → " + plainTag(h))
	case bj.Stand:
		g.Stand(h)
		a.pushLog(name + " " + v("stands", "stand") + " on " + plainTag(h))
	case bj.Double:
		if c, err := g.Double(p, h); err != nil {
			g.Hit(h)
		} else {
			a.pushLog(name + " " + v("doubles down, draws", "double down, draw") + " " + cardText(c) + " → " + plainTag(h))
		}
	case bj.Split:
		if err := g.Split(p, hi); err != nil {
			g.Stand(h)
		} else {
			a.pushLog(name + " " + v("splits", "split") + " the pair")
		}
	case bj.Surrender:
		g.Surrender(h)
		a.pushLog(name + " " + v("surrenders", "surrender"))
	}
}

func (a *app) endRoundPrompt(g *bj.Game) bool {
	fmt.Println()
	in := strings.ToLower(a.readLine(col("  [Enter] next hand · [B] change bet · [Q] quit to menu > ", cDim)))
	switch in {
	case "q":
		return false
	case "b":
		a.baseBet = a.readInt("  New default bet > ", a.baseBet, a.rules.MinBet, a.rules.MaxBet)
	}
	return true
}

// ---------- results ----------

func (a *app) showResults(g *bj.Game) {
	fmt.Println()
	fmt.Println(col("  ─── results ───", cBold))
	for _, p := range g.Players {
		if len(p.Hands) == 0 {
			continue
		}
		for hi, h := range p.Hands {
			label := p.Name
			if len(p.Hands) > 1 {
				label += " (hand " + itoa(hi+1) + ")"
			}
			fmt.Printf("   %-18s %s\n", label, outcomeTag(h))
		}
	}
	fmt.Printf("\n  Your chips: %s\n", col("$"+itoa(g.Human.Bankroll), cGreen+cBold))
}

// ---------- rendering ----------

func (a *app) render(g *bj.Game, curP *bj.Player, curHand int, reveal bool) {
	fmt.Print(clearScreen())
	fmt.Println(col("  ═══ BLACKJACK TABLE ═══", cGreen+cBold) + "   " + col("Round "+itoa(g.Round), cDim))
	if a.learning {
		tc := g.TrueCount()
		fmt.Println(col(fmt.Sprintf("  count: running %+d · true %+.1f · %.1f decks left (%s)",
			g.RunningCount, tc, g.Shoe.DecksRemaining(), countLabel(tc)), cGrey))
	}
	fmt.Println()

	if g.Dealer != nil {
		a.renderDealer(g, reveal || g.HoleRevealed())
		fmt.Println()
	}
	for _, p := range g.Players {
		a.renderSeat(g, p, curP, curHand)
	}
	if len(a.log) > 0 {
		fmt.Println(col("  ── table talk ──", cDim))
		start := 0
		if len(a.log) > 5 {
			start = len(a.log) - 5
		}
		for _, l := range a.log[start:] {
			fmt.Println("    " + l)
		}
	}
}

func (a *app) renderDealer(g *bj.Game, reveal bool) {
	var status string
	if reveal {
		status = handTag(g.Dealer)
	} else {
		status = col("showing "+upValueLabel(g.DealerUp()), cDim)
	}
	fmt.Println("  " + col("DEALER", cBold+cRed) + "   " + status)
	hide := 1
	if reveal {
		hide = -1
	}
	fmt.Print(indent(renderCards(g.Dealer.Cards, hide), "  "))
}

func (a *app) renderSeat(g *bj.Game, p *bj.Player, curP *bj.Player, curHand int) {
	tag := ""
	if p.IsBot {
		tag = col(" ["+p.Bot.StyleName()+"]", cDim)
	}
	mark := ""
	if !p.IsBot {
		mark = col("  ← you", cCyan)
	}
	fmt.Printf("  %s%s   %s%s\n", col(p.Name, cBold), tag, col("$"+itoa(p.Bankroll), cGreen), mark)

	if len(p.Hands) == 0 {
		fmt.Println(col("    (sitting this one out)", cDim))
		fmt.Println()
		return
	}
	for hi, h := range p.Hands {
		pointer := "  "
		if p == curP && hi == curHand {
			pointer = col(" ►", cYellow+cBold)
		}
		var status string
		if h.Outcome != bj.Pending {
			status = outcomeTag(h)
		} else {
			status = handTag(h)
		}
		handNo := ""
		if len(p.Hands) > 1 {
			handNo = col(" hand "+itoa(hi+1), cDim)
		}
		fmt.Printf("%s %s%s   %s\n", pointer, col("bet $"+itoa(h.Bet), cDim), handNo, status)
		fmt.Print(indent(renderCards(h.Cards, -1), "     "))
	}
	fmt.Println()
}

// ---------- coach / learning ----------

func (a *app) printCoach(g *bj.Game, h *bj.Hand) {
	up := g.DealerUp()
	odds := bj.ComputeOdds(h, up, g.UnseenComposition(), g.Rules)
	act, note := bj.Recommend(h, up, g.Rules, g.Human.Bankroll, len(g.Human.Hands))
	bar := col("  │ ", cCyan)

	fmt.Println(col("  ┌─ COACH ─────────────────────────────────", cCyan))
	fmt.Println(bar + "Suggested play: " + col(strings.ToUpper(act.String()), cGreen+cBold) + col("  ("+note+")", cDim))
	if odds.BustIfHit > 0 {
		fmt.Println(bar + "If you HIT, you bust " + col(pct(odds.BustIfHit), cYellow) + " of the time")
	} else {
		fmt.Println(bar + "If you HIT, you " + col("cannot bust", cGreen) + " on the next card")
	}
	fmt.Println(bar + "Dealer showing " + upValueLabel(up) + " busts " + col(pct(odds.DealerBust), cYellow) + " of the time")
	fmt.Println(bar + "Stand now → win " + col(pct(odds.WinStand), cGreen) +
		" · push " + pct(odds.PushStand) + " · lose " + col(pct(odds.LoseStand), cRed))
	tc := g.TrueCount()
	fmt.Println(bar + fmt.Sprintf("Count: running %+d · true %+.1f (%s)", g.RunningCount, tc, countLabel(tc)))
	fmt.Println(col("  └────────────────────────────────────────", cCyan))
}

func countLabel(tc float64) string {
	switch {
	case tc >= 2:
		return "you have the edge"
	case tc <= -1.5:
		return "house-favored"
	default:
		return "roughly neutral"
	}
}

func pct(f float64) string { return itoa(int(f*100+0.5)) + "%" }

func cardText(c bj.Card) string {
	if colorOn && c.Suit.IsRed() {
		return col(c.String(), cRed)
	}
	return c.String()
}

func plainTag(h *bj.Hand) string {
	if h.IsBust() {
		return "bust"
	}
	if h.IsBlackjack() {
		return "blackjack"
	}
	v, soft := h.Total()
	if soft {
		return "soft " + itoa(v)
	}
	return itoa(v)
}

func (a *app) pushLog(s string) { a.log = append(a.log, s) }

// ---------- strategy chart ----------

func (a *app) printChart() {
	r := a.rules
	dealer := "S17"
	if r.HitSoft17 {
		dealer = "H17"
	}
	fmt.Println(col("  ═══ BASIC STRATEGY  ("+dealer+", "+
		map[bool]string{true: "DAS", false: "no DAS"}[r.DoubleAfterSplit]+") ═══", cBold))
	fmt.Println(col("  Legend: H hit · S stand · D double/hit · Ds double/stand · P split · R surrender", cDim))
	fmt.Println()

	ups := []bj.Card{
		{Rank: bj.Two}, {Rank: bj.Three}, {Rank: bj.Four}, {Rank: bj.Five}, {Rank: bj.Six},
		{Rank: bj.Seven}, {Rank: bj.Eight}, {Rank: bj.Nine}, {Rank: bj.Ten}, {Rank: bj.Ace},
	}
	header := "        "
	for _, u := range ups {
		header += fmt.Sprintf("%-3s", upValueLabel(u))
	}

	printRow := func(label string, hand func(u bj.Card) *bj.Hand) {
		line := fmt.Sprintf("  %-6s", label)
		for _, u := range ups {
			line += fmt.Sprintf("%-3s", colorCode(chartCode(bj.StrategyAdvice(hand(u), u, r))))
		}
		fmt.Println(line)
	}

	fmt.Println(col("  Hard totals", cCyan))
	fmt.Println(col(header, cDim))
	for total := 8; total <= 17; total++ {
		t := total
		printRow(itoa(t), func(u bj.Card) *bj.Hand { return buildHard(t) })
	}

	fmt.Println()
	fmt.Println(col("  Soft totals (Ace counted as 11)", cCyan))
	fmt.Println(col(header, cDim))
	for x := 2; x <= 9; x++ {
		xx := x
		label := "A," + itoa(xx)
		printRow(label, func(u bj.Card) *bj.Hand { return buildSoft(xx) })
	}

	fmt.Println()
	fmt.Println(col("  Pairs", cCyan))
	fmt.Println(col(header, cDim))
	pairs := []bj.Rank{bj.Two, bj.Three, bj.Four, bj.Five, bj.Six, bj.Seven, bj.Eight, bj.Nine, bj.Ten, bj.Ace}
	for _, pr := range pairs {
		p := pr
		label := pr.Label() + "," + pr.Label()
		printRow(label, func(u bj.Card) *bj.Hand { return buildPair(p) })
	}
}

func buildHard(total int) *bj.Hand {
	if total <= 11 {
		return &bj.Hand{Cards: []bj.Card{{Rank: bj.Rank(total - 2)}, {Rank: bj.Two}}}
	}
	return &bj.Hand{Cards: []bj.Card{{Rank: bj.Ten}, {Rank: bj.Rank(total - 10)}}}
}

func buildSoft(x int) *bj.Hand {
	return &bj.Hand{Cards: []bj.Card{{Rank: bj.Ace}, {Rank: bj.Rank(x)}}}
}

func buildPair(r bj.Rank) *bj.Hand {
	return &bj.Hand{Cards: []bj.Card{{Rank: r}, {Rank: r}}}
}

func chartCode(adv bj.Advice) string {
	switch adv.Best {
	case bj.Hit:
		return "H"
	case bj.Stand:
		return "S"
	case bj.Split:
		return "P"
	case bj.Surrender:
		return "R"
	case bj.Double:
		if adv.Fallback == bj.Stand {
			return "Ds"
		}
		return "D"
	}
	return "?"
}

func colorCode(code string) string {
	switch code {
	case "H":
		return col(code, cWhite)
	case "S":
		return col(code, cYellow)
	case "D", "Ds":
		return col(code, cGreen)
	case "P":
		return col(code, cCyan)
	case "R":
		return col(code, cRed)
	}
	return code
}

// ---------- help ----------

func (a *app) printHelp() {
	fmt.Println(col("  ═══ HOW TO PLAY ═══", cBold))
	fmt.Println(`
  GOAL: beat the dealer's hand without going over 21.
        Cards 2-10 are face value, J/Q/K are 10, an Ace is 1 or 11.

  EACH ROUND
    1. Place a bet.
    2. You and the dealer get two cards. One dealer card stays hidden.
    3. Play your hand with these moves:
         Hit       take another card
         Stand     keep your total and end your turn
         Double    double your bet, take exactly one more card
         Split     if your two cards match, split them into two hands
         Surrender give up the hand and get half your bet back
    4. If the dealer shows an Ace you may buy Insurance (a side bet
       that the dealer has blackjack, paying 2:1).
    5. The dealer reveals the hidden card and draws to 17.
    6. Closest to 21 without busting wins. A two-card 21 is a
       "blackjack" and pays extra (3:2 by default).

  COACH / LEARNING MODE
    Toggle it in Settings, with --learn on launch, or with [T] during a
    hand. It shows the mathematically best play, your bust odds, the
    dealer's bust odds, your win/push/lose chances, and a live Hi-Lo
    card count so you can practice counting.

  CONTROLS
    Type the letter for a move (e.g. H) then press Enter.
    During your turn: [?] shows a one-time tip, [T] toggles the coach.`)
}

// ---------- non-interactive demo ----------

func (a *app) autoDemo(rounds int) {
	if a.baseBet < a.rules.MinBet {
		a.baseBet = a.rules.MinBet
	}
	g := bj.NewGame(a.rules, "You", a.bankroll, a.baseBet, a.numBots, a.gameSeed())
	for i := 0; i < rounds; i++ {
		g.BeginRound()
		for _, p := range g.Players {
			b := a.baseBet
			if p.IsBot {
				b = p.Bot.DecideBet(p, g.Rules, g.TrueCount(), g.Rng)
			}
			if p.CanBet(b) && b >= g.Rules.MinBet {
				g.SeatBet(p, b)
			}
		}
		if len(g.Human.Hands) == 0 {
			break // out of chips
		}
		g.Deal()
		if g.DealerPeeks() && g.DealerHasBlackjack() {
			g.RevealHole()
			g.Settle()
			a.render(g, nil, 0, true)
			continue
		}
		for _, p := range g.Players {
			for hi := 0; hi < len(p.Hands); hi++ {
				h := p.Hands[hi]
				for h.CanAct() {
					var act bj.Action
					if p.IsBot {
						act = p.Bot.DecideAction(h, g.DealerUp(), g.Rules, p.Bankroll, len(p.Hands), g.TrueCount(), g.Rng)
					} else {
						act, _ = bj.Recommend(h, g.DealerUp(), g.Rules, p.Bankroll, len(p.Hands))
					}
					a.applyAction(g, p, h, hi, act)
				}
			}
		}
		g.PlayDealer()
		g.Settle()
		a.render(g, nil, 0, true)
	}
	a.printStats(g)
}

func (a *app) printStats(g *bj.Game) {
	fmt.Println()
	fmt.Println(col("  ═══ SESSION STATS ═══", cBold))
	for _, p := range g.Players {
		who := p.Name
		if p.IsBot {
			who += " [" + p.Bot.StyleName() + "]"
		}
		fmt.Printf("   %-16s chips $%-6d  W %-4d L %-4d P %-4d  BJ %-3d  (played %d)\n",
			who, p.Bankroll, p.HandsWon, p.HandsLost, p.HandsPushed, p.Blackjacks, p.HandsPlayed)
	}
}
