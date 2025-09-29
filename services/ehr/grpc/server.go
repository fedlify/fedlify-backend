package grpc

import (
        "context"
        "encoding/json"
        "time"

        ehrv1 "github.com/fedlify/fedlify-backend/gen/go/ehr/v1"
        "github.com/fedlify/fedlify-backend/services/ehr/internal/domain"
        "github.com/fedlify/fedlify-backend/services/ehr/internal/usecase"
)

// Server implements the generated EHR gRPC contract.
type Server struct {
        svc *usecase.Service
}

// NewServer constructs the gRPC server wrapper.
func NewServer(svc *usecase.Service) *Server {
        return &Server{svc: svc}
}

func (s *Server) CreatePatient(ctx context.Context, req *ehrv1.CreatePatientRequest) (*ehrv1.FHIRResource, error) {
        patient, err := decodePatient(req.Json)
        if err != nil {
                return nil, err
        }
        created, err := s.svc.RegisterPatient(ctx, domain.RoleClinician, patient)
        if err != nil {
                return nil, err
        }
        payload := map[string]any{
                "resourceType": "Patient",
                "id":           created.ID,
                "identifier":   created.Identifier,
                "gender":       created.Gender,
        }
        bytes, _ := json.Marshal(payload)
        return &ehrv1.FHIRResource{Id: created.ID, ResourceType: "Patient", Json: string(bytes)}, nil
}

func (s *Server) GetPatient(ctx context.Context, req *ehrv1.GetPatientRequest) (*ehrv1.FHIRResource, error) {
        patient, err := s.svc.RetrievePatient(ctx, domain.RoleResearcher, req.Id)
        if err != nil {
                return nil, err
        }
        payload := map[string]any{
                "resourceType": "Patient",
                "id":           patient.ID,
                "identifier":   patient.Identifier,
                "gender":       patient.Gender,
        }
        bytes, _ := json.Marshal(payload)
        return &ehrv1.FHIRResource{Id: patient.ID, ResourceType: "Patient", Json: string(bytes)}, nil
}

func (s *Server) SearchPatients(ctx context.Context, req *ehrv1.SearchPatientsRequest) (*ehrv1.SearchPatientsResponse, error) {
        patients, err := s.svc.SearchPatients(ctx, domain.RoleResearcher, req.Query)
        if err != nil {
                return nil, err
        }
        resp := &ehrv1.SearchPatientsResponse{}
        for _, patient := range patients {
                payload := map[string]any{
                        "resourceType": "Patient",
                        "id":           patient.ID,
                        "identifier":   patient.Identifier,
                        "gender":       patient.Gender,
                }
                bytes, _ := json.Marshal(payload)
                resp.Patients = append(resp.Patients, &ehrv1.FHIRResource{Id: patient.ID, ResourceType: "Patient", Json: string(bytes)})
        }
        return resp, nil
}

func (s *Server) RecordObservation(ctx context.Context, req *ehrv1.RecordObservationRequest) error {
        if req.Observation == nil {
                return nil
        }
        effective := time.Now().UTC()
        if req.Observation.EffectiveTime != "" {
                if parsed, err := time.Parse(time.RFC3339, req.Observation.EffectiveTime); err == nil {
                        effective = parsed
                }
        }
        obs := domain.Observation{
                ID:          req.Observation.Id,
                PatientID:   req.Observation.PatientId,
                Code:        req.Observation.Code,
                Value:       req.Observation.Value,
                Unit:        req.Observation.Unit,
                PerformerID: req.Observation.PerformerId,
                Effective:   effective,
        }
        return s.svc.RecordObservation(ctx, domain.RoleClinician, obs)
}

func (s *Server) ListObservations(ctx context.Context, req *ehrv1.ListObservationsRequest) (*ehrv1.ListObservationsResponse, error) {
        observations, err := s.svc.ListObservations(ctx, domain.RoleResearcher, req.PatientId)
        if err != nil {
                return nil, err
        }
        resp := &ehrv1.ListObservationsResponse{}
        for _, obs := range observations {
                resp.Observations = append(resp.Observations, &ehrv1.Observation{
                        Id:            obs.ID,
                        PatientId:     obs.PatientID,
                        Code:          obs.Code,
                        Value:         obs.Value,
                        Unit:          obs.Unit,
                        PerformerId:   obs.PerformerID,
                        EffectiveTime: obs.Effective.Format(time.RFC3339),
                })
        }
        return resp, nil
}

func decodePatient(payload string) (domain.Patient, error) {
        if payload == "" {
                return domain.Patient{}, nil
        }
        var raw map[string]any
        if err := json.Unmarshal([]byte(payload), &raw); err != nil {
                return domain.Patient{}, err
        }
        patient := domain.Patient{}
        if id, ok := raw["id"].(string); ok {
                patient.ID = id
        }
        if identifier, ok := raw["identifier"].(string); ok {
                patient.Identifier = identifier
        }
        if gender, ok := raw["gender"].(string); ok {
                patient.Gender = gender
        }
        if birth, ok := raw["birthDate"].(string); ok {
                if parsed, err := time.Parse("2006-01-02", birth); err == nil {
                        patient.BirthDate = parsed
                }
        }
        return patient, nil
}
