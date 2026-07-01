package main

import (
	"strings"
	"unicode/utf8"

	bj "github.com/chadfullstack/hellogo/blackjack"
)

// ANSI styling. Everything routes through col() so a single flag disables color
// (and screen clearing) for non-interactive use.
const (
	cReset  = "\x1b[0m"
	cBold   = "\x1b[1m"
	cDim    = "\x1b[2m"
	cRed    = "\x1b[31m"
	cGreen  = "\x1b[32m"
	cYellow = "\x1b[33m"
	cBlue   = "\x1b[34m"
	cCyan   = "\x1b[36m"
	cWhite  = "\x1b[97m"
	cGrey   = "\x1b[90m"
)

var colorOn = true

func col(s, code string) string {
	if !colorOn {
		return s
	}
	return code + s + cReset
}

func clearScreen() string {
	if !colorOn {
		return "\n"
	}
	return "\x1b[2J\x1b[H"
}

// cardLines renders a single card as three text rows.
func cardLines(c bj.Card, hidden bool) [3]string {
	if hidden {
		return [3]string{"┌───┐", "│" + col("▒▒▒", cCyan) + "│", "└───┘"}
	}
	label := c.String()
	pad := 3 - utf8.RuneCountInString(label)
	if pad < 0 {
		pad = 0
	}
	inner := label + strings.Repeat(" ", pad)
	if colorOn {
		code := cWhite
		if c.Suit.IsRed() {
			code = cRed
		}
		inner = code + inner + cReset
	}
	return [3]string{"┌───┐", "│" + inner + "│", "└───┘"}
}

// renderCards lays out a slice of cards side by side. hideIdx (>=0) draws that
// card face-down; pass -1 to show them all.
func renderCards(cards []bj.Card, hideIdx int) []string {
	rows := []string{"", "", ""}
	for i, c := range cards {
		cl := cardLines(c, i == hideIdx)
		for r := 0; r < 3; r++ {
			if i > 0 {
				rows[r] += " "
			}
			rows[r] += cl[r]
		}
	}
	return rows
}

// handTag renders a short colored description of a hand's total/state.
func handTag(h *bj.Hand) string {
	switch {
	case h.Surrendered:
		return col("SURRENDERED", cGrey)
	case h.IsBlackjack():
		return col("BLACKJACK!", cGreen+cBold)
	case h.IsBust():
		return col("BUST", cRed+cBold)
	}
	v, soft := h.Total()
	label := "hard "
	if soft {
		label = "soft "
	}
	if v == 21 {
		return col("21", cGreen)
	}
	return col(label+itoa(v), cYellow)
}

// outcomeTag renders the settled result of a hand with color and net chips.
func outcomeTag(h *bj.Hand) string {
	var s, code string
	switch h.Outcome {
	case bj.Win:
		s, code = "WIN  +"+itoa(h.Payout), cGreen
	case bj.Blackjack:
		s, code = "BLACKJACK +"+itoa(h.Payout), cGreen+cBold
	case bj.Loss, bj.DealerBlackjack:
		s, code = "LOSS "+itoa(h.Payout), cRed
	case bj.Push:
		s, code = "PUSH  0", cYellow
	case bj.Surrendered:
		s, code = "SURRENDER "+itoa(h.Payout), cGrey
	default:
		return ""
	}
	return col(s, code)
}

func upValueLabel(c bj.Card) string {
	if c.Rank == bj.Ace {
		return "A"
	}
	return itoa(c.BaseValue())
}

// itoa is a tiny int-to-string to avoid importing strconv everywhere in render.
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

func indent(rows []string, pad string) string {
	var sb strings.Builder
	for _, r := range rows {
		sb.WriteString(pad)
		sb.WriteString(r)
		sb.WriteString("\n")
	}
	return sb.String()
}
