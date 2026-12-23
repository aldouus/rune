// Command rune links a Go app with the matching prebuilt Rune engine.
package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		var status *exec.ExitError
		if errors.As(err, &status) {
			os.Exit(status.ExitCode())
		}
		fmt.Fprintln(os.Stderr, "rune:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	const usage = "use rune build, run, test, vet, or sdk [target]"
	if len(args) == 0 {
		return errors.New(usage)
	}
	target := runtime.GOOS + "-" + runtime.GOARCH
	switch args[0] {
	case "sdk":
		if len(args) > 2 {
			return errors.New(usage)
		}
		if len(args) == 2 {
			target = args[1]
		}
	case "build", "run", "test", "vet":
		if os.Getenv("GOOS") != "" && os.Getenv("GOOS") != runtime.GOOS ||
			os.Getenv("GOARCH") != "" && os.Getenv("GOARCH") != runtime.GOARCH {
			return errors.New("use rune sdk with an explicit target for cross compilation")
		}
	default:
		return errors.New(usage)
	}
	dir, err := sdk(target)
	if err != nil {
		return err
	}
	if args[0] == "sdk" {
		fmt.Println(dir)
		return nil
	}
	// Include the content-addressed path in the Go build cache key.
	flags := fmt.Sprintf("%q %s", "-L"+filepath.ToSlash(dir), os.Getenv("CGO_LDFLAGS"))
	if runtime.GOOS == "windows" {
		flags += " -Wl,--stack,16777216"
	}
	// Exclude the source checkout's target/debug library search path.
	cmd := exec.Command("go", args[0], "-tags=rune_custom")
	cmd.Args = append(cmd.Args, args[1:]...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	cmd.Env = append(os.Environ(), "CGO_ENABLED=1", "CGO_LDFLAGS="+strings.TrimSpace(flags))
	if runtime.GOOS == "darwin" && os.Getenv("MACOSX_DEPLOYMENT_TARGET") == "" {
		cmd.Env = append(cmd.Env, "MACOSX_DEPLOYMENT_TARGET=14.0")
	}
	return cmd.Run()
}
