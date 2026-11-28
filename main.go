// Command probe-dns is the dns action of Probe as an external action: it
// asks a DNS server for the records of a name, and returns what the server
// answered.
package main

import (
	"github.com/hashicorp/go-hclog"
	"github.com/mozership/probe/sdk"
)

func main() {
	sdk.Serve(func(log hclog.Logger) sdk.Action {
		return &Action{log: log}
	})
}
