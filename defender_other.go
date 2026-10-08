//go:build !windows

package main

import "fmt"

func checkDefenderExclusions(paths ...string) error {
	return fmt.Errorf("Defender exclusions are only supported on Windows")
}
