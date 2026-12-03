package main

import (
	"encoding/json"
	"math"
	"reflect"
	"testing"
)

func TestCapacity(t *testing.T) {
	data := testData(t)
	tests := []struct {
		name, region, gift, count string
		wantUnits, wantRequired   int64
		wantSufficient            bool
		wantError                 string
	}{
		{"contract", "REG-DE", "GIFT-STD", "100", 1, 100, true, ""},
		{"zero", "REG-DE", "GIFT-HVY", "0", 3, 0, true, ""},
		{"exact threshold", "REG-DE", "GIFT-STD", "1040", 1, 1040, true, ""},
		{"insufficient", "REG-DE", "GIFT-STD", "1041", 1, 1041, false, ""},
		{"fragile", "REG-IS", "GIFT-FRG", "80", 1, 80, true, ""},
		{"heavy", "REG-UK", "GIFT-HVY", "50", 3, 150, true, ""},
		{"temperature", "REG-NO", "GIFT-TMP", "60", 2, 120, true, ""},
		{"other region", "REG-FR", "GIFT-STD", "100", 1, 100, true, ""},
		{"max integer", "REG-DE", "GIFT-STD", "9223372036854775807", 1, math.MaxInt64, false, ""},
		{"decimal notation", "REG-DE", "GIFT-STD", "100.0", 0, 0, false, "INVALID_GIFT_COUNT"},
		{"exponent notation", "REG-DE", "GIFT-STD", "1e2", 0, 0, false, "INVALID_GIFT_COUNT"},
		{"zero exponent notation", "REG-DE", "GIFT-STD", "0e2", 0, 0, false, "INVALID_GIFT_COUNT"},
		{"unknown region first", "bad", "bad", "-1", 0, 0, false, "UNKNOWN_REGION"},
		{"unknown gift second", "REG-DE", "bad", "-1", 0, 0, false, "UNKNOWN_GIFT_TYPE"},
		{"negative", "REG-DE", "GIFT-STD", "-1", 0, 0, false, "INVALID_GIFT_COUNT"},
		{"fractional", "REG-DE", "GIFT-STD", "1.5", 0, 0, false, "INVALID_GIFT_COUNT"},
		{"fractional exponent", "REG-DE", "GIFT-STD", "1e-2", 0, 0, false, "INVALID_GIFT_COUNT"},
		{"missing", "REG-DE", "GIFT-STD", "", 0, 0, false, "INVALID_GIFT_COUNT"},
		{"null", "REG-DE", "GIFT-STD", "null", 0, 0, false, "INVALID_GIFT_COUNT"},
		{"string", "REG-DE", "GIFT-STD", `"100"`, 0, 0, false, "INVALID_GIFT_COUNT"},
		{"boolean", "REG-DE", "GIFT-STD", "true", 0, 0, false, "INVALID_GIFT_COUNT"},
		{"array", "REG-DE", "GIFT-STD", "[]", 0, 0, false, "INVALID_GIFT_COUNT"},
		{"out of range", "REG-DE", "GIFT-STD", "9223372036854775808", 0, 0, false, "INVALID_GIFT_COUNT"},
		{"product overflow", "REG-DE", "GIFT-HVY", "3074457345618258603", 0, 0, false, "INVALID_GIFT_COUNT"},
		{"huge exponent", "REG-DE", "GIFT-STD", "1e999999999", 0, 0, false, "INVALID_GIFT_COUNT"},
		{"tiny exponent", "REG-DE", "GIFT-STD", "1e-999999999", 0, 0, false, "INVALID_GIFT_COUNT"},
		{"no float rounding", "REG-DE", "GIFT-STD", "1.0000000000000000001", 0, 0, false, "INVALID_GIFT_COUNT"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			args := map[string]json.RawMessage{
				"region_id":    json.RawMessage(`"` + tt.region + `"`),
				"gift_type_id": json.RawMessage(`"` + tt.gift + `"`),
			}
			if tt.count != "" {
				args["gift_count"] = json.RawMessage(tt.count)
			}
			for range 2 {
				got, err := data.capacity(args)
				if tt.wantError != "" {
					if err == nil || err.Code != tt.wantError {
						t.Fatalf("got error %v, want %s", err, tt.wantError)
					}
					continue
				}
				if err != nil {
					t.Fatal(err)
				}
				var count int64
				if err := json.Unmarshal(args["gift_count"], &count); err != nil {
					t.Fatal(err)
				}
				want := capacityResult{tt.region, tt.gift, count, tt.wantUnits, tt.wantRequired, 1040, tt.wantSufficient}
				if !reflect.DeepEqual(got, want) {
					t.Errorf("got %+v, want %+v", got, want)
				}
			}
		})
	}
}
