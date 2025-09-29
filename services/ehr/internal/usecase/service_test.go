package usecase_test

import (
	"context"
	"testing"
	"time"

	"github.com/fedlify/fedlify-backend/services/ehr/internal/adapter"
	"github.com/fedlify/fedlify-backend/services/ehr/internal/domain"
	"github.com/fedlify/fedlify-backend/services/ehr/internal/usecase"
)

func TestRegisterPatient(t *testing.T) {
	ctx := context.Background()
	fhir := adapter.NewMemoryFHIRClient()
	hl7 := adapter.NewMemoryHL7Publisher()
	audit := adapter.NewMemoryAuditSink()
	svc := usecase.New(fhir, hl7, audit)

	patient := domain.Patient{Identifier: "12345", Gender: "female", BirthDate: time.Date(1987, 5, 3, 0, 0, 0, 0, time.UTC)}
	created, err := svc.RegisterPatient(ctx, domain.RoleClinician, patient)
	if err != nil {
		t.Fatalf("RegisterPatient returned error: %v", err)
	}
	if created.ID == "" {
		t.Fatalf("expected generated patient ID")
	}
	if len(hl7.Messages) != 1 {
		t.Fatalf("expected 1 HL7 message, got %d", len(hl7.Messages))
	}
	if len(audit.Events) != 1 || audit.Events[0].Action != "register_patient" {
		t.Fatalf("expected audit register_patient event, got %#v", audit.Events)
	}
}

func TestRetrievePatientAudit(t *testing.T) {
	ctx := context.Background()
	fhir := adapter.NewMemoryFHIRClient()
	hl7 := adapter.NewMemoryHL7Publisher()
	audit := adapter.NewMemoryAuditSink()
	svc := usecase.New(fhir, hl7, audit)

	_, err := svc.RegisterPatient(ctx, domain.RoleClinician, domain.Patient{Identifier: "abc"})
	if err != nil {
		t.Fatalf("register patient: %v", err)
	}
	if _, err := svc.RetrievePatient(ctx, domain.RoleResearcher, "pat-1"); err == nil {
		t.Fatalf("expected not found error")
	}
	patients, _ := fhir.SearchPatients(ctx, "")
	if len(patients) != 1 {
		t.Fatalf("expected 1 patient in store")
	}
	saved := patients[0]
	if _, err := svc.RetrievePatient(ctx, domain.RoleResearcher, saved.ID); err != nil {
		t.Fatalf("retrieve patient: %v", err)
	}
	if len(audit.Events) == 0 {
		t.Fatalf("expected audit events recorded")
	}
}

func TestSearchPatients(t *testing.T) {
	ctx := context.Background()
	fhir := adapter.NewMemoryFHIRClient()
	hl7 := adapter.NewMemoryHL7Publisher()
	audit := adapter.NewMemoryAuditSink()
	svc := usecase.New(fhir, hl7, audit)

	_, _ = svc.RegisterPatient(ctx, domain.RoleClinician, domain.Patient{Identifier: "XYZ", Names: []domain.HumanName{{Family: "Doe"}}})
	results, err := svc.SearchPatients(ctx, domain.RoleResearcher, "doe")
	if err != nil {
		t.Fatalf("search patients: %v", err)
	}
	if len(results) != 1 {
		t.Fatalf("expected 1 search result, got %d", len(results))
	}
	if len(audit.Events) == 0 {
		t.Fatalf("expected audit event for search")
	}
}

func TestRecordObservation(t *testing.T) {
	ctx := context.Background()
	fhir := adapter.NewMemoryFHIRClient()
	hl7 := adapter.NewMemoryHL7Publisher()
	audit := adapter.NewMemoryAuditSink()
	svc := usecase.New(fhir, hl7, audit)

	patient, _ := svc.RegisterPatient(ctx, domain.RoleClinician, domain.Patient{Identifier: "obspat"})
	obs := domain.Observation{PatientID: patient.ID, Code: "hr", Value: "72", Unit: "bpm", Effective: time.Now()}
	if err := svc.RecordObservation(ctx, domain.RoleClinician, obs); err != nil {
		t.Fatalf("record observation: %v", err)
	}
	if len(hl7.Messages) != 2 { // ADT + ORU
		t.Fatalf("expected 2 HL7 messages, got %d", len(hl7.Messages))
	}
	stored, _ := svc.ListObservations(ctx, domain.RoleResearcher, patient.ID)
	if len(stored) != 1 {
		t.Fatalf("expected 1 stored observation, got %d", len(stored))
	}
	if len(audit.Events) < 2 {
		t.Fatalf("expected observation audit events, got %d", len(audit.Events))
	}
}

func TestModuleCatalogExposesEpicGroups(t *testing.T) {
	ctx := context.Background()
	svc := usecase.New(adapter.NewMemoryFHIRClient(), adapter.NewMemoryHL7Publisher(), adapter.NewMemoryAuditSink())
	catalog := svc.ModuleCatalog(ctx)
	if len(catalog[domain.ModuleCategoryClinical]) < 5 {
		t.Fatalf("expected clinical catalog to include Epic specialties")
	}
	if len(catalog[domain.ModuleCategoryRevenue]) == 0 {
		t.Fatalf("expected revenue catalog entries present")
	}
	catalog[domain.ModuleCategoryMobility][0].FedlifyServices[0] = "mutated"
	fresh := svc.ModuleCatalog(ctx)
	if fresh[domain.ModuleCategoryMobility][0].FedlifyServices[0] == "mutated" {
		t.Fatalf("expected module catalog to return deep copy")
	}
}

func TestModuleBlueprintCatalog(t *testing.T) {
	ctx := context.Background()
	svc := usecase.New(adapter.NewMemoryFHIRClient(), adapter.NewMemoryHL7Publisher(), adapter.NewMemoryAuditSink())
	blueprints := svc.ModuleBlueprintCatalog(ctx)
	if len(blueprints[domain.ModuleCategoryClinical]) == 0 {
		t.Fatalf("expected clinical blueprints")
	}
	first := blueprints[domain.ModuleCategoryClinical][0]
	first.Entities[0].Name = "mutated"
	fresh := svc.ModuleBlueprintCatalog(ctx)
	if fresh[domain.ModuleCategoryClinical][0].Entities[0].Name == "mutated" {
		t.Fatalf("expected deep copy from blueprint catalog")
	}
}

func TestModuleBlueprintLookup(t *testing.T) {
	ctx := context.Background()
	svc := usecase.New(adapter.NewMemoryFHIRClient(), adapter.NewMemoryHL7Publisher(), adapter.NewMemoryAuditSink())
	blueprint, ok := svc.ModuleBlueprint(ctx, "willow")
	if !ok {
		t.Fatalf("expected willow blueprint available")
	}
	if len(blueprint.Entities) == 0 || len(blueprint.Services) == 0 {
		t.Fatalf("expected blueprint to include entities and services")
	}
	if _, ok := svc.ModuleBlueprint(ctx, "unknown"); ok {
		t.Fatalf("expected missing blueprint to return false")
	}
}
