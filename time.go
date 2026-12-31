// Copyright 2026 happyx94
// SPDX-License-Identifier: Apache-2.0

package lazarette

import (
	"encoding/json"
	"fmt"
	"time"
)

// Time is a timestamp from the proxy. It accepts RFC 3339 and the
// zone-less ISO forms the proxy sometimes emits (read as UTC).
//
// Response fields use Time by value. A missing, null, empty or unparsable
// value leaves it zero, so check IsSet (or IsZero) before using it.
type Time struct{ time.Time }

var timeLayouts = []string{
	time.RFC3339Nano,
	"2006-01-02T15:04:05.999999999",
	"2006-01-02 15:04:05.999999999Z07:00",
	"2006-01-02 15:04:05.999999999",
	"2006-01-02",
}

// IsSet reports whether the proxy sent a timestamp that parsed.
func (t Time) IsSet() bool { return !t.IsZero() }

func parseTime(s string) (time.Time, bool) {
	for _, l := range timeLayouts {
		if v, err := time.Parse(l, s); err == nil {
			return v, true
		}
	}
	return time.Time{}, false
}

// UnmarshalJSON parses a JSON string timestamp. null, "", non-strings and
// unknown formats give the zero Time rather than failing the whole
// response.
func (t *Time) UnmarshalJSON(b []byte) error {
	*t = Time{}
	var s string
	if isNull(b) || json.Unmarshal(b, &s) != nil {
		return nil
	}
	if v, ok := parseTime(s); ok {
		t.Time = v
	}
	return nil
}

// MarshalJSON writes RFC 3339, or null for the zero time.
func (t Time) MarshalJSON() ([]byte, error) {
	if t.IsZero() {
		return []byte("null"), nil
	}
	return json.Marshal(t.Time.Format(time.RFC3339Nano))
}

// UnmarshalText accepts the same formats as UnmarshalJSON. Empty text gives
// the zero Time; an unknown format is an error.
func (t *Time) UnmarshalText(b []byte) error {
	*t = Time{}
	if len(b) == 0 {
		return nil
	}
	v, ok := parseTime(string(b))
	if !ok {
		return fmt.Errorf("lazarette: unrecognized time %q", b)
	}
	t.Time = v
	return nil
}

// MarshalText writes RFC 3339, or nothing for the zero time.
func (t Time) MarshalText() ([]byte, error) {
	if t.IsZero() {
		return nil, nil
	}
	return []byte(t.Time.Format(time.RFC3339Nano)), nil
}
