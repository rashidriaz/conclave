package metrics

import (
	"testing"
	"time"
)

func TestDetectSpikesFlagsOnlyBucketsAboveThreshold(t *testing.T) {
	hour := func(h int) time.Time { return time.Date(2026, 1, 1, h, 0, 0, 0, time.UTC) }
	buckets := []HourlyBucket{
		{Hour: hour(0), TotalTokens: 100},
		{Hour: hour(1), TotalTokens: 100},
		{Hour: hour(2), TotalTokens: 1000}, // way above the mean of ~400
		{Hour: hour(3), TotalTokens: 100},
	}

	spikes := DetectSpikes(buckets, 2.0)
	if len(spikes) != 1 || spikes[0].TotalTokens != 1000 {
		t.Fatalf("spikes = %+v, want exactly the 1000-token bucket", spikes)
	}
}

func TestDetectSpikesEmptyInput(t *testing.T) {
	if got := DetectSpikes(nil, 2.0); got != nil {
		t.Fatalf("got %+v, want nil for empty input", got)
	}
}

func TestDetectSpikesUniformUsageHasNoSpikes(t *testing.T) {
	hour := func(h int) time.Time { return time.Date(2026, 1, 1, h, 0, 0, 0, time.UTC) }
	buckets := []HourlyBucket{
		{Hour: hour(0), TotalTokens: 500},
		{Hour: hour(1), TotalTokens: 500},
		{Hour: hour(2), TotalTokens: 500},
	}
	if got := DetectSpikes(buckets, 1.5); len(got) != 0 {
		t.Fatalf("got %+v, want no spikes for uniform usage", got)
	}
}
