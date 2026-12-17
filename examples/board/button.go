//go:build stm32 || rp2040 || esp32 || esp32c3 || nrf || sam || teensy || fe310 || hid || xiao

package board

import (
	"machine"
	"time"
)

// PeekButton waits for a pin press to finish and returns how long the button
// was held down. Hardware watchdogs are serviced while waiting.
func PeekButton(p machine.Pin) time.Duration {
	now := time.Now()
	time.Sleep(time.Millisecond * 10)
	for !p.Get() {
		time.Sleep(time.Millisecond)
		updateWatchdog()
	}
	return time.Since(now)
}
