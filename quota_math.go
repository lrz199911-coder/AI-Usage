package main

import "math"

const quotaTotal = 100.0

// Used + Remaining = 100. Old stored quotas are normalized by percentage
// rather than being reinterpreted as a 100-unit absolute amount.
func normalizeRemaining(remaining, oldTotal float64) float64 {
	if math.IsNaN(oldTotal) || math.IsInf(oldTotal, 0) || oldTotal <= 0 {
		oldTotal = quotaTotal
	}
	if math.IsNaN(remaining) || math.IsInf(remaining, 0) {
		remaining = oldTotal
	}
	return math.Max(0, math.Min(quotaTotal, quotaTotal*remaining/oldTotal))
}

func quotaComplement(value float64) float64 {
	// Round to 4 decimal places to avoid showing e.g. 64.30000000000001.
	return math.Round((quotaTotal-value)*10000) / 10000
}
