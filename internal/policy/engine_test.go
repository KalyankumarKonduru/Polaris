package policy

import (
	"strings"
	"testing"
	"time"

	v1alpha1 "github.com/kalyankumarkonduru/polaris/api/v1alpha1"
)

func TestPolicyEngine_Evaluate(t *testing.T) {
	// Fixed reference time: 2026-02-18 12:00:00 UTC (a Wednesday).
	refTime := time.Date(2026, 2, 18, 12, 0, 0, 0, time.UTC)

	tests := []struct {
		name         string
		policy       v1alpha1.ScalingPolicies
		current      int32
		desired      int32
		lastScale    time.Time
		now          time.Time
		wantReplicas int32
		wantClamped  bool
		wantReason   string // substring to look for in reason
	}{
		// ---------------------------------------------------------------
		// Cooldown tests
		// ---------------------------------------------------------------
		{
			name: "cooldown active - returns current replicas",
			policy: v1alpha1.ScalingPolicies{
				CooldownSeconds: 300, // 5 minutes
			},
			current:      5,
			desired:      10,
			lastScale:    refTime.Add(-2 * time.Minute), // only 2 min ago
			now:          refTime,
			wantReplicas: 5,
			wantClamped:  true,
			wantReason:   "cooldown active",
		},
		{
			name: "cooldown expired - scaling proceeds",
			policy: v1alpha1.ScalingPolicies{
				CooldownSeconds: 300,
			},
			current:      5,
			desired:      10,
			lastScale:    refTime.Add(-10 * time.Minute), // 10 min ago
			now:          refTime,
			wantReplicas: 10,
			wantClamped:  false,
			wantReason:   "scaling up",
		},
		{
			name: "cooldown zero - no cooldown applied",
			policy: v1alpha1.ScalingPolicies{
				CooldownSeconds: 0,
			},
			current:      5,
			desired:      10,
			lastScale:    refTime.Add(-1 * time.Second),
			now:          refTime,
			wantReplicas: 10,
			wantClamped:  false,
			wantReason:   "scaling up",
		},
		{
			name: "cooldown with zero lastScale time - no cooldown applied",
			policy: v1alpha1.ScalingPolicies{
				CooldownSeconds: 300,
			},
			current:      5,
			desired:      10,
			lastScale:    time.Time{}, // zero value
			now:          refTime,
			wantReplicas: 10,
			wantClamped:  false,
			wantReason:   "scaling up",
		},

		// ---------------------------------------------------------------
		// Step limit tests
		// ---------------------------------------------------------------
		{
			name: "step limit caps scale up",
			policy: v1alpha1.ScalingPolicies{
				MaxScaleUpPercent: 50, // max +50% of current
			},
			current:      10,
			desired:      20, // wants to double
			lastScale:    time.Time{},
			now:          refTime,
			wantReplicas: 15, // 10 + ceil(10*50/100) = 10 + 5 = 15
			wantClamped:  true,
			wantReason:   "step-limited scale-up",
		},
		{
			name: "step limit allows scale up within bounds",
			policy: v1alpha1.ScalingPolicies{
				MaxScaleUpPercent: 100,
			},
			current:      10,
			desired:      18, // +80% which is within 100%
			lastScale:    time.Time{},
			now:          refTime,
			wantReplicas: 18,
			wantClamped:  false,
			wantReason:   "scaling up",
		},
		{
			name: "step limit caps scale down",
			policy: v1alpha1.ScalingPolicies{
				MaxScaleDownPercent: 30, // max -30% of current
			},
			current:      20,
			desired:      5, // wants to drop from 20 to 5
			lastScale:    time.Time{},
			now:          refTime,
			wantReplicas: 14, // 20 - ceil(20*30/100) = 20 - 6 = 14
			wantClamped:  true,
			wantReason:   "step-limited scale-down",
		},
		{
			name: "step limit allows scale down within bounds",
			policy: v1alpha1.ScalingPolicies{
				MaxScaleDownPercent: 50,
			},
			current:      10,
			desired:      7, // -30% which is within 50%
			lastScale:    time.Time{},
			now:          refTime,
			wantReplicas: 7,
			wantClamped:  false,
			wantReason:   "scaling down",
		},

		// ---------------------------------------------------------------
		// Schedule override tests
		// ---------------------------------------------------------------
		{
			name: "schedule override enforces minReplicas",
			policy: v1alpha1.ScalingPolicies{
				Schedules: []v1alpha1.SchedulePolicy{
					{
						Name:        "business-hours",
						Cron:        "0 9 * * 1-5", // 9 AM weekdays
						Duration:    "8h",           // active until 5 PM
						MinReplicas: 10,
					},
				},
			},
			current:      5,
			desired:      3, // policy wants to scale down
			lastScale:    time.Time{},
			now:          refTime, // Wed 12:00 - within 9AM-5PM window
			wantReplicas: 10,      // schedule overrides to min=10
			wantClamped:  true,
			wantReason:   "schedule override",
		},
		{
			name: "schedule not active - no override",
			policy: v1alpha1.ScalingPolicies{
				Schedules: []v1alpha1.SchedulePolicy{
					{
						Name:        "business-hours",
						Cron:        "0 9 * * 1-5",
						Duration:    "8h",
						MinReplicas: 10,
					},
				},
			},
			current:   5,
			desired:   3,
			lastScale: time.Time{},
			// Saturday at 12:00 - schedule only active on weekdays
			now:          time.Date(2026, 2, 21, 12, 0, 0, 0, time.UTC),
			wantReplicas: 3,
			wantClamped:  false,
			wantReason:   "scaling down",
		},
		{
			name: "schedule override ignored when desired already above minReplicas",
			policy: v1alpha1.ScalingPolicies{
				Schedules: []v1alpha1.SchedulePolicy{
					{
						Name:        "business-hours",
						Cron:        "0 9 * * 1-5",
						Duration:    "8h",
						MinReplicas: 5,
					},
				},
			},
			current:      8,
			desired:      10, // already above schedule min of 5
			lastScale:    time.Time{},
			now:          refTime,
			wantReplicas: 10,
			wantClamped:  false,
			wantReason:   "scaling up",
		},

		// ---------------------------------------------------------------
		// Burst protection tests
		// ---------------------------------------------------------------
		{
			name:   "burst protection caps at 2x current",
			policy: v1alpha1.ScalingPolicies{},
			// No step limit, so burst protection is the only guard.
			current:      5,
			desired:      15, // 3x current
			lastScale:    time.Time{},
			now:          refTime,
			wantReplicas: 10,   // capped at 2*5 = 10
			wantClamped:  true,
			wantReason:   "burst protection",
		},
		{
			name:         "burst protection allows 2x exactly",
			policy:       v1alpha1.ScalingPolicies{},
			current:      5,
			desired:      10, // exactly 2x
			lastScale:    time.Time{},
			now:          refTime,
			wantReplicas: 10,
			wantClamped:  false,
			wantReason:   "scaling up",
		},
		{
			name:         "burst protection allows less than 2x",
			policy:       v1alpha1.ScalingPolicies{},
			current:      10,
			desired:      15, // 1.5x
			lastScale:    time.Time{},
			now:          refTime,
			wantReplicas: 15,
			wantClamped:  false,
			wantReason:   "scaling up",
		},

		// ---------------------------------------------------------------
		// No-op tests
		// ---------------------------------------------------------------
		{
			name:         "no-op when desired equals current",
			policy:       v1alpha1.ScalingPolicies{},
			current:      5,
			desired:      5,
			lastScale:    time.Time{},
			now:          refTime,
			wantReplicas: 5,
			wantClamped:  false,
			wantReason:   "no scaling needed",
		},

		// ---------------------------------------------------------------
		// Combined constraint tests
		// ---------------------------------------------------------------
		{
			name: "step limit and burst protection both apply",
			policy: v1alpha1.ScalingPolicies{
				MaxScaleUpPercent: 200, // allows up to 3x
			},
			current:      5,
			desired:      20, // 4x, step limit would allow 15 (5+10), burst caps at 10
			lastScale:    time.Time{},
			now:          refTime,
			wantReplicas: 10,   // burst protection caps at 2*5=10
			wantClamped:  true,
			wantReason:   "burst protection",
		},
		{
			name: "cooldown takes priority over everything",
			policy: v1alpha1.ScalingPolicies{
				CooldownSeconds:   300,
				MaxScaleUpPercent: 50,
				Schedules: []v1alpha1.SchedulePolicy{
					{
						Name:        "peak",
						Cron:        "0 9 * * 1-5",
						Duration:    "8h",
						MinReplicas: 20,
					},
				},
			},
			current:      5,
			desired:      20,
			lastScale:    refTime.Add(-1 * time.Minute), // 1 min ago
			now:          refTime,
			wantReplicas: 5, // cooldown active, stay put
			wantClamped:  true,
			wantReason:   "cooldown active",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			engine := &PolicyEngine{
				Now: func() time.Time { return tt.now },
			}

			decision := engine.Evaluate(tt.policy, tt.current, tt.desired, tt.lastScale)

			if decision.Replicas != tt.wantReplicas {
				t.Errorf("Replicas = %d, want %d", decision.Replicas, tt.wantReplicas)
			}
			if decision.Clamped != tt.wantClamped {
				t.Errorf("Clamped = %v, want %v", decision.Clamped, tt.wantClamped)
			}
			if tt.wantReason != "" && !strings.Contains(decision.Reason, tt.wantReason) {
				t.Errorf("Reason = %q, want substring %q", decision.Reason, tt.wantReason)
			}
		})
	}
}

