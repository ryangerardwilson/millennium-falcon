package main

import (
	"os"

	"github.com/ryangerardwilson/millennium-falcon/internal/bootstrap"
	"github.com/ryangerardwilson/millennium-falcon/internal/bots/c3po"
	"github.com/ryangerardwilson/millennium-falcon/internal/bots/k2so"
	"github.com/ryangerardwilson/millennium-falcon/internal/bots/l337"
	"github.com/ryangerardwilson/millennium-falcon/internal/bots/r2d2"
	r3xcli "github.com/ryangerardwilson/millennium-falcon/internal/bots/r3x/cli"
	"github.com/ryangerardwilson/millennium-falcon/internal/cli"
	"github.com/ryangerardwilson/millennium-falcon/internal/cockpit"
	coreconfig "github.com/ryangerardwilson/millennium-falcon/internal/core/config"
)

func main() {
	os.Exit(run(os.Args[1:]))
}

// run lazily dispatches fast bot/config subcommands before entering the full
// ship CLI so latency-critical paths never initialize unrelated subsystems.
func run(args []string) int {
	if len(args) > 0 {
		switch args[0] {
		case "bootstrap":
			return bootstrap.Run(args[1:], os.Stdout, os.Stderr)
		case "config":
			return coreconfig.Run(args[1:], os.Stdout, os.Stderr)
		case "r2d2":
			return r2d2.Run(args[1:])
		case "k2so":
			return k2so.Run(args[1:], os.Stdout, os.Stderr)
		case "c3po":
			return c3po.Run(args[1:], os.Stdout, os.Stderr)
		case "r3x":
			return r3xcli.Command(args[1:], os.Stdin, os.Stdout, os.Stderr)
		case "l337":
			return l337.Run(args[1:])
		case "cockpit", "cp":
			return cockpit.Run(args[1:], os.Stdout, os.Stderr)
		}
	}
	return cli.Run(args, nil, os.Stdout, os.Stderr)
}
