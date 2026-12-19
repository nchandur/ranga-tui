package board

import (
	"errors"
	"strings"
)

var (
	ErrBadMoveFormat     = errors.New("invalid move format (expected e.g. e2e4 or e7e8q)")
	ErrPromotionRequired = errors.New("promotion needs a piece")
	ErrIllegalMove       = errors.New("illegal move")
)

// returns the square of the given side's king
func (b *Board) KingSquare(side Color) Square {
	pce := WK
	if side == Black {
		pce = BK
	}

	lsb := b.PieceBitBoards[pce].GetLSB()
	if lsb < 0 {
		return NoSquare
	}

	return Square(lsb)
}

// reports whether the side to move is currently in check
func (b *Board) InCheck() bool {
	sq := b.KingSquare(b.Side)
	if sq == NoSquare {
		return false
	}

	return b.IsSquareAttacked(sq, b.Side^1)
}

// returns every strictly legal move for the side to move
func (b *Board) LegalMoves() []Move {
	var list MoveList
	list.GenerateMoves(b)

	out := make([]Move, 0, list.Count)

	for i := 0; i < list.Count; i++ {
		m := list.Moves[i]
		saved := b.Preserve()

		if b.MakeMove(m, false) {
			out = append(out, m)
		}

		b.Restore(&saved)
	}

	return out
}

// reports whether the side to move has at least one legal move
func (b *Board) HasLegalMove() bool {
	var list MoveList
	list.GenerateMoves(b)

	for i := 0; i < list.Count; i++ {
		saved := b.Preserve()
		ok := b.MakeMove(list.Moves[i], false)
		b.Restore(&saved)

		if ok {
			return true
		}
	}

	return false
}

// reports whether the side to move is checkmated
func (b *Board) IsCheckmate() bool {
	return b.InCheck() && !b.HasLegalMove()
}

// reports whether the side to move is stalemated
func (b *Board) IsStalemate() bool {
	return !b.InCheck() && !b.HasLegalMove()
}

// converts typed UCI notation into a legal move for the side to move
func (b *Board) ParseLegalMove(s string) (Move, error) {
	s = strings.ToLower(strings.TrimSpace(s))

	if len(s) != 4 && len(s) != 5 {
		return NOMOVE, ErrBadMoveFormat
	}

	if s[0] < 'a' || s[0] > 'h' || s[2] < 'a' || s[2] > 'h' ||
		s[1] < '1' || s[1] > '8' || s[3] < '1' || s[3] > '8' {
		return NOMOVE, ErrBadMoveFormat
	}

	if len(s) == 5 && !strings.ContainsRune("nbrq", rune(s[4])) {
		return NOMOVE, ErrBadMoveFormat
	}

	promoSeen := false

	for _, m := range b.LegalMoves() {
		ms := m.String()

		if ms == s {
			return m, nil
		}

		if len(s) == 4 && m.IsPromotion() && ms[:4] == s {
			promoSeen = true
		}
	}

	if promoSeen {
		return NOMOVE, ErrPromotionRequired
	}

	return NOMOVE, ErrIllegalMove
}
