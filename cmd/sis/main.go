package main

import (
	"os"

	"github.com/cgartlab/SwiftInstall/internal/cli"
)

var (
	// Version is the product version. Release builds override it via
	// -ldflags "-X main.Version=<tag>". A plain `go build` says "dev": a local
	// binary reporting an old release number is a lie that wastes someone's
	// afternoon chasing a bug that was fixed long ago.
	Version = "dev"
	Commit  = "none"
	Date    = "unknown"
)

func main() {
	if err := cli.Execute(Version, Commit, Date); err != nil {
		os.Stderr.WriteString(err.Error() + "\n")
		os.Exit(1)
	}
}
