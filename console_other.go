//go:build !windows

package main

import (
	"os"
	"os/exec"
)

func setupConsole() {}

func ownWindow(c *exec.Cmd) { c.Stdout, c.Stderr = os.Stdout, os.Stderr }
