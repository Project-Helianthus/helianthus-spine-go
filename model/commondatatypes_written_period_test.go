package model

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestWrittenRelativeEnd(t *testing.T) {
	for wire, want := range map[string]time.Duration{"PT27S": 27 * time.Second, "PT0S": 0} {
		t.Run(wire, func(t *testing.T) {
			var value TimePeriodType
			before := time.Now()
			require.NoError(t, json.Unmarshal([]byte(`{"endTime":"`+wire+`"}`), &value))
			after := time.Now()

			written, decodedAt, ok := value.WrittenRelativeEnd()
			require.True(t, ok)
			require.Equal(t, want, written)
			require.False(t, decodedAt.Before(before))
			require.False(t, decodedAt.After(after))
			end, err := value.EndTime.GetTime()
			require.NoError(t, err)
			require.True(t, end.Equal(decodedAt.Add(want).Round(time.Second)))
			requirePeriodCountdownWire(t, value)

			boundary := decodedAt.Round(time.Second).Add(510 * time.Millisecond)
			for delay := time.Until(boundary); delay > 0; delay = time.Until(boundary) {
				time.Sleep(min(delay, 700*time.Millisecond))
			}

			writtenAgain, decodedAgain, ok := value.WrittenRelativeEnd()
			require.True(t, ok)
			require.Equal(t, want, writtenAgain)
			require.Equal(t, decodedAt, decodedAgain)
			before = time.Now()
			left, err := value.GetDuration()
			after = time.Now()
			require.NoError(t, err)
			require.Contains(t, []time.Duration{end.Sub(before).Round(time.Second), end.Sub(after).Round(time.Second)}, left)
			require.Less(t, left, want)
			requirePeriodCountdownWire(t, value)
		})
	}
}

func TestWrittenRelativeEndAbsent(t *testing.T) {
	for _, wire := range []string{
		`{"startTime":"2026-01-01T00:00:00Z","endTime":"PT27S"}`,
		`{"endTime":"2026-01-01T00:00:27Z"}`,
	} {
		t.Run(wire, func(t *testing.T) {
			var value TimePeriodType
			require.NoError(t, json.Unmarshal([]byte(`{"endTime":"PT27S"}`), &value))
			require.NoError(t, json.Unmarshal([]byte(wire), &value))
			duration, decodedAt, ok := value.WrittenRelativeEnd()
			require.False(t, ok)
			require.Zero(t, duration)
			require.True(t, decodedAt.IsZero())
		})
	}

	built := NewTimePeriodTypeWithRelativeEndTime(27 * time.Second)
	duration, decodedAt, ok := built.WrittenRelativeEnd()
	require.False(t, ok)
	require.Zero(t, duration)
	require.True(t, decodedAt.IsZero())
	requirePeriodCountdownWire(t, *built)
}

func requirePeriodCountdownWire(t *testing.T, value TimePeriodType) {
	t.Helper()

	end, err := value.EndTime.GetTime()
	require.NoError(t, err)
	before := time.Now()
	wire, err := json.Marshal(value)
	after := time.Now()
	require.NoError(t, err)

	wireAt := func(now time.Time) string {
		duration := end.Sub(now).Round(time.Second)
		return `{"endTime":"` + string(*NewAbsoluteOrRelativeTimeTypeFromDuration(duration)) + `"}`
	}
	require.Contains(t, []string{wireAt(before), wireAt(after)}, string(wire))
}
