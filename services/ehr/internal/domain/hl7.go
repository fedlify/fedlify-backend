package domain

import "time"

// HL7Segment represents a minimal HL7 v2 segment.
type HL7Segment struct {
        Name   string
        Fields []string
}

// HL7Message models a parsed HL7 v2 message with routing metadata.
type HL7Message struct {
        ControlID  string
        MessageType string
        EventType   string
        Segments   []HL7Segment
        ReceivedAt time.Time
}

// Observation captures structured measurements tied to a patient.
type Observation struct {
        ID          string
        PatientID   string
        Code        string
        Value       string
        Unit        string
        Effective   time.Time
        PerformerID string
}
