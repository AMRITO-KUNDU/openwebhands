package kernel

import (
	"context"
	"errors"
	"strings"
	"testing"

	"agentbrowser/contracts"
)

// recorder is a test plugin that appends its lifecycle to a shared log.
type recorder struct {
	name    string
	log     *[]string
	failAt  string // "init" or "start" to fail
}

func (p *recorder) Name() string { return p.name }
func (p *recorder) Manifest() contracts.Manifest {
	return contracts.Manifest{Name: p.name}
}
func (p *recorder) Init(ctx context.Context, deps Dependencies) error {
	*p.log = append(*p.log, "init:"+p.name)
	if p.failAt == "init" {
		return errors.New("boom")
	}
	return nil
}
func (p *recorder) Start(ctx context.Context) error {
	*p.log = append(*p.log, "start:"+p.name)
	if p.failAt == "start" {
		return errors.New("boom")
	}
	return nil
}
func (p *recorder) Stop(ctx context.Context) error {
	*p.log = append(*p.log, "stop:"+p.name)
	return nil
}

func TestRegistryLifecycleOrder(t *testing.T) {
	var log []string
	r := NewRegistry(
		&recorder{name: "a", log: &log},
		&recorder{name: "b", log: &log},
	)
	if err := r.Start(context.Background(), Dependencies{}); err != nil {
		t.Fatal(err)
	}
	r.Stop(context.Background())

	got := strings.Join(log, " ")
	want := "init:a start:a init:b start:b stop:b stop:a"
	if got != want {
		t.Errorf("lifecycle = %q, want %q", got, want)
	}
	if names := r.Names(); len(names) != 2 || names[0] != "a" {
		t.Errorf("Names = %v", names)
	}
}

func TestRegistryStopsStartedOnFailure(t *testing.T) {
	var log []string
	r := NewRegistry(
		&recorder{name: "a", log: &log},
		&recorder{name: "b", log: &log, failAt: "start"},
		&recorder{name: "c", log: &log},
	)
	if err := r.Start(context.Background(), Dependencies{}); err == nil {
		t.Fatal("expected an error")
	}
	got := strings.Join(log, " ")
	// c must never run; b and a must be stopped.
	if strings.Contains(got, "init:c") {
		t.Errorf("c should not have started: %q", got)
	}
	if !strings.Contains(got, "stop:b") || !strings.Contains(got, "stop:a") {
		t.Errorf("started plugins should be stopped: %q", got)
	}
}
