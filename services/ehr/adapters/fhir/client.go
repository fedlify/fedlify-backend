package fhir

import (
        "bytes"
        "context"
        "encoding/json"
        "fmt"
        "net/http"
        "time"

        "github.com/fedlify/fedlify-backend/services/ehr/internal/domain"
)

// Client is a minimal RESTful FHIR adapter supporting Patient and Observation resources.
type Client struct {
        BaseURL string
        Client  *http.Client
}

// New creates a new FHIR client.
func New(baseURL string) *Client {
        return &Client{BaseURL: baseURL, Client: &http.Client{Timeout: 10 * time.Second}}
}

// CreatePatient issues a POST to the FHIR store.
func (c *Client) CreatePatient(ctx context.Context, patient domain.Patient) (domain.Patient, error) {
        payload := map[string]any{
                "resourceType": "Patient",
                "id":           patient.ID,
                "identifier":   patient.Identifier,
        }
        body, _ := json.Marshal(payload)
        req, err := http.NewRequestWithContext(ctx, http.MethodPost, fmt.Sprintf("%s/Patient", c.BaseURL), bytes.NewReader(body))
        if err != nil {
                return domain.Patient{}, err
        }
        req.Header.Set("Content-Type", "application/fhir+json")
        if _, err := c.Client.Do(req); err != nil {
                return domain.Patient{}, err
        }
        return patient, nil
}

// GetPatient fetches a patient by ID.
func (c *Client) GetPatient(ctx context.Context, id string) (domain.Patient, error) {
        req, err := http.NewRequestWithContext(ctx, http.MethodGet, fmt.Sprintf("%s/Patient/%s", c.BaseURL, id), nil)
        if err != nil {
                return domain.Patient{}, err
        }
        resp, err := c.Client.Do(req)
        if err != nil {
                return domain.Patient{}, err
        }
        defer resp.Body.Close()
        if resp.StatusCode == http.StatusNotFound {
                return domain.Patient{}, fmt.Errorf("fhir: patient %s not found", id)
        }
        var raw map[string]any
        if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
                return domain.Patient{}, err
        }
        patient := domain.Patient{ID: id}
        if identifier, ok := raw["identifier"].(string); ok {
                patient.Identifier = identifier
        }
        return patient, nil
}

// SearchPatients performs a GET search.
func (c *Client) SearchPatients(ctx context.Context, query string) ([]domain.Patient, error) {
        req, err := http.NewRequestWithContext(ctx, http.MethodGet, fmt.Sprintf("%s/Patient?name=%s", c.BaseURL, query), nil)
        if err != nil {
                return nil, err
        }
        resp, err := c.Client.Do(req)
        if err != nil {
                return nil, err
        }
        defer resp.Body.Close()
        var bundle struct {
                Entry []struct {
                        Resource map[string]any `json:"resource"`
                } `json:"entry"`
        }
        if err := json.NewDecoder(resp.Body).Decode(&bundle); err != nil {
                return nil, err
        }
        var patients []domain.Patient
        for _, entry := range bundle.Entry {
                res := entry.Resource
                patient := domain.Patient{}
                if id, ok := res["id"].(string); ok {
                        patient.ID = id
                }
                if identifier, ok := res["identifier"].(string); ok {
                        patient.Identifier = identifier
                }
                patients = append(patients, patient)
        }
        return patients, nil
}

// UpsertObservation sends an Observation resource.
func (c *Client) UpsertObservation(ctx context.Context, obs domain.Observation) error {
        payload := map[string]any{
                "resourceType": "Observation",
                "id":           obs.ID,
                "subject": map[string]any{
                        "reference": fmt.Sprintf("Patient/%s", obs.PatientID),
                },
                "code": map[string]any{
                        "text": obs.Code,
                },
        }
        body, _ := json.Marshal(payload)
        req, err := http.NewRequestWithContext(ctx, http.MethodPut, fmt.Sprintf("%s/Observation/%s", c.BaseURL, obs.ID), bytes.NewReader(body))
        if err != nil {
                return err
        }
        req.Header.Set("Content-Type", "application/fhir+json")
        _, err = c.Client.Do(req)
        return err
}

// ListObservations retrieves Observations for a patient.
func (c *Client) ListObservations(ctx context.Context, patientID string) ([]domain.Observation, error) {
        req, err := http.NewRequestWithContext(ctx, http.MethodGet, fmt.Sprintf("%s/Observation?subject=Patient/%s", c.BaseURL, patientID), nil)
        if err != nil {
                return nil, err
        }
        resp, err := c.Client.Do(req)
        if err != nil {
                return nil, err
        }
        defer resp.Body.Close()
        var bundle struct {
                Entry []struct {
                        Resource map[string]any `json:"resource"`
                } `json:"entry"`
        }
        if err := json.NewDecoder(resp.Body).Decode(&bundle); err != nil {
                return nil, err
        }
        var observations []domain.Observation
        for _, entry := range bundle.Entry {
                res := entry.Resource
                obs := domain.Observation{}
                if id, ok := res["id"].(string); ok {
                        obs.ID = id
                }
                observations = append(observations, obs)
        }
        return observations, nil
}
