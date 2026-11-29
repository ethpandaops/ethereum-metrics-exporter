package jobs

import (
	"math"
	"testing"
)

func TestSyncingStatusPercent(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		status syncingStatus
		want   float64
	}{
		{
			name:   "not syncing",
			status: syncingStatus{IsSyncing: false},
			want:   100,
		},
		{
			name:   "syncing halfway",
			status: syncingStatus{IsSyncing: true, CurrentBlock: 50, HighestBlock: 100},
			want:   50,
		},
		{
			name:   "syncing with unknown highest block",
			status: syncingStatus{IsSyncing: true, CurrentBlock: 0, HighestBlock: 0},
			want:   0,
		},
		{
			name:   "syncing with current block but unknown highest block",
			status: syncingStatus{IsSyncing: true, CurrentBlock: 770072, HighestBlock: 0},
			want:   0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := tt.status.Percent()

			if math.IsNaN(got) || math.IsInf(got, 0) {
				t.Fatalf("Percent() = %v, want a finite value", got)
			}

			if got != tt.want {
				t.Fatalf("Percent() = %v, want %v", got, tt.want)
			}
		})
	}
}
