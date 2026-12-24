package ui

import "time"

// DurationAdd increases dur by delta steps, a step being one tenth of dur's
// order of magnitude (10 ms for 100 ms, 1 s for 10 s): a simple adjustment
// mechanism for timers. delta counts steps, it is not a duration. A dur under
// 10 ns has a step of 0.
func DurationAdd(dur, delta time.Duration) time.Duration {
	l := pow10(log10(dur) - 1)

	return dur + time.Duration(delta)*l
}

// DurationSub decreases dur by delta steps, mirroring DurationAdd.
func DurationSub(dur, delta time.Duration) time.Duration {
	l := pow10(log10(dur) - 1)

	return dur - time.Duration(delta)*l
}

// pow10 computes 10^exp where exp is the integer value of a duration.
func pow10(exp time.Duration) time.Duration {
	if exp < 0 {
		return 0
	}

	result := time.Duration(1)
	for i := time.Duration(0); i < exp; i++ {
		result *= 10
	}
	return result
}

// log10 returns the integer base-10 logarithm for positive durations.
func log10(n time.Duration) time.Duration {
	if n <= 0 {
		return 0
	}

	log := time.Duration(0)
	for n >= 10 {
		n /= 10
		log++
	}
	return log
}
