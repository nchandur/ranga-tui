package uci

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// Limits bounds a Go search. Set MoveTime for a fixed think time per move
// (used for untimed games), or set the four clock fields for a timed game.
// If MoveTime > 0 it takes precedence and the clock fields are ignored.
type Limits struct {
	WTime, BTime time.Duration // time left on White's and Black's clocks
	WInc, BInc   time.Duration // increment added after each move
	MoveTime     time.Duration // fixed time for this move
}

// Reply is the engine's answer to Go.
type Reply struct {
	BestMove string // UCI move, e.g. "e2e4" or "e7e8q"
	Score    Score  // side-to-move's point of view; only meaningful if HasScore
	HasScore bool   // false when the engine answered without an info score (e.g. a forced move)
	Depth    int    // depth of the last scored info line, 0 if unknown
}

// command renders the UCI "go" command for these limits.
func (l Limits) command() string {
	if l.MoveTime > 0 {
		return "go movetime " + strconv.FormatInt(max(l.MoveTime.Milliseconds(), 1), 10)
	}

	// A clock that has run out is sent as 1 ms rather than 0 or negative,
	// which some engines handle badly.
	return fmt.Sprintf("go wtime %d btime %d winc %d binc %d",
		max(l.WTime.Milliseconds(), 1), max(l.BTime.Milliseconds(), 1),
		max(l.WInc.Milliseconds(), 0), max(l.BInc.Milliseconds(), 0))
}

// deadline is how long Go waits before it sends "stop": the longest the
// engine could legitimately think, plus a grace period.
func (l Limits) deadline() time.Duration {
	budget := l.MoveTime
	if budget <= 0 {
		budget = max(l.WTime, l.BTime)
	}

	return budget + stepTimeout
}

// Go asks the engine for a move in the position reached by playing moves
// (UCI strings) from startFEN, searching within lim. It blocks until the engine
// answers, so run it inside a tea.Cmd, never inside Update.
//
// Unlike Search it does not require the engine to report a score, so forced
// moves and near-instant answers work. Only one Go or Search runs at a time on
// a Session; a second caller waits for the first.
//
// To end a search early call Stop (Go then returns the engine's best move so
// far) or Close (Go returns an error). After an error, discard the Session.
func (s *Session) Go(startFEN string, moves []string, lim Limits) (Reply, error) {
	s.busy.Lock()
	defer s.busy.Unlock()

	// Discard anything left over from an earlier search, e.g. a late "bestmove"
	// after a timeout, so it cannot be mistaken for this search's answer.
	if err := s.sync(); err != nil {
		return Reply{}, err
	}

	pos := "position fen " + startFEN
	if len(moves) > 0 {
		pos += " moves " + strings.Join(moves, " ")
	}

	if err := s.send(pos); err != nil {
		return Reply{}, err
	}

	if err := s.send(lim.command()); err != nil {
		return Reply{}, err
	}

	var reply Reply

	timer := time.NewTimer(lim.deadline())
	defer timer.Stop()

	stopSent := false

	for {
		select {
		case line, ok := <-s.lines:
			if !ok {
				return Reply{}, errors.New("engine exited during search")
			}

			if sc, ok := parseScore(line); ok {
				reply.Score, reply.HasScore = sc, true

				if d, ok := parseDepth(line); ok {
					reply.Depth = d
				}
			} else if v, ok := strings.CutPrefix(line, "bestmove "); ok {
				reply.BestMove, _, _ = strings.Cut(v, " ")

				if reply.BestMove == "" || reply.BestMove == "(none)" || reply.BestMove == "0000" {
					return Reply{}, fmt.Errorf("engine has no move in position %q", pos)
				}

				return reply, nil
			}

		case <-timer.C:
			if stopSent {
				return Reply{}, errors.New("engine did not answer after \"stop\"; restart it")
			}

			stopSent = true
			s.send("stop")
			timer.Reset(stepTimeout)
		}
	}
}

// Stop asks the engine to end its current search at once. It is safe to call
// from any goroutine; the blocked Go call then returns the best move found so
// far. If no search is running the engine ignores it.
//
// Stop can be lost if it arrives before Go has sent "go". To abandon a game
// (resign, back to menu, quit) call Close instead.
func (s *Session) Stop() error {
	return s.send("stop")
}

// parseDepth extracts "depth N" from an info line.
func parseDepth(line string) (int, bool) {
	f := strings.Fields(line)

	for i := 0; i+1 < len(f); i++ {
		switch f[i] {
		case "depth":
			d, err := strconv.Atoi(f[i+1])
			return d, err == nil
		case "pv":
			return 0, false
		}
	}

	return 0, false
}
