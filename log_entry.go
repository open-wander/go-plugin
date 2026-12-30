// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package plugin

import (
	"encoding/json"
	"fmt"
	"time"
)

// logEntry is the JSON payload that gets sent to Stderr from the plugin to the host
type logEntry struct {
	Message   string        `json:"@message"`
	Level     string        `json:"@level"`
	Timestamp time.Time     `json:"timestamp"`
	KVPairs   []*logEntryKV `json:"kv_pairs"`
}

// logEntryKV is a key value pair within the Output payload
type logEntryKV struct {
	Key   string      `json:"key"`
	Value interface{} `json:"value"`
}

// flattenKVPairs is used to flatten KVPair slice into []interface{}
// for hclog consumption.
func flattenKVPairs(kvs []*logEntryKV) []interface{} {
	var result []interface{}
	for _, kv := range kvs {
		result = append(result, kv.Key)
		result = append(result, kv.Value)
	}

	return result
}

// errNotLogEntry reports a line that is JSON but not an hclog entry. A plugin
// can write anything to stderr, so the caller logs such a line verbatim.
func errNotLogEntry(key string, value interface{}) error {
	return fmt.Errorf("%s is a %T, not a string", key, value)
}

// parseJSON handles parsing JSON output
func parseJSON(input []byte) (*logEntry, error) {
	var raw map[string]interface{}
	entry := &logEntry{}

	err := json.Unmarshal(input, &raw)
	if err != nil {
		return nil, err
	}

	// Parse hclog-specific objects
	if v, ok := raw["@message"]; ok {
		if entry.Message, ok = v.(string); !ok {
			return nil, errNotLogEntry("@message", v)
		}
		delete(raw, "@message")
	}

	if v, ok := raw["@level"]; ok {
		if entry.Level, ok = v.(string); !ok {
			return nil, errNotLogEntry("@level", v)
		}
		delete(raw, "@level")
	}

	if v, ok := raw["@timestamp"]; ok {
		timestamp, ok := v.(string)
		if !ok {
			return nil, errNotLogEntry("@timestamp", v)
		}
		t, err := time.Parse("2006-01-02T15:04:05.000000Z07:00", timestamp)
		if err != nil {
			return nil, err
		}
		entry.Timestamp = t
		delete(raw, "@timestamp")
	}

	// Parse dynamic KV args from the hclog payload.
	for k, v := range raw {
		entry.KVPairs = append(entry.KVPairs, &logEntryKV{
			Key:   k,
			Value: v,
		})
	}

	return entry, nil
}
