package visits

import (
	"math/big"
	"strconv"
)

type WeightComparison struct {
	ExpectedNetWeight     *float64 `json:"expected_net_weight"`
	ActualNetWeight       *float64 `json:"actual_net_weight"`
	Difference            *float64 `json:"difference"`
	Status                string   `json:"status" enums:"no_loads,missing_reference,not_weighed,missing_empty,equal,over,under,cancelled"`
	MissingReferenceCount int      `json:"missing_reference_count"`
}

// Fixed-decimal operands prevent binary floating point accumulation from
// changing the direction of a 0.001 kg discrepancy. Round once after summing.
func decimalWeight(value float64) *big.Rat {
	n, _ := new(big.Rat).SetString(strconv.FormatFloat(value, 'f', 3, 64))
	return n
}
func CompareWeight(v Visit) WeightComparison {
	c := WeightComparison{Status: "no_loads"}
	if v.Cancellation != nil || v.Status == CancelRequested || v.Status == CancelWaitingExit || v.Outcome == "cancelled" {
		c.Status = "cancelled"
		return c
	}
	if v.Weighing != nil && v.Weighing.NetWeight != nil {
		actual := *v.Weighing.NetWeight
		c.ActualNetWeight = &actual
	}
	if len(v.Loads) == 0 {
		return c
	}
	total := new(big.Rat)
	for _, l := range v.Loads {
		if l.UnitWeightKG == nil {
			c.MissingReferenceCount++
			continue
		}
		total.Add(total, new(big.Rat).Mul(decimalWeight(l.Qty), decimalWeight(*l.UnitWeightKG)))
	}
	if c.MissingReferenceCount > 0 {
		c.Status = "missing_reference"
		return c
	}
	expected, _ := strconv.ParseFloat(total.FloatString(3), 64)
	c.ExpectedNetWeight = &expected
	c.Status = "not_weighed"
	if c.ActualNetWeight == nil {
		// Loaded weighing done without an empty weight: net cannot be derived.
		if v.Weighing != nil && v.Weighing.LoadedWeight != nil {
			c.Status = "missing_empty"
		}
		return c
	}
	expectedExact, _ := new(big.Rat).SetString(total.FloatString(3))
	delta := new(big.Rat).Sub(decimalWeight(*c.ActualNetWeight), expectedExact)
	difference, _ := strconv.ParseFloat(delta.FloatString(3), 64)
	c.Difference = &difference
	c.Status = "equal"
	if delta.Sign() > 0 {
		c.Status = "over"
	} else if delta.Sign() < 0 {
		c.Status = "under"
	}
	return c
}
