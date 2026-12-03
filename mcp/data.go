package main

import (
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"math"
)

//go:embed data/operations/*.json
var operationsFS embed.FS

// filterSpec describes an optional exact-ID filter on a dataset collection.
type filterSpec struct {
	argument   string
	collection string
	idField    string
	errorCode  string
}

// datasetSpec defines a read-only operational dataset tool and its filters.
type datasetSpec struct {
	name        string
	file        string
	description string
	filters     []filterSpec
}

var datasetSpecs = []datasetSpec{
	{
		name:        "get_delivery_policies",
		file:        "delivery-policies.json",
		description: "Retrieve delivery policies, regional restrictions, and planning assumptions. Optionally select a policy or region; general planning assumptions are always included.",
		filters: []filterSpec{
			{argument: "policy_id", collection: "policies", idField: "id", errorCode: "UNKNOWN_POLICY"},
			{argument: "region_id", collection: "regional_rules", idField: "region_id", errorCode: "UNKNOWN_REGION"},
		},
	},
	{
		name:        "get_delivery_requests",
		file:        "delivery-requests.json",
		description: "Retrieve delivery requests with their destinations, gift types, quantities, capacity requirements, and priorities.",
		filters: []filterSpec{
			{argument: "delivery_request_id", collection: "delivery_requests", idField: "id", errorCode: "UNKNOWN_DELIVERY_REQUEST"},
		},
	},
	{
		name:        "get_gift_types",
		file:        "gift-types.json",
		description: "Retrieve gift types, the transport capacity needed per gift, and special handling requirements.",
		filters: []filterSpec{
			{argument: "gift_type_id", collection: "gift_types", idField: "id", errorCode: "UNKNOWN_GIFT_TYPE"},
		},
	},
	{
		name:        "get_regions",
		file:        "regions.json",
		description: "Retrieve delivery regions, mission distances, and typical weather severity.",
		filters: []filterSpec{
			{argument: "region_id", collection: "regions", idField: "id", errorCode: "UNKNOWN_REGION"},
		},
	},
	{
		name:        "get_reindeer_availability",
		file:        "reindeer-availability.json",
		description: "Retrieve reindeer availability and remaining transport capacity, along with the observation time.",
		filters: []filterSpec{
			{argument: "reindeer_id", collection: "reindeer_availability", idField: "reindeer_id", errorCode: "UNKNOWN_REINDEER"},
		},
	},
	{
		name:        "get_reindeer",
		file:        "reindeer.json",
		description: "Retrieve reindeer profiles, including maximum transport capacity, flight range, specialties, and verified equipment.",
		filters: []filterSpec{
			{argument: "reindeer_id", collection: "reindeer", idField: "id", errorCode: "UNKNOWN_REINDEER"},
		},
	},
	{
		name:        "get_weather_conditions",
		file:        "weather-conditions.json",
		description: "Retrieve regional weather conditions, including temperature, wind speed, severity, and observation times.",
		filters: []filterSpec{
			{argument: "region_id", collection: "weather_conditions", idField: "region_id", errorCode: "UNKNOWN_REGION"},
		},
	},
}

// operationRow holds the typed fields needed to validate cross-dataset references and capacity.
type operationRow struct {
	ID          string `json:"id"`
	RegionID    string `json:"region_id"`
	GiftTypeID  string `json:"gift_type_id"`
	ReindeerID  string `json:"reindeer_id"`
	Units       *int64 `json:"gift_units_per_item"`
	Count       *int64 `json:"gift_count"`
	Required    *int64 `json:"required_capacity_gu"`
	Available   *bool  `json:"available"`
	Remaining   *int64 `json:"remaining_capacity_gu"`
	MaxCapacity *int64 `json:"max_capacity_gu"`
	Handling    *struct {
		RequiredIDs []string `json:"required_reindeer_ids"`
	} `json:"handling_requirement"`
}

// dataset stores a parsed dataset envelope and its per-collection ID indexes.
type dataset struct {
	fields  map[string]json.RawMessage
	indexes map[string]map[string]json.RawMessage
}

// operationData holds all validated operational datasets and precomputed baseline capacity.
type operationData struct {
	datasets  map[string]dataset
	regions   map[string]operationRow
	gifts     map[string]operationRow
	available int64
}

