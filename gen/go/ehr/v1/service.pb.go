package ehrv1

import (
        "context"
        "encoding/json"

        "github.com/fedlify/fedlify-backend/internal/pkg/rpc"
)

type FHIRResource struct {
        Id           string `json:"id,omitempty"`
        ResourceType string `json:"resource_type,omitempty"`
        Json         string `json:"json,omitempty"`
}

type Observation struct {
        Id            string `json:"id,omitempty"`
        PatientId     string `json:"patient_id,omitempty"`
        Code          string `json:"code,omitempty"`
        Value         string `json:"value,omitempty"`
        Unit          string `json:"unit,omitempty"`
        PerformerId   string `json:"performer_id,omitempty"`
        EffectiveTime string `json:"effective_time,omitempty"`
}

type CreatePatientRequest struct {
        Json string `json:"json,omitempty"`
}

type GetPatientRequest struct {
        Id string `json:"id,omitempty"`
}

type SearchPatientsRequest struct {
        Query string `json:"query,omitempty"`
}

type SearchPatientsResponse struct {
        Patients []*FHIRResource `json:"patients,omitempty"`
}

type RecordObservationRequest struct {
        Observation *Observation `json:"observation,omitempty"`
}

type ListObservationsRequest struct {
        PatientId string `json:"patient_id,omitempty"`
}

type ListObservationsResponse struct {
        Observations []*Observation `json:"observations,omitempty"`
}

type EHRServiceServer interface {
        CreatePatient(context.Context, *CreatePatientRequest) (*FHIRResource, error)
        GetPatient(context.Context, *GetPatientRequest) (*FHIRResource, error)
        SearchPatients(context.Context, *SearchPatientsRequest) (*SearchPatientsResponse, error)
        RecordObservation(context.Context, *RecordObservationRequest) error
        ListObservations(context.Context, *ListObservationsRequest) (*ListObservationsResponse, error)
}

type Empty struct{}

func RegisterEHRServiceServer(s *rpc.Server, srv EHRServiceServer) {
        s.RegisterService(&rpc.ServiceDesc{
                ServiceName: "fedlify.ehr.v1.EHRService",
                Methods: []rpc.MethodDesc{
                        {
                                MethodName: "CreatePatient",
                                Handler: func(ctx context.Context, req interface{}) (interface{}, error) {
                                        return srv.CreatePatient(ctx, req.(*CreatePatientRequest))
                                },
                        },
                        {
                                MethodName: "GetPatient",
                                Handler: func(ctx context.Context, req interface{}) (interface{}, error) {
                                        return srv.GetPatient(ctx, req.(*GetPatientRequest))
                                },
                        },
                        {
                                MethodName: "SearchPatients",
                                Handler: func(ctx context.Context, req interface{}) (interface{}, error) {
                                        return srv.SearchPatients(ctx, req.(*SearchPatientsRequest))
                                },
                        },
                        {
                                MethodName: "RecordObservation",
                                Handler: func(ctx context.Context, req interface{}) (interface{}, error) {
                                        if err := srv.RecordObservation(ctx, req.(*RecordObservationRequest)); err != nil {
                                                return nil, err
                                        }
                                        return &Empty{}, nil
                                },
                        },
                        {
                                MethodName: "ListObservations",
                                Handler: func(ctx context.Context, req interface{}) (interface{}, error) {
                                        return srv.ListObservations(ctx, req.(*ListObservationsRequest))
                                },
                        },
                },
        }, srv)
}

// Helper functions for JSON conversions used by gateway templates.
func (r *FHIRResource) MarshalJSON() ([]byte, error) {
        type alias FHIRResource
        return json.Marshal((*alias)(r))
}

func (o *Observation) MarshalJSON() ([]byte, error) {
        type alias Observation
        return json.Marshal((*alias)(o))
}
