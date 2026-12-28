package main

import (
	"fmt"
	"os"
	"path/filepath"
	"syscall"

	"github.com/mniak/gobuildrun/internal/cli"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "gobuildrun <file.go|directory> [program-args...]",
	Short: "Build and run a Go program from any package",
	Long:  "Builds a Go package and executes the resulting binary, forwarding any additional arguments to it.",
	Args:  cobra.MinimumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		home := os.Getenv("HOME")
		if home == "" {
			cli.Fail("Failed to locate home directory: HOME is not set")
		}

		cwd, err := os.Getwd()
		cli.FailErrMsg(err, "Failed to resolve module: failed to get absolute path")

		target := args[0]
		programArgs := args[1:]

		res, err := resolve(target, cwd)
		cli.FailErrMsg(err, "Failed to resolve module")

		binariesDir := filepath.Join(home, ".local", "bin", "gobuildrun-bin")
		cli.FailErrMsg(os.MkdirAll(binariesDir, 0o755), "Failed to create target dir")
		output := filepath.Join(binariesDir, res.binaryName)

		if failure := build(res.moduleDir, res.packageRel, output); failure != nil {
			if info, err := os.Stat(output); err != nil || !info.Mode().IsRegular() {
				fmt.Fprintf(os.Stderr, "gobuildrun: build failed (%s); no previous build to run\n", failure.reason)
				code := failure.exitCode
				if code < 1 || code > 255 {
					code = 1
				}
				os.Exit(code)
			}
			fmt.Fprintf(os.Stderr, "gobuildrun: build failed (%s); running the last successful build: %s\n", failure.reason, output)
		}

		argv := append([]string{output}, programArgs...)
		cli.FailErrMsg(syscall.Exec(output, argv, os.Environ()), "Failed to run program")
	},
}

var installCmd = &cobra.Command{
	Use:   "install <file.go|directory> [name]",
	Short: "Build and install a Go program to ~/.bin",
	Long:  "Builds a Go package and installs the resulting binary to ~/.local/bin with the given name.",
	Args:  cobra.RangeArgs(1, 2),
	Run: func(cmd *cobra.Command, args []string) {
		home := os.Getenv("HOME")
		if home == "" {
			cli.Fail("Failed to locate home directory: HOME is not set")
		}

		cwd, err := os.Getwd()
		cli.FailErrMsg(err, "Failed to resolve module: failed to get absolute path")

		target := args[0]
		res, err := resolve(target, cwd)
		cli.FailErrMsg(err, "Failed to resolve module")

		name := filepath.Base(filepath.Join(res.moduleDir, res.packageRel))
		if len(args) == 2 {
			name = args[1]
		}

		binDir := filepath.Join(home, ".local", "bin")
		cli.FailErrMsg(os.MkdirAll(binDir, 0o755), "Failed to create target dir")
		output := filepath.Join(binDir, name)

		if failure := build(res.moduleDir, res.packageRel, output); failure != nil {
			cli.Failf("gobuildrun: build failed (%s)", failure.reason)
		}
		fmt.Fprintf(os.Stderr, "Installed %s\n", output)
	},
}

func execute() {
	rootCmd.Flags().SetInterspersed(false)
	rootCmd.AddCommand(installCmd)
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}
