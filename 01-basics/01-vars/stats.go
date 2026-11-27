package vars

import "math"

// ClampHP adds delta to current and clamps the result between zero and maxHP.
// A negative maxHP is treated as zero.
func ClampHP(current, delta, maxHP int) int {
	// Limit delta so the sum fits in an int.
	minDelta := math.MinInt - min(current, 0)
	maxDelta := math.MaxInt - max(current, 0)
	delta = min(max(delta, minDelta), maxDelta)

	return max(0, min(current+delta, maxHP))
}

// SimulateRegen applies healing ticks until HP is full or the ticks run out.
func SimulateRegen(startHP, maxHP, regenPerTick, ticks int) (finalHP int, ticksUsed int) {
	maxHP = max(0, maxHP)
	finalHP = ClampHP(startHP, 0, maxHP)
	if ticks <= 0 || regenPerTick <= 0 || finalHP == maxHP {
		return finalHP, 0
	}

	for range ticks {
		finalHP = ClampHP(finalHP, regenPerTick, maxHP)
		ticksUsed++
		if finalHP == maxHP {
			break
		}
	}

	return finalHP, ticksUsed
}
