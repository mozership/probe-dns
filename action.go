package main

import (
	"github.com/hashicorp/go-hclog"
	"github.com/mozership/probe/sdk"
)

// Action sends the DNS query of a step.
type Action struct {
	log hclog.Logger
}

// keeps are the kinds of guard the action keeps to, as action.yml declares
// them: a query writes nothing, and it is sent only to a server the run
// allows.
var keeps = []string{sdk.KindReadOnly, sdk.KindAllowHost}

// Run sends the query in with, under no guard.
func (a *Action) Run(with map[string]any) (map[string]any, error) {
	ret, _, err := a.RunStep(sdk.Call{With: with})
	return ret, err
}

// RunStep sends the query in call.With under the guard of the run, which
// may allow only some hosts.
func (a *Action) RunStep(call sdk.Call) (map[string]any, map[string]any, error) {
	if a.log == nil {
		a.log = hclog.NewNullLogger()
	}
	sdk.LogParams(a.log, "received dns request parameters", call.With)

	ret, err := Request(call.With, WithGuard(call.Guard))
	sdk.LogOutcome(a.log, "dns query", ret, err)

	return ret, nil, err
}
