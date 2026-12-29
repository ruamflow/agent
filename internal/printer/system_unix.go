//go:build !windows

package printer

// System returns the driver for this operating system.
func System() Driver { return NewCUPS() }
