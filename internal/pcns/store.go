package pcns

import (
	"context"
	"sync"
	"time"
)

// DefaultFieldTTL is the default duration raw PCNS fields remain in the store.
const DefaultFieldTTL = time.Minute

// Store holds the latest raw PCNS field values by source IP address.
type Store struct {
	mu   sync.RWMutex
	ttl  time.Duration
	now  func() time.Time
	data map[string]map[string]entry
}

type entry struct {
	values    []string
	updatedAt time.Time
	expiresAt time.Time
}

// FieldSnapshot is a copy of a stored field.
type FieldSnapshot struct {
	Values    []string
	UpdatedAt time.Time
	ExpiresAt time.Time
}

// NewStore creates an in-memory PCNS field store.
func NewStore(ttl time.Duration) *Store {
	if ttl <= 0 {
		ttl = DefaultFieldTTL
	}

	return &Store{
		ttl:  ttl,
		now:  time.Now,
		data: make(map[string]map[string]entry),
	}
}

// PutPacket stores every raw field from packet for sourceIP.
func (s *Store) PutPacket(sourceIP string, packet Packet) {
	if sourceIP == "" {
		return
	}

	now := s.now()
	expiresAt := now.Add(s.ttl)

	s.mu.Lock()
	defer s.mu.Unlock()

	fields, ok := s.data[sourceIP]
	if !ok {
		fields = make(map[string]entry, len(packet.Fields))
		s.data[sourceIP] = fields
	}

	for name, values := range packet.Fields {
		fields[name] = entry{
			values:    cloneStrings(values),
			updatedAt: now,
			expiresAt: expiresAt,
		}
	}
}

// Get returns the raw values for one source IP and field.
func (s *Store) Get(sourceIP string, field string) ([]string, bool) {
	now := s.now()

	s.mu.RLock()
	sourceFields, ok := s.data[sourceIP]
	if !ok {
		s.mu.RUnlock()
		return nil, false
	}
	fieldEntry, ok := sourceFields[field]
	s.mu.RUnlock()

	if !ok || !fieldEntry.expiresAt.After(now) {
		return nil, false
	}

	return cloneStrings(fieldEntry.values), true
}

// Snapshot returns all non-expired source IPs and fields.
func (s *Store) Snapshot() map[string]map[string]FieldSnapshot {
	now := s.now()

	s.mu.RLock()
	defer s.mu.RUnlock()

	snapshot := make(map[string]map[string]FieldSnapshot, len(s.data))
	for sourceIP, fields := range s.data {
		sourceSnapshot := make(map[string]FieldSnapshot, len(fields))
		for field, fieldEntry := range fields {
			if !fieldEntry.expiresAt.After(now) {
				continue
			}
			sourceSnapshot[field] = FieldSnapshot{
				Values:    cloneStrings(fieldEntry.values),
				UpdatedAt: fieldEntry.updatedAt,
				ExpiresAt: fieldEntry.expiresAt,
			}
		}
		if len(sourceSnapshot) > 0 {
			snapshot[sourceIP] = sourceSnapshot
		}
	}

	return snapshot
}

// Sweep removes expired field values and empty source IP buckets.
func (s *Store) Sweep() int {
	now := s.now()
	removed := 0

	s.mu.Lock()
	defer s.mu.Unlock()

	for sourceIP, fields := range s.data {
		for field, fieldEntry := range fields {
			if fieldEntry.expiresAt.After(now) {
				continue
			}
			delete(fields, field)
			removed++
		}
		if len(fields) == 0 {
			delete(s.data, sourceIP)
		}
	}

	return removed
}

// RunSweeper removes expired field values until ctx is canceled.
func (s *Store) RunSweeper(ctx context.Context, interval time.Duration) {
	if interval <= 0 {
		interval = s.ttl / 2
	}
	if interval <= 0 {
		interval = DefaultFieldTTL / 2
	}

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			s.Sweep()
		}
	}
}

func cloneStrings(values []string) []string {
	if values == nil {
		return nil
	}
	cloned := make([]string, len(values))
	copy(cloned, values)
	return cloned
}
