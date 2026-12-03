package main

import (
	"encoding/json"
	"math"
)

// toolError represents a domain-level MCP tool execution error.
type toolError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// Error formats the tool error code and message.
func (e *toolError) Error() string { return e.Code + ": " + e.Message }

// capacityResult is the output payload returned by get_delivery_capacity.
type capacityResult struct {
	RegionID          string `json:"region_id"`
	GiftTypeID        string `json:"gift_type_id"`
	GiftCount         int64  `json:"gift_count"`
	GiftUnitsPerItem  int64  `json:"gift_units_per_item"`
	RequiredCapacity  int64  `json:"required_capacity_gu"`
	AvailableCapacity int64  `json:"available_capacity_gu"`
	Sufficient        bool   `json:"capacity_sufficient"`
}

// capacity evaluates aggregate baseline capacity, never delivery feasibility.
func (d *operationData) capacity(args map[string]json.RawMessage) (capacityResult, *toolError) {
	var regionID, giftID string
	_ = json.Unmarshal(args["region_id"], &regionID)
	if _, ok := d.regions[regionID]; !ok {
		return capacityResult{}, &toolError{Code: "UNKNOWN_REGION", Message: "region_id must identify a known region"}
	}
	_ = json.Unmarshal(args["gift_type_id"], &giftID)
	gift, ok := d.gifts[giftID]
	if !ok {
		return capacityResult{}, &toolError{Code: "UNKNOWN_GIFT_TYPE", Message: "gift_type_id must identify a known gift type"}
	}
	var count *int64
	if err := json.Unmarshal(args["gift_count"], &count); err != nil ||
		count == nil || *count < 0 || *count > math.MaxInt64 / *gift.Units {
		return capacityResult{}, &toolError{Code: "INVALID_GIFT_COUNT", Message: "gift_count must be a nonnegative int64 integer whose required capacity fits int64"}
	}
	required := *count * *gift.Units
	return capacityResult{
		RegionID:          regionID,
		GiftTypeID:        giftID,
		GiftCount:         *count,
		GiftUnitsPerItem:  *gift.Units,
		RequiredCapacity:  required,
		AvailableCapacity: d.available,
		Sufficient:        required <= d.available,
	}, nil
}
