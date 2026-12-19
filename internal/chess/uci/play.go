package uci

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

type Limits struct {
	WTime, BTime time.Duration
	WInc, BInc   time.Duration
	MoveTime     time.Duration
}

type Reply struct {
	BestMove string
	Score    Score
	HasScore bool
	Depth    int
}

func (l Limits) command() string {
	if l.MoveTime > 0 {
		return "go movetime " + strconv.FormatInt(max(l.MoveTime.Milliseconds(), 1), 10)
	}

	return fmt.Sprintf("go wtime %d btime %d winc %d binc %d",
		max(l.WTime.Milliseconds(), 1), max(l.BTime.Milliseconds(), 1),
		max(l.WInc.Milliseconds(), 0), max(l.BInc.Milliseconds(), 0))
}

func (l Limits) deadline() time.Duration {
	budget := l.MoveTime
	if budget <= 0 {
		budget = max(l.WTime, l.BTime)
	}

	return budget + stepTimeout
}

func (s *Session) Go(startFEN string, moves []string, lim Limits) (Reply, error) {
	s.busy.Lock()
	defer s.busy.Unlock()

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

func (s *Session) Stop() error {
	return s.send("stop")
}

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
