//go:build darwin || linux

package main

import (
	"os"
	"syscall"
)

func forward(path string, args []string) error {
	return syscall.Exec(path, append([]string{path}, args...), os.Environ())
}
