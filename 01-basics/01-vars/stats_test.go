package vars

import (
	"math"
	"testing"
)

func TestClampHP(t *testing.T) {
	tests := []struct {
		name    string
		current int
		delta   int
		maxHP   int
		want    int
	}{
		{name: "damage", current: 50, delta: -15, maxHP: 100, want: 35},
		{name: "overheal", current: 90, delta: math.MaxInt, maxHP: 100, want: 100},
		{name: "below_zero", current: 50, delta: -80, maxHP: 100, want: 0},
		{name: "sum_below_int_range", current: -50, delta: math.MinInt, maxHP: 100, want: 0},
		{name: "apply_delta_before_clamp", current: -10, delta: 20, maxHP: 100, want: 10},
		{name: "negative_max_hp", current: 50, delta: 10, maxHP: -100, want: 0},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := ClampHP(test.current, test.delta, test.maxHP)
			if got != test.want {
				t.Errorf("ClampHP(%d, %d, %d) = %d, want %d", test.current, test.delta, test.maxHP, got, test.want)
			}
		})
	}
}

func TestSimulateRegen(t *testing.T) {
	tests := []struct {
		name         string
		startHP      int
		maxHP        int
		regenPerTick int
		ticks        int
		wantHP       int
		wantTicks    int
	}{
		{name: "uses_all_ticks", startHP: -10, maxHP: 100, regenPerTick: 10, ticks: 3, wantHP: 30, wantTicks: 3},
		{name: "stops_when_full", startHP: 90, maxHP: 100, regenPerTick: 6, ticks: 10, wantHP: 100, wantTicks: 2},
		{name: "starts_full", startHP: 120, maxHP: 100, regenPerTick: 6, ticks: 10, wantHP: 100, wantTicks: 0},
		{name: "no_ticks", startHP: 40, maxHP: 100, regenPerTick: 6, ticks: 0, wantHP: 40, wantTicks: 0},
		{name: "negative_ticks", startHP: 40, maxHP: 100, regenPerTick: 6, ticks: -1, wantHP: 40, wantTicks: 0},
		{name: "zero_regen", startHP: 40, maxHP: 100, regenPerTick: 0, ticks: 3, wantHP: 40, wantTicks: 0},
		{name: "negative_regen", startHP: 40, maxHP: 100, regenPerTick: -6, ticks: 3, wantHP: 40, wantTicks: 0},
		{name: "negative_max_hp", startHP: 40, maxHP: -100, regenPerTick: 6, ticks: 3, wantHP: 0, wantTicks: 0},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			gotHP, gotTicks := SimulateRegen(test.startHP, test.maxHP, test.regenPerTick, test.ticks)
			if gotHP != test.wantHP || gotTicks != test.wantTicks {
				t.Errorf("SimulateRegen(%d, %d, %d, %d) = (%d, %d), want (%d, %d)",
					test.startHP, test.maxHP, test.regenPerTick, test.ticks, gotHP, gotTicks, test.wantHP, test.wantTicks)
			}
		})
	}
}
