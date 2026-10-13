package contracts

import "context"

type Agent interface {
	Run(ctx context.Context, task Task) (Result, error)
}

type Task struct {
	Goal     string
	StartURL string
	MaxSteps int
}

type Result struct {
	Answer string
	Steps  int
	Tokens int
}