func TestApplyStepLimit(t *testing.T) {
	tests := []struct {
		name    string
		desired int32
		current int32
		policy  v1alpha1.ScalingPolicies
		want    int32
	}{
		{
			name:    "no step limits configured",
			desired: 20,
			current: 10,
			policy:  v1alpha1.ScalingPolicies{},
			want:    20,
		},
		{
			name:    "current is zero - skip step limiting",
			desired: 5,
			current: 0,
			policy:  v1alpha1.ScalingPolicies{MaxScaleUpPercent: 50},
			want:    5,
		},
		{
			name:    "scale up capped",
			desired: 100,
			current: 10,
			policy:  v1alpha1.ScalingPolicies{MaxScaleUpPercent: 50},
			want:    15, // 10 + ceil(10*50/100) = 10+5
		},
		{
			name:    "scale down capped",
			desired: 1,
			current: 10,
			policy:  v1alpha1.ScalingPolicies{MaxScaleDownPercent: 20},
			want:    8, // 10 - ceil(10*20/100) = 10-2
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, _ := applyStepLimit(tt.desired, tt.current, tt.policy)
			if got != tt.want {
				t.Errorf("applyStepLimit() = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestApplyBurstProtection(t *testing.T) {
	tests := []struct {
		name    string
		desired int32
		current int32
		want    int32
	}{
		{"below threshold", 15, 10, 15},
		{"at threshold", 20, 10, 20},
		{"above threshold", 25, 10, 20},
		{"current zero - no protection", 10, 0, 10},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, _ := applyBurstProtection(tt.desired, tt.current)
			if got != tt.want {
				t.Errorf("applyBurstProtection(%d, %d) = %d, want %d", tt.desired, tt.current, got, tt.want)
			}
		})
	}
}
