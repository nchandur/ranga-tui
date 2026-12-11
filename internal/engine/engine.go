package engine

import (
	"context"
	"time"
)

type Engine interface {
	BestMove(ctx context.Context, moves []string, lim Limits) (Result, error)
	Close() error
}

type Limits struct {
	MoveTime time.Duration
	Depth    int
	Nodes    int64
}

type Result struct {
	Move      string // UCI long algebraic
	ScoreCP   int    // centipawns from the engine's point of view
	MateIn    int    // non-zero if a forced mate was found
	HasScore  bool
}
