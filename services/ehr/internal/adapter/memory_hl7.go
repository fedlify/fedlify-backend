package adapter

import (
        "context"
        "sync"

        "github.com/fedlify/fedlify-backend/services/ehr/internal/domain"
)

// MemoryHL7Publisher captures HL7 messages for verification.
type MemoryHL7Publisher struct {
        mu       sync.Mutex
        Messages []domain.HL7Message
        FailErr  error
}

// NewMemoryHL7Publisher constructs a MemoryHL7Publisher.
func NewMemoryHL7Publisher() *MemoryHL7Publisher {
        return &MemoryHL7Publisher{}
}

// Publish appends an HL7 message or returns the configured failure.
func (p *MemoryHL7Publisher) Publish(_ context.Context, msg domain.HL7Message) error {
        if p.FailErr != nil {
                return p.FailErr
        }
        p.mu.Lock()
        defer p.mu.Unlock()
        p.Messages = append(p.Messages, msg)
        return nil
}
