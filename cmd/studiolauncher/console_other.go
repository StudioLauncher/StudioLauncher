//go:build !windows

package main

// attachConsole reports that standard output and error are usable; on
// these systems they are inherited from the starting process.
func attachConsole() bool { return true }
