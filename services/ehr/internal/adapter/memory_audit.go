package adapter

import (
        "context"
        "sync"

        "github.com/fedlify/fedlify-backend/services/ehr/internal/domain"
)

// MemoryAuditSink captures audit events in-memory for assertions.
type MemoryAuditSink struct {
        mu     sync.Mutex
        Events []AuditEvent
}

// AuditEvent represents an audit log entry.
type AuditEvent struct {
        Actor   domain.Role
        Action  string
        Details map[string]any
}

// NewMemoryAuditSink constructs an in-memory sink.
func NewMemoryAuditSink() *MemoryAuditSink {
        return &MemoryAuditSink{}
}

// RecordEvent captures an audit event.
func (s *MemoryAuditSink) RecordEvent(_ context.Context, actor domain.Role, action string, details map[string]any) {
        s.mu.Lock()
        defer s.mu.Unlock()
        cloned := make(map[string]any, len(details))
        for k, v := range details {
                cloned[k] = v
        }
        s.Events = append(s.Events, AuditEvent{Actor: actor, Action: action, Details: cloned})
}
