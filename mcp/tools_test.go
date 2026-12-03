package main

import (
	"encoding/json"
	"reflect"
	"testing"
)

func TestDatasetFilters(t *testing.T) {
	data := testData(t)
	for _, spec := range datasetSpecs {
		t.Run(spec.name, func(t *testing.T) {
			original := data.datasets[spec.name]
			full, toolErr, err := data.filtered(spec, nil)
			if err != nil || toolErr != nil || !reflect.DeepEqual(full, original.fields) {
				t.Fatalf("got %v, %v, %v; want original document", full, toolErr, err)
			}
			if full["metadata"] != nil || full["snapshot_id"] != nil {
				t.Errorf("got internal metadata/snapshot_id in %s response, want omitted", spec.name)
			}
			for _, filter := range spec.filters {
				for id, row := range original.indexes[filter.collection] {
					args := map[string]json.RawMessage{filter.argument: json.RawMessage(`"` + id + `"`)}
					got, toolErr, err := data.filtered(spec, args)
					if err != nil || toolErr != nil {
						t.Fatalf("got %v, %v; want nil", toolErr, err)
					}
					want, _ := json.Marshal([]json.RawMessage{row})
					if string(got[filter.collection]) != string(want) {
						t.Errorf("got %s, want %s", got[filter.collection], want)
					}
					for key, value := range original.fields {
						if key != filter.collection && string(got[key]) != string(value) {
							t.Errorf("got changed field %s, want preservation", key)
						}
					}
				}
				for _, bad := range []struct {
					raw, code string
				}{
					{`""`, filter.errorCode}, {`"missing"`, filter.errorCode},
					{`null`, "INVALID_ARGUMENTS"}, {`42`, "INVALID_ARGUMENTS"},
				} {
					_, toolErr, err := data.filtered(spec, map[string]json.RawMessage{filter.argument: json.RawMessage(bad.raw)})
					if err != nil || toolErr == nil || toolErr.Code != bad.code {
						t.Errorf("got error %v, %v; want %s", toolErr, err, bad.code)
					}
				}
			}
			got, _, _ := data.filtered(spec, nil)
			if !reflect.DeepEqual(got, full) {
				t.Error("got mutated original document, want unchanged snapshot")
			}
		})
	}
}

func TestPolicyCombinedFilters(t *testing.T) {
	data := testData(t)
	got, toolErr, err := data.filtered(datasetSpecs[0], map[string]json.RawMessage{
		"policy_id": json.RawMessage(`"POL-001"`), "region_id": json.RawMessage(`"REG-FR"`),
	})
	if err != nil || toolErr != nil {
		t.Fatalf("got %v, %v; want nil", toolErr, err)
	}
	for _, key := range []string{"policies", "regional_rules"} {
		var rows []json.RawMessage
		if err := json.Unmarshal(got[key], &rows); err != nil || len(rows) != 1 {
			t.Errorf("got %s, want one-row array", got[key])
		}
	}
}

func TestArguments(t *testing.T) {
	for _, raw := range []string{`null`, `[]`, `{"extra":true}`} {
		_, err := arguments(json.RawMessage(raw), map[string]any{})
		if err == nil || err.Code != "INVALID_ARGUMENTS" {
			t.Errorf("got %v for %s, want INVALID_ARGUMENTS", err, raw)
		}
	}
}
