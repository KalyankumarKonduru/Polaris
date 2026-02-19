package store

import (
	"context"
	"fmt"
	"testing"
	"time"
)

func TestMemoryEventStore_RecordAndList(t *testing.T) {
	s := NewMemoryEventStore()
	ctx := context.Background()
	now := time.Now()

	for i := 0; i < 5; i++ {
		err := s.RecordEvent(ctx, ScalingEvent{
			ID:              fmt.Sprintf("evt-%d", i),
			PolicyName:      "web-app",
			PolicyNamespace: "default",
			Timestamp:       now.Add(time.Duration(i) * time.Minute),
			FromReplicas:    int32(i + 1),
			ToReplicas:      int32(i + 2),
			Reason:          "test",
		})
		if err != nil {
			t.Fatalf("RecordEvent: %v", err)
		}
	}

	if s.Len() != 5 {
		t.Fatalf("expected 5 events, got %d", s.Len())
	}

	events, err := s.ListEvents(ctx, "web-app", "default", time.Time{}, time.Time{}, 0)
	if err != nil {
		t.Fatalf("ListEvents: %v", err)
	}
	if len(events) != 5 {
		t.Fatalf("expected 5 events, got %d", len(events))
	}

	// Should be newest first
	if events[0].ID != "evt-4" {
		t.Errorf("expected newest event first, got %s", events[0].ID)
	}
	if events[4].ID != "evt-0" {
		t.Errorf("expected oldest event last, got %s", events[4].ID)
	}
}

func TestMemoryEventStore_Limit(t *testing.T) {
	s := NewMemoryEventStore()
	ctx := context.Background()
	now := time.Now()

	for i := 0; i < 10; i++ {
		s.RecordEvent(ctx, ScalingEvent{
			ID:              fmt.Sprintf("evt-%d", i),
			PolicyName:      "app",
			PolicyNamespace: "default",
			Timestamp:       now.Add(time.Duration(i) * time.Minute),
		})
	}

	events, err := s.ListEvents(ctx, "", "", time.Time{}, time.Time{}, 3)
	if err != nil {
		t.Fatalf("ListEvents: %v", err)
	}
	if len(events) != 3 {
		t.Fatalf("expected 3 events, got %d", len(events))
	}
}

func TestMemoryEventStore_FilterByPolicy(t *testing.T) {
	s := NewMemoryEventStore()
	ctx := context.Background()
	now := time.Now()

	s.RecordEvent(ctx, ScalingEvent{ID: "a", PolicyName: "app-a", PolicyNamespace: "default", Timestamp: now})
	s.RecordEvent(ctx, ScalingEvent{ID: "b", PolicyName: "app-b", PolicyNamespace: "default", Timestamp: now})
	s.RecordEvent(ctx, ScalingEvent{ID: "c", PolicyName: "app-a", PolicyNamespace: "prod", Timestamp: now})

	events, _ := s.ListEvents(ctx, "app-a", "", time.Time{}, time.Time{}, 0)
	if len(events) != 2 {
		t.Fatalf("expected 2 events for app-a, got %d", len(events))
	}

	events, _ = s.ListEvents(ctx, "app-a", "prod", time.Time{}, time.Time{}, 0)
	if len(events) != 1 {
		t.Fatalf("expected 1 event for app-a/prod, got %d", len(events))
	}
}

func TestMemoryEventStore_TimeRange(t *testing.T) {
	s := NewMemoryEventStore()
	ctx := context.Background()
	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

	for i := 0; i < 10; i++ {
		s.RecordEvent(ctx, ScalingEvent{
			ID:              fmt.Sprintf("evt-%d", i),
			PolicyName:      "app",
			PolicyNamespace: "default",
			Timestamp:       base.Add(time.Duration(i) * time.Hour),
		})
	}

	from := base.Add(3 * time.Hour)
	to := base.Add(6 * time.Hour)
	events, _ := s.ListEvents(ctx, "", "", from, to, 0)
	if len(events) != 4 {
		t.Fatalf("expected 4 events in range, got %d", len(events))
	}
}

func TestMemoryEventStore_CircularBuffer(t *testing.T) {
	s := NewMemoryEventStoreWithCapacity(5)
	ctx := context.Background()
	now := time.Now()

	// Write 8 events into a buffer of size 5
	for i := 0; i < 8; i++ {
		s.RecordEvent(ctx, ScalingEvent{
			ID:              fmt.Sprintf("evt-%d", i),
			PolicyName:      "app",
			PolicyNamespace: "default",
			Timestamp:       now.Add(time.Duration(i) * time.Minute),
		})
	}

	if s.Len() != 5 {
		t.Fatalf("expected 5 events (capacity), got %d", s.Len())
	}

	events, _ := s.ListEvents(ctx, "", "", time.Time{}, time.Time{}, 0)
	if len(events) != 5 {
		t.Fatalf("expected 5 events, got %d", len(events))
	}

	// Oldest should be evt-3 (0,1,2 were overwritten)
	if events[0].ID != "evt-7" {
		t.Errorf("expected newest evt-7, got %s", events[0].ID)
	}
	if events[4].ID != "evt-3" {
		t.Errorf("expected oldest evt-3, got %s", events[4].ID)
	}
}
