// cmd/aws-clip/main.go - Provide the aws-clip process entry point.

// Command aws-clip provides guarded profile and session operations backed by
// an installed AWS CLI v2.
package main

import (
	"os"

	"github.com/neon1llc/aws-clip/internal/cli"
)

// Exit with the status the CLI reports
func main() {
	os.Exit(cli.Main(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}
