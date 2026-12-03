// Command probe runs the local Chromium probes (test/probes) in the test
// image, apart from the rest of the gate:
//
//	go run ./scripts/probe
package main

import (
	"fmt"
	"os"
	"os/exec"

	"github.com/at-least/ciderui/internal/kit"
)

func main() {
	if len(os.Args) != 1 {
		fmt.Fprintln(os.Stderr, "usage: go run ./scripts/probe")
		os.Exit(2)
	}
	cmd := exec.Command("go", "run", "./scripts/docker", "go", "test", "-count=1", "-tags", "browser", "./test/probes")
	cmd.Dir = kit.Root
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		os.Exit(1)
	}
}
