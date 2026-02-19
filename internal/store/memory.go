package store

import (
	"context"
	"sync"
	"time"
)

const defaultCapacity = 10000

// MemoryEventStore implements EventStore with an in-memory circular buffer.
// It is safe for concurrent use and requires no external dependencies.
type MemoryEventStore struct {
	mu       sync.RWMutex
	events   []ScalingEvent
	capacity int
	head     int
	count    int
}

// NewMemoryEventStore creates a new in-memory event store with the default
// capacity of 10,000 events.
func NewMemoryEventStore() *MemoryEventStore {
	return NewMemoryEventStoreWithCapacity(defaultCapacity)
}

// NewMemoryEventStoreWithCapacity creates a new in-memory event store with the
// given maximum number of events. When full, the oldest events are overwritten.
func NewMemoryEventStoreWithCapacity(capacity int) *MemoryEventStore {
	if capacity <= 0 {
		capacity = defaultCapacity
	}
	return &MemoryEventStore{
		events:   make([]ScalingEvent, capacity),
		capacity: capacity,
	}
}

// RecordEvent saves a scaling event to the circular buffer.
func (m *MemoryEventStore) RecordEvent(_ context.Context, event ScalingEvent) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.events[m.head] = event
	m.head = (m.head + 1) % m.capacity
	if m.count < m.capacity {
		m.count++
	}
	return nil
}

// ListEvents returns scaling events matching the given filters, ordered by
// timestamp descending. A limit of 0 or less means no limit.
func (m *MemoryEventStore) ListEvents(
	_ context.Context,
	policyName, namespace string,
	from, to time.Time,
	limit int,
) ([]ScalingEvent, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	var result []ScalingEvent

	// Iterate from newest to oldest.
	for i := 0; i < m.count; i++ {
		idx := (m.head - 1 - i + m.capacity) % m.capacity
		ev := m.events[idx]

		if policyName != "" && ev.PolicyName != policyName {
			continue
		}
		if namespace != "" && ev.PolicyNamespace != namespace {
			continue
		}
		if !from.IsZero() && ev.Timestamp.Before(from) {
			continue
		}
		if !to.IsZero() && ev.Timestamp.After(to) {
			continue
		}

		result = append(result, ev)
		if limit > 0 && len(result) >= limit {
			break
		}
	}

	return result, nil
}

// Len returns the current number of events stored.
func (m *MemoryEventStore) Len() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.count
}
