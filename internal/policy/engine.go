package policy

import (
	"fmt"
	"math"
	"time"

	"github.com/robfig/cron/v3"

	v1alpha1 "github.com/kalyankumarkonduru/polaris/api/v1alpha1"
)

// PolicyEngine implements the Engine interface by applying scaling constraints
// in a defined order: cooldown, step limits, schedule overrides, and burst protection.
type PolicyEngine struct {
	// Now is a function that returns the current time.
	// Defaults to time.Now but can be overridden for testing.
	Now func() time.Time
}

// NewPolicyEngine creates a PolicyEngine with default settings.
func NewPolicyEngine() *PolicyEngine {
	return &PolicyEngine{
		Now: time.Now,
	}
}

// Evaluate applies policy constraints to a proposed replica count in the following order:
//  1. Cooldown: if the last scale event was less than cooldownSeconds ago, return current replicas.
//  2. Step limit: cap the change to maxScaleUpPercent / maxScaleDownPercent of current replicas.
//  3. Schedule override: if a cron schedule with a duration is currently active, enforce its minReplicas.
//  4. Burst protection: if scaling up by more than 100% in one cycle, cap at 2*current.
//
// The caller is expected to pass a desired value that is already clamped to [minReplicas, maxReplicas].
func (e *PolicyEngine) Evaluate(policy v1alpha1.ScalingPolicies, current, desired int32, lastScale time.Time) Decision {
	now := e.Now()

	// ----- 1. Cooldown -----
	cooldown := policy.CooldownSeconds
	if cooldown > 0 && !lastScale.IsZero() {
		elapsed := now.Sub(lastScale)
		if elapsed < time.Duration(cooldown)*time.Second {
			return Decision{
				Replicas: current,
				Reason:   "cooldown active",
				Clamped:  true,
			}
		}
	}

	result := desired

	// ----- 2. Step limit -----
	result, stepReason := applyStepLimit(result, current, policy)

	// ----- 3. Schedule override -----
	result, schedReason := applyScheduleOverride(result, policy.Schedules, now)

	// ----- 4. Burst protection -----
	result, burstReason := applyBurstProtection(result, current)

	// Build a composite reason.
	reason := buildReason(current, desired, result, stepReason, schedReason, burstReason)

	return Decision{
		Replicas: result,
		Reason:   reason,
		Clamped:  result != desired,
	}
}

// applyStepLimit caps the change per cycle according to maxScaleUpPercent and
// maxScaleDownPercent. For example, if current=10 and maxScaleUpPercent=100,
// the maximum new replica count is 20.
func applyStepLimit(desired, current int32, policy v1alpha1.ScalingPolicies) (int32, string) {
	if current <= 0 {
		// Avoid division by zero; no step limiting possible.
		return desired, ""
	}

	if desired > current && policy.MaxScaleUpPercent > 0 {
		maxIncrease := int32(math.Ceil(float64(current) * float64(policy.MaxScaleUpPercent) / 100.0))
		maxAllowed := current + maxIncrease
		if desired > maxAllowed {
			return maxAllowed, fmt.Sprintf("step-limited scale-up to %d (max %d%% of %d)", maxAllowed, policy.MaxScaleUpPercent, current)
		}
	}

	if desired < current && policy.MaxScaleDownPercent > 0 {
		maxDecrease := int32(math.Ceil(float64(current) * float64(policy.MaxScaleDownPercent) / 100.0))
		minAllowed := current - maxDecrease
		if minAllowed < 0 {
			minAllowed = 0
		}
		if desired < minAllowed {
			return minAllowed, fmt.Sprintf("step-limited scale-down to %d (max %d%% of %d)", minAllowed, policy.MaxScaleDownPercent, current)
		}
	}

	return desired, ""
}

// applyScheduleOverride checks all schedule policies to see if any are currently
// active and enforces the highest minReplicas among them (conservative approach).
// A schedule is considered active if the cron expression has a duration field and
// the current time falls within [lastTrigger, lastTrigger+duration). If no duration
// is specified, the schedule is treated as point-in-time and skipped.
func applyScheduleOverride(desired int32, schedules []v1alpha1.SchedulePolicy, now time.Time) (int32, string) {
	if len(schedules) == 0 {
		return desired, ""
	}

	var activeMin int32
	activeName := ""

	for _, sched := range schedules {
		// If no duration, treat as point-in-time and skip.
		if sched.Duration == "" {
			continue
		}

		dur, err := time.ParseDuration(sched.Duration)
		if err != nil || dur <= 0 {
			continue
		}

		active, err := isScheduleActive(sched.Cron, dur, now)
		if err != nil || !active {
			continue
		}

		if sched.MinReplicas > activeMin {
			activeMin = sched.MinReplicas
			activeName = sched.Name
		}
	}

	if activeMin > 0 && desired < activeMin {
		return activeMin, fmt.Sprintf("schedule override %q enforcing minReplicas=%d", activeName, activeMin)
	}

	return desired, ""
}

// isScheduleActive determines whether a cron schedule with the given expression
// and duration is currently active at the specified time. It works by finding the
// most recent trigger time that is at or before now, then checking whether now
// falls within [trigger, trigger+duration).
func isScheduleActive(cronExpr string, duration time.Duration, now time.Time) (bool, error) {
	parser := cron.NewParser(cron.Minute | cron.Hour | cron.Dom | cron.Month | cron.Dow)
	schedule, err := parser.Parse(cronExpr)
	if err != nil {
		return false, fmt.Errorf("parsing cron expression %q: %w", cronExpr, err)
	}

	// To find the most recent trigger at or before now, we search backwards.
	// We start from (now - duration) and step forward using schedule.Next()
	// until we overshoot now, keeping the last trigger that is <= now.
	//
	// The search window is duration + 24 hours to handle edge cases with
	// infrequent schedules.
	searchStart := now.Add(-duration).Add(-24 * time.Hour)
	candidate := schedule.Next(searchStart)

	var lastTrigger time.Time
	for !candidate.After(now) {
		lastTrigger = candidate
		candidate = schedule.Next(candidate)
	}

	if lastTrigger.IsZero() {
		return false, nil
	}

	// Check if now falls within [lastTrigger, lastTrigger+duration).
	return now.Before(lastTrigger.Add(duration)), nil
}

// applyBurstProtection prevents scaling up by more than 100% in a single cycle.
// If desired > 2*current, cap the result at 2*current so that the scale-up
// happens in stages across multiple reconciliation cycles.
func applyBurstProtection(desired, current int32) (int32, string) {
	if current <= 0 {
		return desired, ""
	}

	threshold := 2 * current
	if desired > threshold {
		return threshold, fmt.Sprintf("burst protection: capped at %d (2x current %d), staging scale-up", threshold, current)
	}

	return desired, ""
}

// buildReason assembles a human-readable reason string for the decision.
func buildReason(current, desired, result int32, reasons ...string) string {
	// Collect non-empty reasons.
	var active []string
	for _, r := range reasons {
		if r != "" {
			active = append(active, r)
		}
	}

	if len(active) > 0 {
		// Join all active constraint reasons.
		combined := active[0]
		for i := 1; i < len(active); i++ {
			combined += "; " + active[i]
		}
		return combined
	}

	if result == current {
		return "no scaling needed"
	}

	if result > current {
		return fmt.Sprintf("scaling up from %d to %d", current, result)
	}

	return fmt.Sprintf("scaling down from %d to %d", current, result)
}
