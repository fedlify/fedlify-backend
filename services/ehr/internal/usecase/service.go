package usecase

import (
	"context"
	"fmt"
	"time"

	"github.com/fedlify/fedlify-backend/services/ehr/internal/domain"
)

// FHIRClient defines the operations required to interact with a FHIR store.
type FHIRClient interface {
	CreatePatient(ctx context.Context, patient domain.Patient) (domain.Patient, error)
	GetPatient(ctx context.Context, id string) (domain.Patient, error)
	SearchPatients(ctx context.Context, query string) ([]domain.Patient, error)
	UpsertObservation(ctx context.Context, obs domain.Observation) error
	ListObservations(ctx context.Context, patientID string) ([]domain.Observation, error)
}

// HL7Publisher is responsible for transmitting HL7 v2 messages to downstream systems.
type HL7Publisher interface {
	Publish(ctx context.Context, msg domain.HL7Message) error
}

// AuditSink captures structured audit events for compliance.
type AuditSink interface {
	RecordEvent(ctx context.Context, actor domain.Role, action string, details map[string]any)
}

// Service coordinates FHIR and HL7 interactions.
type Service struct {
	fhir  FHIRClient
	hl7   HL7Publisher
	audit AuditSink
}

// New constructs a Service with its dependencies.
func New(fhir FHIRClient, hl7 HL7Publisher, audit AuditSink) *Service {
	return &Service{fhir: fhir, hl7: hl7, audit: audit}
}

// RegisterPatient persists a patient in FHIR and notifies HL7 subscribers.
func (s *Service) RegisterPatient(ctx context.Context, actor domain.Role, patient domain.Patient) (domain.Patient, error) {
	if patient.ID == "" {
		patient.ID = fmt.Sprintf("pat-%d", time.Now().UnixNano())
	}
	patient.CreatedAt = time.Now().UTC()
	patient.UpdatedAt = patient.CreatedAt
	created, err := s.fhir.CreatePatient(ctx, patient)
	if err != nil {
		return domain.Patient{}, err
	}
	msg := domain.HL7Message{
		ControlID:   created.ID,
		MessageType: "ADT",
		EventType:   "A04",
		Segments: []domain.HL7Segment{
			{Name: "MSH", Fields: []string{"|^~\\&", "FEDLIFY", "EHR", "ADT^A04"}},
			{Name: "PID", Fields: []string{created.Identifier, created.Gender, created.BirthDate.Format("20060102")}},
		},
		ReceivedAt: time.Now().UTC(),
	}
	if err := s.hl7.Publish(ctx, msg); err != nil {
		return domain.Patient{}, err
	}
	s.audit.RecordEvent(ctx, actor, "register_patient", map[string]any{"patient_id": created.ID})
	return created, nil
}

// RetrievePatient fetches a patient by identifier.
func (s *Service) RetrievePatient(ctx context.Context, actor domain.Role, id string) (domain.Patient, error) {
	patient, err := s.fhir.GetPatient(ctx, id)
	if err == nil {
		s.audit.RecordEvent(ctx, actor, "get_patient", map[string]any{"patient_id": id})
	}
	return patient, err
}

// SearchPatients proxies search queries to the FHIR store.
func (s *Service) SearchPatients(ctx context.Context, actor domain.Role, query string) ([]domain.Patient, error) {
	patients, err := s.fhir.SearchPatients(ctx, query)
	if err == nil {
		s.audit.RecordEvent(ctx, actor, "search_patients", map[string]any{"query": query, "count": len(patients)})
	}
	return patients, err
}

// RecordObservation creates or updates an observation and emits an HL7 ORU message.
func (s *Service) RecordObservation(ctx context.Context, actor domain.Role, obs domain.Observation) error {
	if obs.ID == "" {
		obs.ID = fmt.Sprintf("obs-%d", time.Now().UnixNano())
	}
	if err := s.fhir.UpsertObservation(ctx, obs); err != nil {
		return err
	}
	msg := domain.HL7Message{
		ControlID:   obs.ID,
		MessageType: "ORU",
		EventType:   "R01",
		Segments: []domain.HL7Segment{
			{Name: "MSH", Fields: []string{"|^~\\&", "FEDLIFY", "EHR", "ORU^R01"}},
			{Name: "PID", Fields: []string{obs.PatientID}},
			{Name: "OBR", Fields: []string{obs.Code}},
			{Name: "OBX", Fields: []string{obs.Code, obs.Value, obs.Unit}},
		},
		ReceivedAt: time.Now().UTC(),
	}
	if err := s.hl7.Publish(ctx, msg); err != nil {
		return err
	}
	s.audit.RecordEvent(ctx, actor, "record_observation", map[string]any{"observation_id": obs.ID})
	return nil
}

// ListObservations returns observations for a patient from the FHIR store.
func (s *Service) ListObservations(ctx context.Context, actor domain.Role, patientID string) ([]domain.Observation, error) {
	observations, err := s.fhir.ListObservations(ctx, patientID)
	if err == nil {
		s.audit.RecordEvent(ctx, actor, "list_observations", map[string]any{"patient_id": patientID, "count": len(observations)})
	}
	return observations, err
}

// ModuleBlueprintCatalog returns seeded module blueprints with entity/service projections.
func (s *Service) ModuleBlueprintCatalog(ctx context.Context) domain.ModuleBlueprintCatalog {
	_ = ctx
	return domain.DefaultModuleBlueprintCatalog()
}

// ModuleBlueprint returns a single module blueprint by key when available.
func (s *Service) ModuleBlueprint(ctx context.Context, key string) (domain.ModuleBlueprint, bool) {
	_ = ctx
	return domain.DefaultModuleBlueprintCatalog().FindByKey(key)
}

// ModuleCatalog returns the Epic-style module catalog used to map future service boundaries.
func (s *Service) ModuleCatalog(ctx context.Context) domain.ModuleCatalog {
	_ = ctx
	return domain.DefaultModuleCatalog()
}
