package stdio

import (
	"context"
	"openwebhands/contracts"
	"openwebhands/kernel"
)

type StdIOProtocol struct {
	browser contracts.Browser
	mapper  contracts.PageMapper
}

func (p *StdIOProtocol) Name() string { return "protocol-stdio" }

func (p *StdIOProtocol) Manifest() contracts.Manifest {
	return contracts.Manifest{
		Name:     "protocol-stdio",
		Version:  "0.1.0",
		Language: "go",
		Entry:    ".",
		Provides: []string{"stdio"},
	}
}

func (p *StdIOProtocol) Init(ctx context.Context, deps kernel.Dependencies) error {
	p.browser = deps.Browser
	p.mapper = deps.Mapper
	return nil
}

func (p *StdIOProtocol) Start(ctx context.Context) error {
	return nil
}

func (p *StdIOProtocol) Stop(ctx context.Context) error { return nil }
