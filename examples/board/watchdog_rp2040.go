//go:build rp2040

package board

import "machine"

func updateWatchdog() {
	machine.Watchdog.Update()
}
