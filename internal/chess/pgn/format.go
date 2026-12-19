package pgn

import (
	"fmt"
	"slices"
	"strings"

	"github.com/nchandur/ranga-tui/internal/chess/board"
)

const sanLetters = "PNBRQK"

func FormatSAN(b *board.Board, m board.Move) string {
	legal := b.LegalMoves()
	if m == board.NOMOVE || !slices.Contains(legal, m) {
		return ""
	}

	after := b.Preserve()
	if !after.MakeMove(m, false) {
		return ""
	}

	piece := b.Mailbox[m.Source()]

	var sb strings.Builder

	switch {
	case m.IsCastle():
		if _, dstFile := board.SqToFR(m.Target()); dstFile == 6 {
			sb.WriteString("O-O")
		} else {
			sb.WriteString("O-O-O")
		}

	case piece == board.WP || piece == board.BP:
		if m.IsCapture() {
			_, srcFile := board.SqToFR(m.Source())
			sb.WriteByte(byte('a' + srcFile))
			sb.WriteByte('x')
		}

		sb.WriteString(m.Target().String())

		if m.IsPromotion() {
			sb.WriteByte('=')
			sb.WriteByte(m.PromotionChar() - 'a' + 'A')
		}

	default:
		sb.WriteByte(sanLetters[piece%6])
		sb.WriteString(disambiguation(b, legal, m, piece))

		if m.IsCapture() {
			sb.WriteByte('x')
		}

		sb.WriteString(m.Target().String())
	}

	if after.InCheck() {
		if after.HasLegalMove() {
			sb.WriteByte('+')
		} else {
			sb.WriteByte('#')
		}
	}

	return sb.String()
}

func disambiguation(b *board.Board, legal []board.Move, m board.Move, piece board.Piece) string {
	srcRank, srcFile := board.SqToFR(m.Source())

	ambiguous, sameFile, sameRank := false, false, false

	for _, o := range legal {
		if o.Target() != m.Target() || o.Source() == m.Source() || b.Mailbox[o.Source()] != piece {
			continue
		}

		ambiguous = true

		r, f := board.SqToFR(o.Source())
		if f == srcFile {
			sameFile = true
		}
		if r == srcRank {
			sameRank = true
		}
	}

	fileCh := string(rune('a' + srcFile))
	rankCh := string(rune('8' - srcRank))

	switch {
	case !ambiguous:
		return ""
	case !sameFile:
		return fileCh
	case !sameRank:
		return rankCh
	default:
		return fileCh + rankCh
	}
}

func SANList(start board.Board, moves []board.Move) ([]string, error) {
	b := start

	out := make([]string, 0, len(moves))

	for i, m := range moves {
		san := FormatSAN(&b, m)
		if san == "" {
			return nil, fmt.Errorf("move %d (%s) is illegal in position %s", i+1, m, b.FEN())
		}

		b.MakeMove(m, false)
		b.Ply++

		out = append(out, san)
	}

	return out, nil
}
