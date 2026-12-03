package main

import (
	"encoding/json"
	"io/fs"
	"math"
	"testing"
	"testing/fstest"
)

func testData(t *testing.T) *operationData {
	t.Helper()
	got, err := loadData(operationsFS)
	if err != nil {
		t.Fatal(err)
	}
	return got
}

func fixtureFS(t *testing.T) fstest.MapFS {
	t.Helper()
	result := fstest.MapFS{}
	for _, spec := range datasetSpecs {
		name := "data/operations/" + spec.file
		raw, err := fs.ReadFile(operationsFS, name)
		if err != nil {
			t.Fatal(err)
		}
		result[name] = &fstest.MapFile{Data: raw}
	}
	return result
}

func editFixture(t *testing.T, source fstest.MapFS, file string, edit func(map[string]any)) {
	t.Helper()
	name := "data/operations/" + file
	var doc map[string]any
	if err := json.Unmarshal(source[name].Data, &doc); err != nil {
		t.Fatal(err)
	}
	edit(doc)
	raw, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	source[name] = &fstest.MapFile{Data: raw}
}

func fixtureRow(doc map[string]any, collection string) map[string]any {
	return doc[collection].([]any)[0].(map[string]any)
}

func TestLoadData(t *testing.T) {
	tests := []struct {
		name string
		edit func(*testing.T, fstest.MapFS)
		want int64
		fail bool
	}{
		{"baseline", nil, 1040, false},
		{"missing file", func(t *testing.T, source fstest.MapFS) {
			delete(source, "data/operations/regions.json")
		}, 0, true},
		{"malformed JSON", func(t *testing.T, source fstest.MapFS) {
			source["data/operations/regions.json"].Data = []byte("{")
		}, 0, true},
		{"invalid metadata", func(t *testing.T, source fstest.MapFS) {
			editFixture(t, source, "regions.json", func(doc map[string]any) { doc["metadata"] = nil })
		}, 0, true},
		{"missing collection", func(t *testing.T, source fstest.MapFS) {
			editFixture(t, source, "regions.json", func(doc map[string]any) { delete(doc, "regions") })
		}, 0, true},
		{"missing ID", func(t *testing.T, source fstest.MapFS) {
			editFixture(t, source, "regions.json", func(doc map[string]any) { delete(fixtureRow(doc, "regions"), "id") })
		}, 0, true},
		{"duplicate ID", func(t *testing.T, source fstest.MapFS) {
			editFixture(t, source, "regions.json", func(doc map[string]any) {
				doc["regions"] = append(doc["regions"].([]any), fixtureRow(doc, "regions"))
			})
		}, 0, true},
		{"zero multiplier", func(t *testing.T, source fstest.MapFS) {
			editFixture(t, source, "gift-types.json", func(doc map[string]any) {
				fixtureRow(doc, "gift_types")["gift_units_per_item"] = 0
			})
		}, 0, true},
		{"unknown reindeer", func(t *testing.T, source fstest.MapFS) {
			editFixture(t, source, "reindeer-availability.json", func(doc map[string]any) {
				fixtureRow(doc, "reindeer_availability")["reindeer_id"] = "missing"
			})
		}, 0, true},
		{"negative capacity", func(t *testing.T, source fstest.MapFS) {
			editFixture(t, source, "reindeer-availability.json", func(doc map[string]any) {
				fixtureRow(doc, "reindeer_availability")["remaining_capacity_gu"] = -1
			})
		}, 0, true},
		{"missing available", func(t *testing.T, source fstest.MapFS) {
			editFixture(t, source, "reindeer-availability.json", func(doc map[string]any) {
				delete(fixtureRow(doc, "reindeer_availability"), "available")
			})
		}, 0, true},
		{"missing snapshot", func(t *testing.T, source fstest.MapFS) {
			editFixture(t, source, "weather-conditions.json", func(doc map[string]any) { delete(doc, "snapshot_id") })
		}, 0, true},
		{"unknown region reference", func(t *testing.T, source fstest.MapFS) {
			editFixture(t, source, "weather-conditions.json", func(doc map[string]any) {
				fixtureRow(doc, "weather_conditions")["region_id"] = "missing"
			})
		}, 0, true},
		{"unknown gift reference", func(t *testing.T, source fstest.MapFS) {
			editFixture(t, source, "delivery-requests.json", func(doc map[string]any) {
				fixtureRow(doc, "delivery_requests")["gift_type_id"] = "missing"
			})
		}, 0, true},
		{"incorrect request capacity", func(t *testing.T, source fstest.MapFS) {
			editFixture(t, source, "delivery-requests.json", func(doc map[string]any) {
				fixtureRow(doc, "delivery_requests")["required_capacity_gu"] = 101
			})
		}, 0, true},
		{"unavailable capacity excluded", func(t *testing.T, source fstest.MapFS) {
			editFixture(t, source, "reindeer-availability.json", func(doc map[string]any) {
				rows := doc["reindeer_availability"].([]any)
				rows[2].(map[string]any)["remaining_capacity_gu"] = 100
			})
		}, 1040, false},
		{"available capacity derived", func(t *testing.T, source fstest.MapFS) {
			editFixture(t, source, "reindeer-availability.json", func(doc map[string]any) {
				fixtureRow(doc, "reindeer_availability")["remaining_capacity_gu"] = 190
			})
		}, 1030, false},
		{"sum overflow", func(t *testing.T, source fstest.MapFS) {
			editFixture(t, source, "reindeer.json", func(doc map[string]any) {
				for _, row := range doc["reindeer"].([]any) {
					row.(map[string]any)["max_capacity_gu"] = int64(math.MaxInt64)
				}
			})
			editFixture(t, source, "reindeer-availability.json", func(doc map[string]any) {
				fixtureRow(doc, "reindeer_availability")["remaining_capacity_gu"] = int64(math.MaxInt64)
			})
		}, 0, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			source := fixtureFS(t)
			if tt.edit != nil {
				tt.edit(t, source)
			}
			got, err := loadData(source)
			if (err != nil) != tt.fail {
				t.Fatalf("got error %v, want failure %v", err, tt.fail)
			}
			if !tt.fail && got.available != tt.want {
				t.Errorf("got capacity %d, want %d", got.available, tt.want)
			}
		})
	}
}
