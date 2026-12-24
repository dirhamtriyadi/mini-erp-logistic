package visits

import "testing"

func TestCompareWeight(t *testing.T) {
	weight := func(n float64) *float64 { return &n }
	tests := []struct {
		name                 string
		visit                Visit
		status               string
		expected, difference *float64
	}{
		{"over", Visit{Loads: []Load{{Qty: 100, UnitWeightKG: weight(12.5)}}, Weighing: &Weighing{NetWeight: weight(1270)}}, "over", weight(1250), weight(20)},
		{"under", Visit{Loads: []Load{{Qty: 100, UnitWeightKG: weight(12.5)}}, Weighing: &Weighing{NetWeight: weight(1230)}}, "under", weight(1250), weight(-20)},
		{"exact fractional sum", Visit{Loads: []Load{{Qty: 1.5, UnitWeightKG: weight(.333)}, {Qty: 1.5, UnitWeightKG: weight(.333)}}, Weighing: &Weighing{NetWeight: weight(.999)}}, "equal", weight(.999), weight(0)},
		{"round once", Visit{Loads: []Load{{Qty: 1.5, UnitWeightKG: weight(.333)}}, Weighing: &Weighing{NetWeight: weight(.501)}}, "over", weight(.5), weight(.001)},
		{"mixed missing", Visit{Loads: []Load{{Qty: 100, UnitWeightKG: weight(12.5)}, {Qty: 1}}, Weighing: &Weighing{NetWeight: weight(1250)}}, "missing_reference", nil, nil},
		{"missing empty", Visit{Loads: []Load{{Qty: 2, UnitWeightKG: weight(12.5)}}, Weighing: &Weighing{LoadedWeight: weight(5000)}}, "missing_empty", weight(25), nil},
		{"only empty weighed", Visit{Loads: []Load{{Qty: 2, UnitWeightKG: weight(12.5)}}, Weighing: &Weighing{EmptyWeight: weight(4000)}}, "not_weighed", weight(25), nil},
		{"not weighed", Visit{Loads: []Load{{Qty: 2, UnitWeightKG: weight(12.5)}}}, "not_weighed", weight(25), nil},
		{"empty", Visit{Loads: []Load{}}, "no_loads", nil, nil},
		{"cancelled", Visit{Status: CancelWaitingExit, Loads: []Load{{Qty: 100, UnitWeightKG: weight(12.5)}}}, "cancelled", nil, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := CompareWeight(tt.visit)
			if got.Status != tt.status {
				t.Fatalf("%+v", got)
			}
			for _, pair := range [][2]*float64{{got.ExpectedNetWeight, tt.expected}, {got.Difference, tt.difference}} {
				if (pair[0] == nil) != (pair[1] == nil) || (pair[0] != nil && *pair[0] != *pair[1]) {
					t.Fatalf("got %+v", got)
				}
			}
		})
	}
}