// loadData validates and indexes the embedded snapshot without discarding JSON fields.
func loadData(source fs.FS) (*operationData, error) {
	data := &operationData{datasets: make(map[string]dataset)}
	rows := make(map[string]map[string]operationRow)
	for _, spec := range datasetSpecs {
		raw, err := fs.ReadFile(source, "data/operations/"+spec.file)
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", spec.file, err)
		}
		var fields map[string]json.RawMessage
		if err := json.Unmarshal(raw, &fields); err != nil || fields == nil {
			return nil, fmt.Errorf("%s: expected a JSON object", spec.file)
		}
		var metadata struct {
			Dataset   string `json:"dataset"`
			Version   string `json:"version"`
			Fictional bool   `json:"fictional"`
		}
		if err := json.Unmarshal(fields["metadata"], &metadata); err != nil ||
			metadata.Dataset == "" || metadata.Version == "" || !metadata.Fictional {
			return nil, fmt.Errorf("%s: invalid fictional dataset metadata", spec.file)
		}
		if spec.name == "get_reindeer_availability" || spec.name == "get_weather_conditions" {
			for _, key := range []string{"snapshot_id", "observed_at_utc"} {
				var value string
				if err := json.Unmarshal(fields[key], &value); err != nil || value == "" {
					return nil, fmt.Errorf("%s: missing %s", spec.file, key)
				}
			}
		}
		delete(fields, "metadata")
		delete(fields, "snapshot_id")
		doc := dataset{fields: fields, indexes: make(map[string]map[string]json.RawMessage)}
		for _, filter := range spec.filters {
			var collection []json.RawMessage
			if err := json.Unmarshal(fields[filter.collection], &collection); err != nil || collection == nil {
				return nil, fmt.Errorf("%s: invalid %s array", spec.file, filter.collection)
			}
			index := make(map[string]json.RawMessage)
			typed := make(map[string]operationRow)
			for _, rawRow := range collection {
				var row operationRow
				var ids map[string]json.RawMessage
				if err := json.Unmarshal(rawRow, &row); err != nil {
					return nil, fmt.Errorf("%s: invalid row: %w", spec.file, err)
				}
				if err := json.Unmarshal(rawRow, &ids); err != nil {
					return nil, fmt.Errorf("%s: invalid row object", spec.file)
				}
				var id string
				if err := json.Unmarshal(ids[filter.idField], &id); err != nil || id == "" {
					return nil, fmt.Errorf("%s: missing %s", spec.file, filter.idField)
				}
				if _, exists := index[id]; exists {
					return nil, fmt.Errorf("%s: duplicate ID %q", spec.file, id)
				}
				index[id], typed[id] = rawRow, row
			}
			doc.indexes[filter.collection] = index
			rows[filter.collection] = typed
		}
		data.datasets[spec.name] = doc
	}
	data.regions, data.gifts = rows["regions"], rows["gift_types"]
	for id, row := range data.gifts {
		if row.Units == nil || *row.Units <= 0 {
			return nil, fmt.Errorf("gift %s: units must be positive", id)
		}
		if row.Handling != nil {
			for _, reindeerID := range row.Handling.RequiredIDs {
				if _, ok := rows["reindeer"][reindeerID]; !ok {
					return nil, fmt.Errorf("gift %s: unknown required reindeer", id)
				}
			}
		}
	}
	for id, row := range rows["reindeer"] {
		if row.MaxCapacity == nil || *row.MaxCapacity < 0 {
			return nil, fmt.Errorf("reindeer %s: invalid maximum capacity", id)
		}
	}
	for id, row := range rows["reindeer_availability"] {
		reindeer, ok := rows["reindeer"][id]
		if !ok {
			return nil, fmt.Errorf("availability %s: unknown reindeer", id)
		}
		if row.Available == nil || row.Remaining == nil || *row.Remaining < 0 ||
			*row.Remaining > *reindeer.MaxCapacity {
			return nil, fmt.Errorf("availability %s: invalid availability or capacity", id)
		}
		if *row.Available {
			if *row.Remaining > math.MaxInt64-data.available {
				return nil, fmt.Errorf("available capacity overflows int64")
			}
			data.available += *row.Remaining
		}
	}
	for _, collection := range []string{"regional_rules", "weather_conditions", "delivery_requests"} {
		for id, row := range rows[collection] {
			if _, ok := data.regions[row.RegionID]; !ok {
				return nil, fmt.Errorf("%s %s: unknown region", collection, id)
			}
			if collection == "delivery_requests" {
				gift, ok := data.gifts[row.GiftTypeID]
				if !ok || row.Count == nil || *row.Count < 0 || row.Required == nil {
					return nil, fmt.Errorf("delivery %s: invalid gift or count", id)
				}
				if *row.Count > math.MaxInt64 / *gift.Units || *row.Required != *row.Count**gift.Units {
					return nil, fmt.Errorf("delivery %s: inconsistent required capacity", id)
				}
			}
		}
	}
	return data, nil
}
