package main

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// objectSchema builds a closed JSON Schema object definition.
func objectSchema(properties map[string]any, required []string) map[string]any {
	schema := map[string]any{
		"type":                 "object",
		"properties":           properties,
		"additionalProperties": false,
	}
	if len(required) > 0 {
		schema["required"] = required
	}
	return schema
}

// stringSchema builds a JSON Schema string property definition.
func stringSchema(description string) map[string]any {
	return map[string]any{"type": "string", "description": description}
}

// toolResult encodes a tool payload or domain error into an MCP CallToolResult.
func toolResult(value any, toolErr *toolError) (*mcp.CallToolResult, error) {
	structured := value
	if toolErr != nil {
		value = struct {
			Error *toolError `json:"error"`
		}{Error: toolErr}
		structured = nil
	}
	raw, err := json.Marshal(value)
	if err != nil {
		return nil, fmt.Errorf("encode tool result: %w", err)
	}
	return &mcp.CallToolResult{
		Content:           []mcp.Content{&mcp.TextContent{Text: string(raw)}},
		StructuredContent: structured,
		IsError:           toolErr != nil,
	}, nil
}

// arguments parses raw JSON tool arguments and rejects unknown keys.
func arguments(raw json.RawMessage, allowed map[string]any) (map[string]json.RawMessage, *toolError) {
	args := make(map[string]json.RawMessage)
	if len(raw) > 0 {
		if err := json.Unmarshal(raw, &args); err != nil || args == nil {
			return nil, &toolError{Code: "INVALID_ARGUMENTS", Message: "arguments must be a JSON object"}
		}
	}
	for key := range args {
		if _, ok := allowed[key]; !ok {
			return nil, &toolError{Code: "INVALID_ARGUMENTS", Message: "unknown argument: " + key}
		}
	}
	return args, nil
}

// filtered returns a copy of a dataset envelope with any supplied exact-ID filters applied.
func (d *operationData) filtered(spec datasetSpec, args map[string]json.RawMessage) (map[string]json.RawMessage, *toolError, error) {
	doc := d.datasets[spec.name]
	result := make(map[string]json.RawMessage, len(doc.fields))
	for key, value := range doc.fields {
		result[key] = value
	}
	for _, filter := range spec.filters {
		raw, supplied := args[filter.argument]
		if !supplied {
			continue
		}
		var id *string
		if err := json.Unmarshal(raw, &id); err != nil || id == nil {
			return nil, &toolError{Code: "INVALID_ARGUMENTS", Message: filter.argument + " must be a string"}, nil
		}
		row, ok := doc.indexes[filter.collection][*id]
		if !ok {
			return nil, &toolError{Code: filter.errorCode, Message: filter.argument + " must identify a known item"}, nil
		}
		// Marshal a new array rather than filtering a shared snapshot in place.
		encoded, err := json.Marshal([]json.RawMessage{row})
		if err != nil {
			return nil, nil, fmt.Errorf("encode filtered %s: %w", filter.collection, err)
		}
		result[filter.collection] = encoded
	}
	return result, nil, nil
}

// newMCPServer registers all read-only operational dataset tools and get_delivery_capacity.
func newMCPServer(data *operationData) *mcp.Server {
	server := mcp.NewServer(&mcp.Implementation{Name: "santa-delivery-operations", Version: "1.0.0"}, nil)
	closed := false
	annotations := &mcp.ToolAnnotations{ReadOnlyHint: true, IdempotentHint: true, OpenWorldHint: &closed}
	for _, spec := range datasetSpecs {
		properties := make(map[string]any)
		for _, filter := range spec.filters {
			properties[filter.argument] = stringSchema("Optional exact, case-sensitive ID; omit to return the complete collection.")
		}
		server.AddTool(&mcp.Tool{
			Name:         spec.name,
			Description:  spec.description,
			InputSchema:  objectSchema(properties, nil),
			OutputSchema: map[string]any{"type": "object"},
			Annotations:  annotations,
		}, func(_ context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			args, toolErr := arguments(req.Params.Arguments, properties)
			if toolErr != nil {
				return toolResult(nil, toolErr)
			}
			value, toolErr, err := data.filtered(spec, args)
			if err != nil {
				return nil, err
			}
			return toolResult(value, toolErr)
		})
	}
	properties := map[string]any{
		"region_id":    stringSchema("Destination region ID. Capacity is calculated across all available reindeer, regardless of region."),
		"gift_type_id": stringSchema("Gift type ID determining the transport capacity needed per gift."),
		"gift_count":   map[string]any{"type": "integer", "minimum": 0, "maximum": int64(1<<63 - 1), "description": "Number of gifts to deliver."},
	}
	output := map[string]any{
		"region_id": stringSchema("Destination region ID."), "gift_type_id": stringSchema("Gift type ID."),
		"capacity_sufficient": map[string]any{"type": "boolean", "description": "Whether total available capacity covers the required gift units."},
	}
	required := []string{"region_id", "gift_type_id", "gift_count", "gift_units_per_item",
		"required_capacity_gu", "available_capacity_gu", "capacity_sufficient"}
	for _, name := range required[2:6] {
		output[name] = map[string]any{"type": "integer", "minimum": 0}
	}
	// The low-level handler preserves contract error codes for invalid gift counts.
	server.AddTool(&mcp.Tool{
		Name: "get_delivery_capacity",
		Description: "Check whether available reindeer have enough total transport capacity for a given quantity and type of gifts. " +
			"Returns required and available gift units. This capacity check does not establish delivery feasibility: " +
			"it excludes range, special handling, regional policies, weather, and conflicts between delivery requests, and does not reserve capacity.",
		InputSchema:  objectSchema(properties, []string{"region_id", "gift_type_id", "gift_count"}),
		OutputSchema: objectSchema(output, required), Annotations: annotations,
	}, func(_ context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		args, toolErr := arguments(req.Params.Arguments, properties)
		if toolErr != nil {
			return toolResult(nil, toolErr)
		}
		value, toolErr := data.capacity(args)
		return toolResult(value, toolErr)
	})
	return server
}
