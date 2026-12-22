package orchestrator

import (
	"encoding/json"
	"fmt"
)

// Event is one parsed line of a CLI's line-delimited JSON output
// (e.g. claude/codex --output-format stream-json). Fields are kept
// generic since the exact event shape differs between the two CLIs and
// across their versions.
type Event map[string]any

// ParseEvent parses one line of stream-json output. A line that isn't
// valid JSON (plain log/progress text some CLIs still interleave) is
// reported as an error so the caller can decide whether to surface it as
// raw output instead of a structured event.
func ParseEvent(line string) (Event, error) {
	var event Event
	if err := json.Unmarshal([]byte(line), &event); err != nil {
		return nil, fmt.Errorf("parse event: %w", err)
	}
	return event, nil
}
