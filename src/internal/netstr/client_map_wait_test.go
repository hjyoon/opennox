package netstr

import (
	"errors"
	"slices"
	"testing"
	"time"
)

func TestWaitForInitialMap_43CFF0(t *testing.T) {
	for _, tc := range []struct {
		name         string
		beforeWork   time.Duration
		workDoneAt   []time.Duration
		mapOnPoll    int
		wantSleeps   []time.Duration
		wantTimedOut bool
	}{
		{
			name:       "first poll always runs",
			beforeWork: 10 * time.Second,
			workDoneAt: []time.Duration{10 * time.Second},
			mapOnPoll:  1,
		},
		{
			name:         "deadline reached during first poll",
			workDoneAt:   []time.Duration{10 * time.Second},
			wantTimedOut: true,
		},
		{
			name:         "final sleep stops at deadline",
			workDoneAt:   []time.Duration{9999 * time.Millisecond},
			wantSleeps:   []time.Duration{time.Millisecond},
			wantTimedOut: true,
		},
		{
			name:       "map arrives during the last eligible poll",
			workDoneAt: []time.Duration{9994 * time.Millisecond, 10001 * time.Millisecond},
			mapOnPoll:  2,
			wantSleeps: []time.Duration{5 * time.Millisecond},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := NewStreams(nil)
			client, err := g.NewClient(&Options{})
			if err != nil {
				t.Fatal(err)
			}
			now := tc.beforeWork
			firstReading := true
			g.Now = func() time.Duration {
				if firstReading {
					firstReading = false
					return 0
				}
				return now
			}
			var sleeps []time.Duration
			g.Sleep = func(dt time.Duration) {
				sleeps = append(sleeps, dt)
				now += dt
			}
			polls, checks := 0, 0
			err = client.WaitForInitialMap_43CFF0(func() {
				if polls >= len(tc.workDoneAt) {
					t.Fatal("unexpected map poll")
				}
				now = tc.workDoneAt[polls]
				polls++
			}, func() bool {
				checks++
				return polls == tc.mapOnPoll
			})
			if tc.wantTimedOut {
				var failure *ConnectFailErr
				if !errors.As(err, &failure) || failure.Code != -19 {
					t.Fatalf("initial map wait returned %v, want timeout -19", err)
				}
			} else if err != nil {
				t.Fatal(err)
			}
			if polls != len(tc.workDoneAt) || checks != polls || !slices.Equal(sleeps, tc.wantSleeps) {
				t.Fatalf("initial map wait: %d polls, %d checks, sleeps %v; want %d polls and checks, sleeps %v", polls, checks, sleeps, len(tc.workDoneAt), tc.wantSleeps)
			}
		})
	}
}
