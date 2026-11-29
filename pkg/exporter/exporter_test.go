package exporter

import (
	"testing"

	"github.com/sirupsen/logrus"
)

func TestBeaconOptionsDetectEmptySlots(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name             string
		detectEmptySlots bool
	}{
		{name: "disabled by default config", detectEmptySlots: false},
		{name: "enabled", detectEmptySlots: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			cfg := DefaultConfig()
			cfg.Consensus.DetectEmptySlots = tt.detectEmptySlots

			e := &exporter{log: logrus.New(), config: cfg}

			opts := e.beaconOptions()

			if opts.DetectEmptySlots != tt.detectEmptySlots {
				t.Fatalf("DetectEmptySlots = %v, want %v", opts.DetectEmptySlots, tt.detectEmptySlots)
			}

			if !opts.PrometheusMetrics {
				t.Fatal("PrometheusMetrics = false, want true")
			}
		})
	}
}

func TestDefaultConfigDetectEmptySlotsDisabled(t *testing.T) {
	t.Parallel()

	if DefaultConfig().Consensus.DetectEmptySlots {
		t.Fatal("DetectEmptySlots should default to false")
	}
}
