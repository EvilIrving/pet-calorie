//go:generate go run ./cmd/genicon

package main

import (
	"os"

	"github.com/nsgo-dev/nsgo"
	"github.com/nsgo-dev/nsgo/core"
)

func main() {
	if handled, code := runCLI(os.Args[1:], os.Stdout, os.Stderr); handled {
		os.Exit(code)
	}
	nsgo.Run(
		App,
		nsgo.WindowSize(1024, 760),
		nsgo.WindowConstraints(core.WindowConstraints{
			MinWidth:  360,
			MinHeight: 560,
		}),
	)
}
