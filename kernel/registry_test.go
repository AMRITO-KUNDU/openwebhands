package kernel

import (
	"context"
	"errors"
	"strings"
	"testing"

	"openwebhands/contracts"
)

// recorder is a test plugin that appends its lifecycle to a shared log.
type recorder struct {
	name     string
	manifest contracts.Manifest
	log      *[]string
	failAt   string // "init" or "start" to fail
}

func (p *recorder) Name() string { return p.name }
func (p *recorder) Manifest() contracts.Manifest {
	if p.manifest.Name != "" || p.manifest.Version != "" {
		return p.manifest
	}
	return contracts.Manifest{Name: p.name, Version: "0.1.0"}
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

func TestRegistryRejectsInvalidManifestsBeforeStarting(t *testing.T) {
	tests := []struct {
		name string
		p    *recorder
		want string
	}{
		{
			name: "mismatched name",
			p:    &recorder{name: "plugin-a", manifest: contracts.Manifest{Name: "other", Version: "0.1.0"}},
			want: "manifest name",
		},
		{
			name: "missing version",
			p:    &recorder{name: "plugin-a", manifest: contracts.Manifest{Name: "plugin-a"}},
			want: "manifest version",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var log []string
			tt.p.log = &log
			if err := NewRegistry(tt.p).Start(context.Background(), Dependencies{}); err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("Start error = %v, want containing %q", err, tt.want)
			}
			if len(log) != 0 {
				t.Fatalf("plugin started before validation: %v", log)
			}
		})
	}
}

func TestRegistryRejectsDuplicateRegistrations(t *testing.T) {
	var log []string
	duplicate := NewRegistry(
		&recorder{name: "plugin-a", log: &log},
		&recorder{name: "plugin-a", log: &log},
	)
	if err := duplicate.Start(context.Background(), Dependencies{}); err == nil || !strings.Contains(err.Error(), "duplicate") {
		t.Fatalf("Start error = %v, want duplicate registration", err)
	}
	if len(log) != 0 {
		t.Fatalf("duplicate plugins started before validation: %v", log)
	}

	var addLog []string
	r := NewRegistry(&recorder{name: "plugin-a", log: &addLog})
	if err := r.Start(context.Background(), Dependencies{}); err != nil {
		t.Fatal(err)
	}
	before := len(addLog)
	if err := r.Add(context.Background(), &recorder{name: "plugin-a", log: &addLog}, Dependencies{}); err == nil || !strings.Contains(err.Error(), "duplicate") {
		t.Fatalf("Add error = %v, want duplicate registration", err)
	}
	if len(addLog) != before {
		t.Fatalf("duplicate plugin initialized: %v", addLog)
	}
}
