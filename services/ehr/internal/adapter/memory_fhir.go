package adapter

import (
        "context"
        "strings"
        "sync"

        "github.com/fedlify/fedlify-backend/services/ehr/internal/domain"
)

// MemoryFHIRClient is an in-memory representation of a FHIR store for tests and local development.
type MemoryFHIRClient struct {
        mu            sync.RWMutex
        patients      map[string]domain.Patient
        observations  map[string][]domain.Observation
}

// NewMemoryFHIRClient constructs a MemoryFHIRClient.
func NewMemoryFHIRClient() *MemoryFHIRClient {
        return &MemoryFHIRClient{
                patients:     make(map[string]domain.Patient),
                observations: make(map[string][]domain.Observation),
        }
}

// CreatePatient stores the patient and returns the canonical record.
func (m *MemoryFHIRClient) CreatePatient(_ context.Context, patient domain.Patient) (domain.Patient, error) {
        m.mu.Lock()
        defer m.mu.Unlock()
        m.patients[patient.ID] = patient
        return patient, nil
}

// GetPatient returns a patient by ID.
func (m *MemoryFHIRClient) GetPatient(_ context.Context, id string) (domain.Patient, error) {
        m.mu.RLock()
        defer m.mu.RUnlock()
        patient, ok := m.patients[id]
        if !ok {
                return domain.Patient{}, ErrNotFound
        }
        return patient, nil
}

// SearchPatients executes a naive substring search across patient identifiers and names.
func (m *MemoryFHIRClient) SearchPatients(_ context.Context, query string) ([]domain.Patient, error) {
        m.mu.RLock()
        defer m.mu.RUnlock()
        if query == "" {
                result := make([]domain.Patient, 0, len(m.patients))
                for _, p := range m.patients {
                        result = append(result, p)
                }
                return result, nil
        }
        q := strings.ToLower(query)
        var matches []domain.Patient
        for _, p := range m.patients {
                if strings.Contains(strings.ToLower(p.Identifier), q) {
                        matches = append(matches, p)
                        continue
                }
                for _, name := range p.Names {
                        if strings.Contains(strings.ToLower(name.Family), q) {
                                matches = append(matches, p)
                                break
                        }
                }
        }
        return matches, nil
}

// UpsertObservation stores an observation for a patient.
func (m *MemoryFHIRClient) UpsertObservation(_ context.Context, obs domain.Observation) error {
        m.mu.Lock()
        defer m.mu.Unlock()
        obsByPatient := m.observations[obs.PatientID]
        replaced := false
        for i, existing := range obsByPatient {
                if existing.ID == obs.ID {
                        obsByPatient[i] = obs
                        replaced = true
                        break
                }
        }
        if !replaced {
                obsByPatient = append(obsByPatient, obs)
        }
        m.observations[obs.PatientID] = obsByPatient
        return nil
}

// ListObservations returns all observations for a patient.
func (m *MemoryFHIRClient) ListObservations(_ context.Context, patientID string) ([]domain.Observation, error) {
        m.mu.RLock()
        defer m.mu.RUnlock()
        obs := m.observations[patientID]
        // copy to avoid mutation outside lock
        result := make([]domain.Observation, len(obs))
        copy(result, obs)
        return result, nil
}
