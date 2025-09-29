package domain

import "slices"

// ModuleEntity models a core entity managed by a module along with the
// standards it aligns to.
type ModuleEntity struct {
	Name          string
	Description   string
	FHIRResources []string
	HL7Segments   []string
	Roles         []Role
	DataSources   []string
}

// ModuleService describes a service surface area that supports a module's
// workflows.
type ModuleService struct {
	Name            string
	Description     string
	Operations      []string
	Inputs          []string
	Outputs         []string
	RelatedEntities []string
	Standards       []string
	EventTopics     []string
}

// ModuleBlueprint binds a module definition with its entities and services.
type ModuleBlueprint struct {
	Category ModuleCategory
	Module   Module
	Entities []ModuleEntity
	Services []ModuleService
}

// Clone returns a deep copy of the blueprint so callers can safely mutate the
// result.
func (b ModuleBlueprint) Clone() ModuleBlueprint {
	clone := ModuleBlueprint{Category: b.Category, Module: b.Module}
	clone.Module.Capabilities = slices.Clone(b.Module.Capabilities)
	clone.Module.FedlifyServices = slices.Clone(b.Module.FedlifyServices)
	clone.Module.EpicReferences = slices.Clone(b.Module.EpicReferences)
	clone.Entities = make([]ModuleEntity, len(b.Entities))
	for i, entity := range b.Entities {
		entity.FHIRResources = slices.Clone(entity.FHIRResources)
		entity.HL7Segments = slices.Clone(entity.HL7Segments)
		entity.Roles = slices.Clone(entity.Roles)
		entity.DataSources = slices.Clone(entity.DataSources)
		clone.Entities[i] = entity
	}
	clone.Services = make([]ModuleService, len(b.Services))
	for i, svc := range b.Services {
		svc.Operations = slices.Clone(svc.Operations)
		svc.Inputs = slices.Clone(svc.Inputs)
		svc.Outputs = slices.Clone(svc.Outputs)
		svc.RelatedEntities = slices.Clone(svc.RelatedEntities)
		svc.Standards = slices.Clone(svc.Standards)
		svc.EventTopics = slices.Clone(svc.EventTopics)
		clone.Services[i] = svc
	}
	return clone
}

// ModuleBlueprintCatalog indexes blueprints by category for convenient lookup.
type ModuleBlueprintCatalog map[ModuleCategory][]ModuleBlueprint

// Clone returns a deep copy of the catalog.
func (c ModuleBlueprintCatalog) Clone() ModuleBlueprintCatalog {
	cloned := make(ModuleBlueprintCatalog, len(c))
	for category, blueprints := range c {
		if len(blueprints) == 0 {
			cloned[category] = nil
			continue
		}
		copySlice := make([]ModuleBlueprint, len(blueprints))
		for i, blueprint := range blueprints {
			copySlice[i] = blueprint.Clone()
		}
		cloned[category] = copySlice
	}
	return cloned
}

// FindByKey returns the blueprint for a module key if present.
func (c ModuleBlueprintCatalog) FindByKey(key string) (ModuleBlueprint, bool) {
	for _, blueprints := range c {
		for _, blueprint := range blueprints {
			if blueprint.Module.Key == key {
				return blueprint.Clone(), true
			}
		}
	}
	return ModuleBlueprint{}, false
}

// DefaultModuleBlueprintCatalog exposes the seeded module blueprints.
func DefaultModuleBlueprintCatalog() ModuleBlueprintCatalog {
	return defaultModuleBlueprints.Clone()
}

// blueprintSeed captures entity/service projections for each module key.
type blueprintSeed struct {
	Entities []ModuleEntity
	Services []ModuleService
}

var moduleBlueprintSeed = map[string]blueprintSeed{
	"epiccare_ambulatory": {
		Entities: []ModuleEntity{
			{
				Name:          "AmbulatoryEncounter",
				Description:   "Outpatient encounter record with visit, diagnosis, and plan details.",
				FHIRResources: []string{"Encounter", "Condition", "CarePlan"},
				HL7Segments:   []string{"PV1", "DG1"},
				Roles:         []Role{RoleClinician, RoleAdministrator},
				DataSources:   []string{"postgres", "fhir"},
			},
			{
				Name:          "PractitionerAssignment",
				Description:   "Links practitioners, specialties, and schedule templates for a clinic.",
				FHIRResources: []string{"Practitioner", "PractitionerRole", "Schedule"},
				HL7Segments:   []string{"PRD"},
				Roles:         []Role{RoleAdministrator},
				DataSources:   []string{"fhir"},
			},
		},
		Services: []ModuleService{
			{
				Name:            "EncounterWorkflowService",
				Description:     "Manages encounter lifecycle, documentation, and routing for outpatient visits.",
				Operations:      []string{"OpenEncounter", "DocumentVisit", "SignEncounter"},
				Inputs:          []string{"AmbulatoryEncounter", "PractitionerAssignment"},
				Outputs:         []string{"FHIR Encounter", "HL7 ADT"},
				RelatedEntities: []string{"AmbulatoryEncounter"},
				Standards:       []string{"FHIR Encounter", "HL7 ADT"},
				EventTopics:     []string{"ehr.encounter.created", "ehr.encounter.signed"},
			},
			{
				Name:            "OrderEntryService",
				Description:     "Captures outpatient orders and routes to downstream ancillary systems.",
				Operations:      []string{"PlaceOrder", "CancelOrder"},
				Inputs:          []string{"AmbulatoryEncounter"},
				Outputs:         []string{"HL7 ORM", "FHIR ServiceRequest"},
				RelatedEntities: []string{"AmbulatoryEncounter", "PractitionerAssignment"},
				Standards:       []string{"HL7 ORM", "FHIR ServiceRequest"},
				EventTopics:     []string{"orders.placed", "orders.canceled"},
			},
		},
	},
	"epiccare_inpatient": {
		Entities: []ModuleEntity{
			{
				Name:          "InpatientEncounter",
				Description:   "Inpatient stay record tracking bed, unit, and care team assignments.",
				FHIRResources: []string{"Encounter", "Location", "CareTeam"},
				HL7Segments:   []string{"PV1", "PV2"},
				Roles:         []Role{RoleClinician, RoleAdministrator},
				DataSources:   []string{"postgres", "fhir"},
			},
			{
				Name:          "InterdisciplinaryPlan",
				Description:   "Care plans and tasks shared across inpatient disciplines.",
				FHIRResources: []string{"CarePlan", "Task"},
				HL7Segments:   []string{"OBR", "NTE"},
				Roles:         []Role{RoleClinician, RoleDataSteward},
				DataSources:   []string{"fhir"},
			},
		},
		Services: []ModuleService{
			{
				Name:            "BedManagementService",
				Description:     "Allocates beds, handles transfers, and synchronizes ADT events.",
				Operations:      []string{"AssignBed", "Transfer", "Discharge"},
				Inputs:          []string{"InpatientEncounter"},
				Outputs:         []string{"HL7 ADT", "FHIR Encounter"},
				RelatedEntities: []string{"InpatientEncounter"},
				Standards:       []string{"HL7 ADT", "FHIR Encounter"},
				EventTopics:     []string{"adt.transfer", "adt.discharge"},
			},
			{
				Name:            "RoundsCoordinationService",
				Description:     "Coordinates multidisciplinary rounds notes, tasks, and sign-outs.",
				Operations:      []string{"CreateRoundsNote", "AssignTask"},
				Inputs:          []string{"InterdisciplinaryPlan"},
				Outputs:         []string{"FHIR CarePlan", "Audit Event"},
				RelatedEntities: []string{"InterdisciplinaryPlan"},
				Standards:       []string{"FHIR CarePlan"},
				EventTopics:     []string{"rounds.task.created", "rounds.task.completed"},
			},
		},
	},
	"stork": {
		Entities: []ModuleEntity{
			{
				Name:          "PregnancyEpisode",
				Description:   "Tracks prenatal visits, risk factors, and estimated delivery dates.",
				FHIRResources: []string{"EpisodeOfCare", "Observation"},
				HL7Segments:   []string{"OBX"},
				Roles:         []Role{RoleClinician},
				DataSources:   []string{"fhir"},
			},
			{
				Name:          "LaborEvent",
				Description:   "Monitors labor progression, fetal heart tracings, and delivery outcomes.",
				FHIRResources: []string{"Observation", "Procedure"},
				HL7Segments:   []string{"OBR", "OBX"},
				Roles:         []Role{RoleClinician},
				DataSources:   []string{"fhir", "stream"},
			},
		},
		Services: []ModuleService{
			{
				Name:            "LaborMonitoringService",
				Description:     "Aggregates fetal monitoring feeds and alerts care teams of changes.",
				Operations:      []string{"RecordTracing", "EscalateAlert"},
				Inputs:          []string{"LaborEvent"},
				Outputs:         []string{"Notification", "Observation"},
				RelatedEntities: []string{"LaborEvent"},
				Standards:       []string{"HL7 ORU", "FHIR Observation"},
				EventTopics:     []string{"labor.alert.raised"},
			},
			{
				Name:            "BirthDocumentationService",
				Description:     "Captures delivery summary, newborn details, and discharge instructions.",
				Operations:      []string{"RecordDelivery", "RegisterNewborn"},
				Inputs:          []string{"PregnancyEpisode", "LaborEvent"},
				Outputs:         []string{"FHIR Composition", "HL7 ADT"},
				RelatedEntities: []string{"PregnancyEpisode", "LaborEvent"},
				Standards:       []string{"FHIR Composition", "HL7 ADT"},
				EventTopics:     []string{"birth.newborn.registered"},
			},
		},
	},
	"beacon": {
		Entities: []ModuleEntity{
			{
				Name:          "OncologyProtocol",
				Description:   "Defines regimen cycles, dosing rules, and supportive therapies.",
				FHIRResources: []string{"PlanDefinition", "Medication"},
				HL7Segments:   []string{"RXO", "RXA"},
				Roles:         []Role{RoleClinician, RoleDataSteward},
				DataSources:   []string{"postgres", "fhir"},
			},
			{
				Name:          "InfusionVisit",
				Description:   "Session-level tracking of infusion administrations and reactions.",
				FHIRResources: []string{"MedicationAdministration", "Observation"},
				HL7Segments:   []string{"RXA", "OBX"},
				Roles:         []Role{RoleClinician},
				DataSources:   []string{"fhir"},
			},
		},
		Services: []ModuleService{
			{
				Name:            "ProtocolManagementService",
				Description:     "Version-controls chemotherapy protocols and validates orders against them.",
				Operations:      []string{"PublishProtocol", "ValidateOrder"},
				Inputs:          []string{"OncologyProtocol"},
				Outputs:         []string{"FHIR PlanDefinition", "Alert"},
				RelatedEntities: []string{"OncologyProtocol"},
				Standards:       []string{"FHIR PlanDefinition"},
				EventTopics:     []string{"oncology.protocol.updated"},
			},
			{
				Name:            "InfusionDocumentationService",
				Description:     "Records administrations, adverse events, and communicates to pharmacy.",
				Operations:      []string{"StartInfusion", "RecordReaction"},
				Inputs:          []string{"InfusionVisit"},
				Outputs:         []string{"HL7 RDE", "FHIR MedicationAdministration"},
				RelatedEntities: []string{"InfusionVisit"},
				Standards:       []string{"HL7 RDE", "FHIR MedicationAdministration"},
				EventTopics:     []string{"infusion.reaction"},
			},
		},
	},
	"cupid": {
		Entities: []ModuleEntity{
			{
				Name:          "CardiologyStudy",
				Description:   "Structured cardiology study with imaging references and results.",
				FHIRResources: []string{"ImagingStudy", "DiagnosticReport"},
				HL7Segments:   []string{"OBR", "OBX"},
				Roles:         []Role{RoleClinician},
				DataSources:   []string{"pacs", "fhir"},
			},
			{
				Name:          "CathLabProcedure",
				Description:   "Interventional cardiology procedure details and device usage.",
				FHIRResources: []string{"Procedure", "Device"},
				HL7Segments:   []string{"ORU", "ORC"},
				Roles:         []Role{RoleClinician, RoleAdministrator},
				DataSources:   []string{"fhir"},
			},
		},
		Services: []ModuleService{
			{
				Name:            "ImagingResultService",
				Description:     "Transforms cardiology results into structured reports for downstream systems.",
				Operations:      []string{"IngestImaging", "PublishResult"},
				Inputs:          []string{"CardiologyStudy"},
				Outputs:         []string{"FHIR DiagnosticReport", "HL7 ORU"},
				RelatedEntities: []string{"CardiologyStudy"},
				Standards:       []string{"HL7 ORU", "FHIR DiagnosticReport"},
				EventTopics:     []string{"cardiology.report.published"},
			},
			{
				Name:            "CathLabSchedulingService",
				Description:     "Coordinates cath lab resources, devices, and staff assignments.",
				Operations:      []string{"ScheduleProcedure", "AssignStaff"},
				Inputs:          []string{"CathLabProcedure"},
				Outputs:         []string{"Calendar Event", "Notification"},
				RelatedEntities: []string{"CathLabProcedure"},
				Standards:       []string{"FHIR Appointment"},
				EventTopics:     []string{"cathlab.schedule.updated"},
			},
		},
	},
	"optime_anesthesia": {
		Entities: []ModuleEntity{
			{
				Name:          "SurgicalCase",
				Description:   "Represents a scheduled surgical procedure with resources and times.",
				FHIRResources: []string{"Procedure", "Appointment"},
				HL7Segments:   []string{"SCH", "ORC"},
				Roles:         []Role{RoleClinician, RoleAdministrator},
				DataSources:   []string{"postgres", "fhir"},
			},
			{
				Name:          "AnesthesiaRecord",
				Description:   "Intraoperative anesthesia documentation with vitals and medications.",
				FHIRResources: []string{"Observation", "MedicationAdministration"},
				HL7Segments:   []string{"ORU", "OBX"},
				Roles:         []Role{RoleClinician},
				DataSources:   []string{"fhir", "stream"},
			},
		},
		Services: []ModuleService{
			{
				Name:            "ORSchedulingService",
				Description:     "Optimizes block schedules, staffing, and room turnover for surgeries.",
				Operations:      []string{"CreateCase", "UpdateCase", "ReleaseBlock"},
				Inputs:          []string{"SurgicalCase"},
				Outputs:         []string{"HL7 SIU", "FHIR Appointment"},
				RelatedEntities: []string{"SurgicalCase"},
				Standards:       []string{"HL7 SIU", "FHIR Appointment"},
				EventTopics:     []string{"or.case.updated"},
			},
			{
				Name:            "AnesthesiaMonitoringService",
				Description:     "Streams vital signs, anesthesia events, and medication administrations.",
				Operations:      []string{"RecordVital", "DocumentMedication"},
				Inputs:          []string{"AnesthesiaRecord"},
				Outputs:         []string{"FHIR Observation", "FHIR MedicationAdministration"},
				RelatedEntities: []string{"AnesthesiaRecord"},
				Standards:       []string{"FHIR Observation"},
				EventTopics:     []string{"anesthesia.vitals"},
			},
		},
	},
	"radiant": {
		Entities: []ModuleEntity{
			{
				Name:          "ImagingOrder",
				Description:   "Order for radiology procedure with protocol and indication.",
				FHIRResources: []string{"ServiceRequest", "ImagingStudy"},
				HL7Segments:   []string{"ORM", "OBR"},
				Roles:         []Role{RoleClinician},
				DataSources:   []string{"postgres", "fhir"},
			},
			{
				Name:          "ModalityWorklistItem",
				Description:   "Technologist worklist entry with patient prep details.",
				FHIRResources: []string{"Task"},
				HL7Segments:   []string{"MWL"},
				Roles:         []Role{RoleClinician, RoleAdministrator},
				DataSources:   []string{"pacs"},
			},
		},
		Services: []ModuleService{
			{
				Name:            "OrderRoutingService",
				Description:     "Manages DICOM modality worklists and synchronizes status updates.",
				Operations:      []string{"CreateOrder", "UpdateStatus"},
				Inputs:          []string{"ImagingOrder"},
				Outputs:         []string{"DICOM MWL", "HL7 ORM"},
				RelatedEntities: []string{"ImagingOrder", "ModalityWorklistItem"},
				Standards:       []string{"HL7 ORM", "DICOM MWL"},
				EventTopics:     []string{"radiology.order.updated"},
			},
			{
				Name:            "ResultsDistributionService",
				Description:     "Publishes finalized imaging results to EHR, portal, and downstream consumers.",
				Operations:      []string{"PublishReport", "NotifyClinician"},
				Inputs:          []string{"ImagingOrder"},
				Outputs:         []string{"FHIR DiagnosticReport", "Notification"},
				RelatedEntities: []string{"ImagingOrder"},
				Standards:       []string{"FHIR DiagnosticReport", "HL7 ORU"},
				EventTopics:     []string{"radiology.report.finalized"},
			},
		},
	},
	"willow": {
		Entities: []ModuleEntity{
			{
				Name:          "MedicationInventory",
				Description:   "Tracks formulary items, stock levels, and dispensing units.",
				FHIRResources: []string{"Medication", "InventoryReport"},
				HL7Segments:   []string{"RDS", "RDE"},
				Roles:         []Role{RoleClinician, RoleAdministrator},
				DataSources:   []string{"postgres"},
			},
			{
				Name:          "PharmacyOrder",
				Description:   "Medication orders with dosing, route, and timing instructions.",
				FHIRResources: []string{"MedicationRequest"},
				HL7Segments:   []string{"RXO", "RXE"},
				Roles:         []Role{RoleClinician},
				DataSources:   []string{"fhir"},
			},
		},
		Services: []ModuleService{
			{
				Name:            "MedicationDispensingService",
				Description:     "Controls dispensing cabinets, barcode checks, and administration records.",
				Operations:      []string{"Pick", "Verify", "Dispense"},
				Inputs:          []string{"PharmacyOrder", "MedicationInventory"},
				Outputs:         []string{"HL7 RDS", "FHIR MedicationAdministration"},
				RelatedEntities: []string{"PharmacyOrder", "MedicationInventory"},
				Standards:       []string{"HL7 RDS", "FHIR MedicationAdministration"},
				EventTopics:     []string{"medication.dispensed"},
			},
			{
				Name:            "FormularyManagementService",
				Description:     "Maintains formulary, substitutions, and restriction policies.",
				Operations:      []string{"AddMedication", "UpdateRestriction"},
				Inputs:          []string{"MedicationInventory"},
				Outputs:         []string{"FHIR Medication", "Policy Document"},
				RelatedEntities: []string{"MedicationInventory"},
				Standards:       []string{"FHIR Medication"},
				EventTopics:     []string{"formulary.updated"},
			},
		},
	},
	"bugsy": {
		Entities: []ModuleEntity{
			{
				Name:          "InfectionCase",
				Description:   "Represents a reportable infection event with organism and location details.",
				FHIRResources: []string{"Condition", "Specimen"},
				HL7Segments:   []string{"OBX", "SPM"},
				Roles:         []Role{RoleDataSteward, RoleClinician},
				DataSources:   []string{"postgres", "fhir"},
			},
			{
				Name:          "SurveillanceRule",
				Description:   "Configurable triggers for surveillance and reporting.",
				FHIRResources: []string{"PlanDefinition"},
				HL7Segments:   []string{"NTE"},
				Roles:         []Role{RoleAdministrator},
				DataSources:   []string{"postgres"},
			},
		},
		Services: []ModuleService{
			{
				Name:            "SurveillanceEngineService",
				Description:     "Evaluates lab results and ADT feeds against infection prevention rules.",
				Operations:      []string{"EvaluateResult", "TriggerInvestigation"},
				Inputs:          []string{"InfectionCase", "SurveillanceRule"},
				Outputs:         []string{"Alert", "PublicHealthReport"},
				RelatedEntities: []string{"InfectionCase"},
				Standards:       []string{"HL7 ORU", "FHIR Condition"},
				EventTopics:     []string{"infection.case.opened"},
			},
			{
				Name:            "CaseManagementService",
				Description:     "Supports case workflows, documentation, and reporting deadlines.",
				Operations:      []string{"CreateCase", "CloseCase"},
				Inputs:          []string{"InfectionCase"},
				Outputs:         []string{"Audit Event", "Report"},
				RelatedEntities: []string{"InfectionCase"},
				Standards:       []string{"FHIR Provenance"},
				EventTopics:     []string{"infection.case.closed"},
			},
		},
	},
	"phoenix": {
		Entities: []ModuleEntity{
			{
				Name:          "TransplantCandidate",
				Description:   "Maintains waitlist status, compatibility, and evaluation results.",
				FHIRResources: []string{"Patient", "Observation"},
				HL7Segments:   []string{"ADT", "OBX"},
				Roles:         []Role{RoleClinician, RoleAdministrator},
				DataSources:   []string{"postgres", "fhir"},
			},
			{
				Name:          "TransplantEpisode",
				Description:   "Documents transplant surgeries and follow-up milestones.",
				FHIRResources: []string{"Procedure", "CarePlan"},
				HL7Segments:   []string{"ORU", "ORC"},
				Roles:         []Role{RoleClinician},
				DataSources:   []string{"fhir"},
			},
		},
		Services: []ModuleService{
			{
				Name:            "WaitlistManagementService",
				Description:     "Scores candidates, handles organ offers, and tracks regulatory data.",
				Operations:      []string{"UpdatePriority", "RecordOffer"},
				Inputs:          []string{"TransplantCandidate"},
				Outputs:         []string{"Registry Submission", "Notification"},
				RelatedEntities: []string{"TransplantCandidate"},
				Standards:       []string{"FHIR List"},
				EventTopics:     []string{"transplant.offer.recorded"},
			},
			{
				Name:            "TransplantCareService",
				Description:     "Manages perioperative tasks, immunosuppression plans, and follow-ups.",
				Operations:      []string{"CreateCarePlan", "TrackMilestone"},
				Inputs:          []string{"TransplantEpisode"},
				Outputs:         []string{"FHIR CarePlan", "Audit Event"},
				RelatedEntities: []string{"TransplantEpisode"},
				Standards:       []string{"FHIR CarePlan"},
				EventTopics:     []string{"transplant.milestone.completed"},
			},
		},
	},
	"mychart": {
		Entities: []ModuleEntity{
			{
				Name:          "PortalAccount",
				Description:   "Patient-facing account with communication preferences and linked records.",
				FHIRResources: []string{"Patient", "Communication"},
				HL7Segments:   []string{"PID"},
				Roles:         []Role{RoleAdministrator},
				DataSources:   []string{"postgres"},
			},
			{
				Name:          "PortalSession",
				Description:   "Tracks authenticated sessions, devices, and scope of access.",
				FHIRResources: []string{"AuditEvent"},
				HL7Segments:   []string{},
				Roles:         []Role{RoleAdministrator},
				DataSources:   []string{"redis"},
			},
		},
		Services: []ModuleService{
			{
				Name:            "PortalAuthenticationService",
				Description:     "Handles OAuth login, MFA enrollment, and device trust for patients.",
				Operations:      []string{"InitiateOAuth", "ExchangeToken", "RevokeSession"},
				Inputs:          []string{"PortalAccount", "PortalSession"},
				Outputs:         []string{"JWT", "Audit Event"},
				RelatedEntities: []string{"PortalAccount", "PortalSession"},
				Standards:       []string{"OIDC", "FHIR Patient"},
				EventTopics:     []string{"portal.session.created"},
			},
			{
				Name:            "PortalMessagingService",
				Description:     "Supports secure messaging, attachments, and notifications with care teams.",
				Operations:      []string{"SendMessage", "UploadAttachment"},
				Inputs:          []string{"PortalAccount"},
				Outputs:         []string{"Message", "Notification"},
				RelatedEntities: []string{"PortalAccount"},
				Standards:       []string{"FHIR Communication"},
				EventTopics:     []string{"portal.message.sent"},
			},
		},
	},
	"mychart_bedside": {
		Entities: []ModuleEntity{
			{
				Name:          "BedsideDevice",
				Description:   "Provisioned tablet with patient context and available experiences.",
				FHIRResources: []string{"Device"},
				HL7Segments:   []string{},
				Roles:         []Role{RoleAdministrator},
				DataSources:   []string{"inventory"},
			},
			{
				Name:          "ServiceRequestTicket",
				Description:   "Room service, housekeeping, and other non-clinical requests.",
				FHIRResources: []string{"Task"},
				HL7Segments:   []string{"NTE"},
				Roles:         []Role{RoleClinician, RoleAdministrator},
				DataSources:   []string{"postgres"},
			},
		},
		Services: []ModuleService{
			{
				Name:            "BedsideExperienceService",
				Description:     "Delivers patient education, schedules, and feedback surveys to tablets.",
				Operations:      []string{"AssignDevice", "PublishEducation", "CollectFeedback"},
				Inputs:          []string{"BedsideDevice"},
				Outputs:         []string{"Content Package", "Survey Response"},
				RelatedEntities: []string{"BedsideDevice"},
				Standards:       []string{"FHIR Media"},
				EventTopics:     []string{"bedside.device.assigned"},
			},
			{
				Name:            "HospitalityRequestService",
				Description:     "Routes service tickets to facilities, nutrition, or nursing teams.",
				Operations:      []string{"CreateTicket", "UpdateTicket"},
				Inputs:          []string{"ServiceRequestTicket"},
				Outputs:         []string{"Notification", "Task"},
				RelatedEntities: []string{"ServiceRequestTicket"},
				Standards:       []string{"FHIR Task"},
				EventTopics:     []string{"bedside.ticket.created"},
			},
		},
	},
	"care_everywhere": {
		Entities: []ModuleEntity{
			{
				Name:          "ExternalDocument",
				Description:   "Clinical documents retrieved from HIE partners.",
				FHIRResources: []string{"DocumentReference"},
				HL7Segments:   []string{"CCD"},
				Roles:         []Role{RoleDataSteward},
				DataSources:   []string{"s3"},
			},
			{
				Name:          "ConsentRecord",
				Description:   "Tracks patient consent for record sharing across organizations.",
				FHIRResources: []string{"Consent"},
				HL7Segments:   []string{"MSH"},
				Roles:         []Role{RoleAdministrator},
				DataSources:   []string{"postgres"},
			},
		},
		Services: []ModuleService{
			{
				Name:            "HIEConnectivityService",
				Description:     "Manages Carequality/TEFCA endpoints, certificates, and query flows.",
				Operations:      []string{"RegisterEndpoint", "QueryDocuments"},
				Inputs:          []string{"ExternalDocument", "ConsentRecord"},
				Outputs:         []string{"FHIR Bundle", "Audit Event"},
				RelatedEntities: []string{"ExternalDocument"},
				Standards:       []string{"IHE XDS.b", "FHIR"},
				EventTopics:     []string{"hie.document.retrieved"},
			},
			{
				Name:            "DocumentReconciliationService",
				Description:     "Supports clinician reconciliation of external medications and problems.",
				Operations:      []string{"QueueDocument", "AcceptEntry", "RejectEntry"},
				Inputs:          []string{"ExternalDocument"},
				Outputs:         []string{"FHIR MedicationStatement", "Audit Event"},
				RelatedEntities: []string{"ExternalDocument"},
				Standards:       []string{"FHIR MedicationStatement"},
				EventTopics:     []string{"hie.reconciliation.completed"},
			},
		},
	},
	"cogito": {
		Entities: []ModuleEntity{
			{
				Name:          "AnalyticsDataset",
				Description:   "Curated dataset with governed schema and refresh cadence.",
				FHIRResources: []string{"Measure", "MeasureReport"},
				HL7Segments:   []string{},
				Roles:         []Role{RoleDataSteward},
				DataSources:   []string{"warehouse"},
			},
			{
				Name:          "AnalyticsPipeline",
				Description:   "ETL/ELT pipeline definitions with lineage metadata.",
				FHIRResources: []string{},
				HL7Segments:   []string{},
				Roles:         []Role{RoleAdministrator},
				DataSources:   []string{"warehouse"},
			},
		},
		Services: []ModuleService{
			{
				Name:            "DataPipelineService",
				Description:     "Schedules extracts, orchestrates transforms, and publishes datasets.",
				Operations:      []string{"RunPipeline", "ValidateData"},
				Inputs:          []string{"AnalyticsPipeline"},
				Outputs:         []string{"Dataset", "QualityReport"},
				RelatedEntities: []string{"AnalyticsDataset", "AnalyticsPipeline"},
				Standards:       []string{"FHIR MeasureReport", "dbt"},
				EventTopics:     []string{"analytics.pipeline.completed"},
			},
			{
				Name:            "GovernedAccessService",
				Description:     "Manages dataset access approvals and audit trails.",
				Operations:      []string{"RequestAccess", "ApproveAccess"},
				Inputs:          []string{"AnalyticsDataset"},
				Outputs:         []string{"Access Grant", "Audit Event"},
				RelatedEntities: []string{"AnalyticsDataset"},
				Standards:       []string{"FHIR AuditEvent"},
				EventTopics:     []string{"analytics.access.approved"},
			},
		},
	},
	"slicer_dicer": {
		Entities: []ModuleEntity{
			{
				Name:          "CohortDefinition",
				Description:   "User-defined cohort with inclusion/exclusion criteria and filters.",
				FHIRResources: []string{"Group", "Measure"},
				HL7Segments:   []string{},
				Roles:         []Role{RoleResearcher},
				DataSources:   []string{"warehouse"},
			},
			{
				Name:          "SavedInsight",
				Description:   "Persisted analytics slices that can be refreshed or shared.",
				FHIRResources: []string{},
				HL7Segments:   []string{},
				Roles:         []Role{RoleResearcher, RoleDataSteward},
				DataSources:   []string{"postgres"},
			},
		},
		Services: []ModuleService{
			{
				Name:            "CohortQueryService",
				Description:     "Executes cohort definitions across governed datasets and returns aggregates.",
				Operations:      []string{"ExecuteCohort", "ExportCohort"},
				Inputs:          []string{"CohortDefinition"},
				Outputs:         []string{"AggregateResult", "FHIR Group"},
				RelatedEntities: []string{"CohortDefinition"},
				Standards:       []string{"FHIR Group"},
				EventTopics:     []string{"cohort.query.executed"},
			},
			{
				Name:            "InsightSharingService",
				Description:     "Manages saved insights, sharing permissions, and refresh scheduling.",
				Operations:      []string{"SaveInsight", "ShareInsight"},
				Inputs:          []string{"SavedInsight"},
				Outputs:         []string{"Insight", "Notification"},
				RelatedEntities: []string{"SavedInsight"},
				Standards:       []string{"FHIR MeasureReport"},
				EventTopics:     []string{"cohort.insight.updated"},
			},
		},
	},
	"healthy_planet": {
		Entities: []ModuleEntity{
			{
				Name:          "PopulationRegistry",
				Description:   "Registry of attributed patients with program enrollment metadata.",
				FHIRResources: []string{"Group", "List"},
				HL7Segments:   []string{},
				Roles:         []Role{RoleDataSteward, RoleClinician},
				DataSources:   []string{"warehouse", "fhir"},
			},
			{
				Name:          "CareGap",
				Description:   "Identified gaps in care with due dates and responsible parties.",
				FHIRResources: []string{"DetectedIssue", "Task"},
				HL7Segments:   []string{},
				Roles:         []Role{RoleClinician},
				DataSources:   []string{"postgres"},
			},
		},
		Services: []ModuleService{
			{
				Name:            "RiskStratificationService",
				Description:     "Calculates risk scores and assigns care management tiers.",
				Operations:      []string{"ComputeRisk", "UpdateTier"},
				Inputs:          []string{"PopulationRegistry"},
				Outputs:         []string{"RiskScore", "FHIR Observation"},
				RelatedEntities: []string{"PopulationRegistry"},
				Standards:       []string{"FHIR Observation"},
				EventTopics:     []string{"population.risk.updated"},
			},
			{
				Name:            "CareGapOrchestrationService",
				Description:     "Creates tasks, notifications, and outreach campaigns for open care gaps.",
				Operations:      []string{"CreateCareGap", "ResolveCareGap"},
				Inputs:          []string{"CareGap"},
				Outputs:         []string{"FHIR Task", "Notification"},
				RelatedEntities: []string{"CareGap"},
				Standards:       []string{"FHIR Task"},
				EventTopics:     []string{"caregap.created", "caregap.closed"},
			},
		},
	},
	"resolute_hb": {
		Entities: []ModuleEntity{
			{
				Name:          "InpatientAccount",
				Description:   "Hospital billing account with coverage, charges, and payments.",
				FHIRResources: []string{"Account", "Coverage"},
				HL7Segments:   []string{"FT1", "IN1"},
				Roles:         []Role{RoleAdministrator},
				DataSources:   []string{"postgres"},
			},
			{
				Name:          "ClaimBatch",
				Description:   "Group of claims prepared for transmission to payers.",
				FHIRResources: []string{"Claim", "ClaimResponse"},
				HL7Segments:   []string{"837I"},
				Roles:         []Role{RoleAdministrator},
				DataSources:   []string{"s3"},
			},
		},
		Services: []ModuleService{
			{
				Name:            "CoverageManagementService",
				Description:     "Validates coverages, manages coordination of benefits, and alerts denials.",
				Operations:      []string{"VerifyCoverage", "UpdateCoverage"},
				Inputs:          []string{"InpatientAccount"},
				Outputs:         []string{"EligibilityResponse", "Notification"},
				RelatedEntities: []string{"InpatientAccount"},
				Standards:       []string{"X12 270/271", "FHIR Coverage"},
				EventTopics:     []string{"coverage.verified"},
			},
			{
				Name:            "ClaimSubmissionService",
				Description:     "Aggregates charges, generates claims, and tracks payer acknowledgements.",
				Operations:      []string{"GenerateClaim", "PostRemittance"},
				Inputs:          []string{"ClaimBatch"},
				Outputs:         []string{"837I", "835"},
				RelatedEntities: []string{"ClaimBatch"},
				Standards:       []string{"X12 837", "X12 835"},
				EventTopics:     []string{"claim.submitted", "remittance.received"},
			},
		},
	},
	"resolute_pb": {
		Entities: []ModuleEntity{
			{
				Name:          "ProfessionalAccount",
				Description:   "Professional billing account with encounters, CPT codes, and modifiers.",
				FHIRResources: []string{"Account"},
				HL7Segments:   []string{"FT1"},
				Roles:         []Role{RoleAdministrator},
				DataSources:   []string{"postgres"},
			},
			{
				Name:          "ChargeCaptureEntry",
				Description:   "Captures visit-level charges, diagnosis, and procedure codes.",
				FHIRResources: []string{"ChargeItem"},
				HL7Segments:   []string{"DFT"},
				Roles:         []Role{RoleClinician},
				DataSources:   []string{"postgres"},
			},
		},
		Services: []ModuleService{
			{
				Name:            "ChargeCaptureService",
				Description:     "Collects charges from encounters, validates coding, and posts to accounts.",
				Operations:      []string{"RecordCharge", "ValidateCharge"},
				Inputs:          []string{"ChargeCaptureEntry"},
				Outputs:         []string{"ChargeItem", "Error"},
				RelatedEntities: []string{"ChargeCaptureEntry", "ProfessionalAccount"},
				Standards:       []string{"HL7 DFT", "FHIR ChargeItem"},
				EventTopics:     []string{"charge.recorded"},
			},
			{
				Name:            "ClaimsFollowUpService",
				Description:     "Tracks outstanding claims, denials, and tasks for follow-up.",
				Operations:      []string{"QueueDenial", "ResolveTask"},
				Inputs:          []string{"ProfessionalAccount"},
				Outputs:         []string{"Task", "Note"},
				RelatedEntities: []string{"ProfessionalAccount"},
				Standards:       []string{"FHIR Task"},
				EventTopics:     []string{"claim.denied", "claim.resolved"},
			},
		},
	},
	"cadence": {
		Entities: []ModuleEntity{
			{
				Name:          "ScheduleTemplate",
				Description:   "Provider schedule template with visit types and time slots.",
				FHIRResources: []string{"Schedule", "Slot"},
				HL7Segments:   []string{"SIU"},
				Roles:         []Role{RoleAdministrator},
				DataSources:   []string{"postgres"},
			},
			{
				Name:          "AppointmentRequest",
				Description:   "Patient appointment request with preferences and reason for visit.",
				FHIRResources: []string{"Appointment", "Communication"},
				HL7Segments:   []string{"SIU", "SCH"},
				Roles:         []Role{RoleClinician, RoleAdministrator},
				DataSources:   []string{"postgres", "fhir"},
			},
		},
		Services: []ModuleService{
			{
				Name:            "SchedulingService",
				Description:     "Books appointments, enforces template rules, and manages waitlists.",
				Operations:      []string{"BookAppointment", "CancelAppointment", "ManageWaitlist"},
				Inputs:          []string{"ScheduleTemplate", "AppointmentRequest"},
				Outputs:         []string{"FHIR Appointment", "Notification"},
				RelatedEntities: []string{"ScheduleTemplate", "AppointmentRequest"},
				Standards:       []string{"FHIR Appointment", "HL7 SIU"},
				EventTopics:     []string{"appointment.booked", "appointment.canceled"},
			},
			{
				Name:            "ResourceOptimizationService",
				Description:     "Optimizes schedules based on capacity, cancellations, and overbooking.",
				Operations:      []string{"PredictOverload", "SuggestSlot"},
				Inputs:          []string{"ScheduleTemplate"},
				Outputs:         []string{"Recommendation"},
				RelatedEntities: []string{"ScheduleTemplate"},
				Standards:       []string{"FHIR Schedule"},
				EventTopics:     []string{"schedule.optimized"},
			},
		},
	},
	"prelude": {
		Entities: []ModuleEntity{
			{
				Name:          "PatientRegistration",
				Description:   "Demographics, identifiers, and guarantor relationships.",
				FHIRResources: []string{"Patient", "RelatedPerson"},
				HL7Segments:   []string{"PID", "GT1"},
				Roles:         []Role{RoleAdministrator},
				DataSources:   []string{"postgres", "fhir"},
			},
			{
				Name:          "EligibilityVerification",
				Description:   "Eligibility response and coverage metadata for registration.",
				FHIRResources: []string{"CoverageEligibilityResponse"},
				HL7Segments:   []string{"270", "271"},
				Roles:         []Role{RoleAdministrator},
				DataSources:   []string{"s3"},
			},
		},
		Services: []ModuleService{
			{
				Name:            "RegistrationService",
				Description:     "Manages registration workflows, merges, and duplicate prevention.",
				Operations:      []string{"RegisterPatient", "MergePatient"},
				Inputs:          []string{"PatientRegistration"},
				Outputs:         []string{"FHIR Patient", "HL7 ADT"},
				RelatedEntities: []string{"PatientRegistration"},
				Standards:       []string{"HL7 ADT", "FHIR Patient"},
				EventTopics:     []string{"patient.registered"},
			},
			{
				Name:            "EligibilityService",
				Description:     "Submits eligibility checks and updates coverage data.",
				Operations:      []string{"RequestEligibility", "UpdateCoverage"},
				Inputs:          []string{"EligibilityVerification"},
				Outputs:         []string{"X12 271", "Notification"},
				RelatedEntities: []string{"EligibilityVerification"},
				Standards:       []string{"X12 270/271", "FHIR Coverage"},
				EventTopics:     []string{"eligibility.response.received"},
			},
		},
	},
	"grand_central": {
		Entities: []ModuleEntity{
			{
				Name:          "PatientMovement",
				Description:   "ADT movement with timestamps, locations, and responsible service.",
				FHIRResources: []string{"Encounter"},
				HL7Segments:   []string{"ADT"},
				Roles:         []Role{RoleAdministrator},
				DataSources:   []string{"postgres", "fhir"},
			},
			{
				Name:          "BedAssignment",
				Description:   "Tracks available beds, isolation status, and readiness.",
				FHIRResources: []string{"Location"},
				HL7Segments:   []string{"PV1"},
				Roles:         []Role{RoleAdministrator},
				DataSources:   []string{"postgres"},
			},
		},
		Services: []ModuleService{
			{
				Name:            "ADTEventService",
				Description:     "Publishes admissions, transfers, and discharges to subscribing systems.",
				Operations:      []string{"PublishAdmission", "PublishTransfer", "PublishDischarge"},
				Inputs:          []string{"PatientMovement"},
				Outputs:         []string{"HL7 ADT", "Event"},
				RelatedEntities: []string{"PatientMovement"},
				Standards:       []string{"HL7 ADT"},
				EventTopics:     []string{"adt.admission", "adt.transfer"},
			},
			{
				Name:            "BedControlService",
				Description:     "Optimizes bed assignments, cleaning workflows, and readiness.",
				Operations:      []string{"AssignBed", "MarkClean"},
				Inputs:          []string{"BedAssignment"},
				Outputs:         []string{"Task", "Notification"},
				RelatedEntities: []string{"BedAssignment"},
				Standards:       []string{"FHIR Task"},
				EventTopics:     []string{"bed.status.updated"},
			},
		},
	},
	"tapestry": {
		Entities: []ModuleEntity{
			{
				Name:          "PayerContract",
				Description:   "Contract terms, benefits, and utilization limits for managed care.",
				FHIRResources: []string{"InsurancePlan"},
				HL7Segments:   []string{},
				Roles:         []Role{RoleAdministrator},
				DataSources:   []string{"postgres"},
			},
			{
				Name:          "UtilizationReviewCase",
				Description:   "Case tracking utilization requests, authorizations, and determinations.",
				FHIRResources: []string{"CoverageEligibilityRequest", "Task"},
				HL7Segments:   []string{"278"},
				Roles:         []Role{RoleAdministrator},
				DataSources:   []string{"postgres"},
			},
		},
		Services: []ModuleService{
			{
				Name:            "ContractManagementService",
				Description:     "Maintains payer contracts, rate schedules, and benefit rules.",
				Operations:      []string{"AddContract", "UpdateRate"},
				Inputs:          []string{"PayerContract"},
				Outputs:         []string{"BenefitRule", "RateSchedule"},
				RelatedEntities: []string{"PayerContract"},
				Standards:       []string{"FHIR InsurancePlan"},
				EventTopics:     []string{"contract.updated"},
			},
			{
				Name:            "UtilizationManagementService",
				Description:     "Coordinates authorization requests, documentation, and decisions.",
				Operations:      []string{"SubmitRequest", "RecordDecision"},
				Inputs:          []string{"UtilizationReviewCase"},
				Outputs:         []string{"X12 278", "Notification"},
				RelatedEntities: []string{"UtilizationReviewCase"},
				Standards:       []string{"X12 278", "FHIR Task"},
				EventTopics:     []string{"utilization.request.submitted"},
			},
		},
	},
	"welcome": {
		Entities: []ModuleEntity{
			{
				Name:          "KioskSession",
				Description:   "Self-service kiosk session state with verification steps.",
				FHIRResources: []string{"AuditEvent"},
				HL7Segments:   []string{},
				Roles:         []Role{RoleAdministrator},
				DataSources:   []string{"redis"},
			},
			{
				Name:          "ArrivalChecklist",
				Description:   "Checklist of forms, payments, and questionnaires completed at check-in.",
				FHIRResources: []string{"QuestionnaireResponse", "PaymentNotice"},
				HL7Segments:   []string{},
				Roles:         []Role{RoleAdministrator},
				DataSources:   []string{"postgres"},
			},
		},
		Services: []ModuleService{
			{
				Name:            "SelfCheckInService",
				Description:     "Guides patients through identity verification, payments, and forms.",
				Operations:      []string{"StartSession", "VerifyIdentity", "CompletePayment"},
				Inputs:          []string{"KioskSession", "ArrivalChecklist"},
				Outputs:         []string{"CheckInConfirmation", "Audit Event"},
				RelatedEntities: []string{"KioskSession", "ArrivalChecklist"},
				Standards:       []string{"FHIR QuestionnaireResponse"},
				EventTopics:     []string{"checkin.completed"},
			},
			{
				Name:            "QueueManagementService",
				Description:     "Updates waiting room queues and notifies staff of arrivals.",
				Operations:      []string{"AnnounceArrival", "CallPatient"},
				Inputs:          []string{"ArrivalChecklist"},
				Outputs:         []string{"Notification", "DisplayUpdate"},
				RelatedEntities: []string{"ArrivalChecklist"},
				Standards:       []string{"FHIR Appointment"},
				EventTopics:     []string{"queue.updated"},
			},
		},
	},
	"referrals": {
		Entities: []ModuleEntity{
			{
				Name:          "ReferralRequest",
				Description:   "Inbound or outbound referral with reason, urgency, and recipient.",
				FHIRResources: []string{"ServiceRequest"},
				HL7Segments:   []string{"REF"},
				Roles:         []Role{RoleClinician},
				DataSources:   []string{"postgres", "fhir"},
			},
			{
				Name:          "ReferralStatus",
				Description:   "Tracks status, appointments, and communication logs.",
				FHIRResources: []string{"Task", "Communication"},
				HL7Segments:   []string{},
				Roles:         []Role{RoleAdministrator},
				DataSources:   []string{"postgres"},
			},
		},
		Services: []ModuleService{
			{
				Name:            "ReferralManagementService",
				Description:     "Coordinates referral intake, triage, and routing to specialists.",
				Operations:      []string{"CreateReferral", "AssignProvider", "CloseReferral"},
				Inputs:          []string{"ReferralRequest", "ReferralStatus"},
				Outputs:         []string{"Notification", "FHIR Task"},
				RelatedEntities: []string{"ReferralRequest", "ReferralStatus"},
				Standards:       []string{"FHIR ServiceRequest"},
				EventTopics:     []string{"referral.created", "referral.closed"},
			},
			{
				Name:            "ReferralCommunicationService",
				Description:     "Maintains updates, attachments, and feedback between organizations.",
				Operations:      []string{"SendUpdate", "AttachDocument"},
				Inputs:          []string{"ReferralStatus"},
				Outputs:         []string{"Communication", "DocumentReference"},
				RelatedEntities: []string{"ReferralStatus"},
				Standards:       []string{"FHIR Communication", "FHIR DocumentReference"},
				EventTopics:     []string{"referral.update.sent"},
			},
		},
	},
	"bridges": {
		Entities: []ModuleEntity{
			{
				Name:          "HL7Endpoint",
				Description:   "Represents configured HL7 interface endpoints and connection state.",
				FHIRResources: []string{},
				HL7Segments:   []string{"MSH"},
				Roles:         []Role{RoleAdministrator},
				DataSources:   []string{"postgres"},
			},
			{
				Name:          "MessageRoute",
				Description:   "Routing rules, transformations, and retry policies for HL7 messages.",
				FHIRResources: []string{},
				HL7Segments:   []string{"MSH"},
				Roles:         []Role{RoleAdministrator},
				DataSources:   []string{"postgres"},
			},
		},
		Services: []ModuleService{
			{
				Name:            "InterfaceEngineService",
				Description:     "Processes HL7 messages, applies transformations, and delivers to targets.",
				Operations:      []string{"ReceiveMessage", "Transform", "Deliver"},
				Inputs:          []string{"HL7Endpoint", "MessageRoute"},
				Outputs:         []string{"HL7 Message", "Error"},
				RelatedEntities: []string{"HL7Endpoint", "MessageRoute"},
				Standards:       []string{"HL7 v2"},
				EventTopics:     []string{"hl7.message.delivered", "hl7.message.failed"},
			},
			{
				Name:            "MonitoringService",
				Description:     "Tracks interface uptime, queue depths, and alerts on failures.",
				Operations:      []string{"RecordMetric", "RaiseAlert"},
				Inputs:          []string{"MessageRoute"},
				Outputs:         []string{"Metric", "Alert"},
				RelatedEntities: []string{"MessageRoute"},
				Standards:       []string{"HL7 v2"},
				EventTopics:     []string{"hl7.alert.raised"},
			},
		},
	},
	"fhir_platform": {
		Entities: []ModuleEntity{
			{
				Name:          "FHIREndpoint",
				Description:   "FHIR server connection details, capabilities, and versions.",
				FHIRResources: []string{"CapabilityStatement"},
				HL7Segments:   []string{},
				Roles:         []Role{RoleAdministrator},
				DataSources:   []string{"postgres"},
			},
			{
				Name:          "BulkExportJob",
				Description:   "Bulk data export task with filters, status, and artifact references.",
				FHIRResources: []string{"Binary"},
				HL7Segments:   []string{},
				Roles:         []Role{RoleDataSteward},
				DataSources:   []string{"s3"},
			},
		},
		Services: []ModuleService{
			{
				Name:            "FHIRGatewayService",
				Description:     "Proxies FHIR requests, enforces auth, and applies request transformations.",
				Operations:      []string{"ProxyRequest", "ValidateResource"},
				Inputs:          []string{"FHIREndpoint"},
				Outputs:         []string{"FHIR Response", "Audit Event"},
				RelatedEntities: []string{"FHIREndpoint"},
				Standards:       []string{"FHIR R4", "SMART on FHIR"},
				EventTopics:     []string{"fhir.request.completed"},
			},
			{
				Name:            "BulkExportService",
				Description:     "Schedules and manages bulk data exports for analytics consumers.",
				Operations:      []string{"StartExport", "CheckStatus"},
				Inputs:          []string{"BulkExportJob"},
				Outputs:         []string{"ExportManifest"},
				RelatedEntities: []string{"BulkExportJob"},
				Standards:       []string{"FHIR Bulk Data"},
				EventTopics:     []string{"fhir.bulk_export.finished"},
			},
		},
	},
	"chronicles": {
		Entities: []ModuleEntity{
			{
				Name:          "OperationalRecord",
				Description:   "Core operational record with versioned changes and replication metadata.",
				FHIRResources: []string{},
				HL7Segments:   []string{},
				Roles:         []Role{RoleDataSteward},
				DataSources:   []string{"chronicles"},
			},
			{
				Name:          "ReplicaFeed",
				Description:   "Change feed for reporting databases and downstream services.",
				FHIRResources: []string{},
				HL7Segments:   []string{},
				Roles:         []Role{RoleAdministrator},
				DataSources:   []string{"chronicles"},
			},
		},
		Services: []ModuleService{
			{
				Name:            "OperationalDataService",
				Description:     "Provides transactional APIs for core operational records.",
				Operations:      []string{"ReadRecord", "WriteRecord"},
				Inputs:          []string{"OperationalRecord"},
				Outputs:         []string{"Record", "ReplicationEvent"},
				RelatedEntities: []string{"OperationalRecord"},
				Standards:       []string{"Proprietary"},
				EventTopics:     []string{"chronicles.change"},
			},
			{
				Name:            "ReplicationService",
				Description:     "Streams change data capture feeds to analytics and integration platforms.",
				Operations:      []string{"PublishChange", "Acknowledge"},
				Inputs:          []string{"ReplicaFeed"},
				Outputs:         []string{"CDC Event"},
				RelatedEntities: []string{"ReplicaFeed"},
				Standards:       []string{"FHIR Subscription"},
				EventTopics:     []string{"chronicles.replication.sent"},
			},
		},
	},
	"interfaces": {
		Entities: []ModuleEntity{
			{
				Name:          "ExternalSystem",
				Description:   "External application metadata, credentials, and interface specs.",
				FHIRResources: []string{},
				HL7Segments:   []string{},
				Roles:         []Role{RoleAdministrator},
				DataSources:   []string{"postgres"},
			},
			{
				Name:          "IntegrationContract",
				Description:   "Contract of messages, fields, and schedules for an interface.",
				FHIRResources: []string{},
				HL7Segments:   []string{},
				Roles:         []Role{RoleAdministrator},
				DataSources:   []string{"postgres"},
			},
		},
		Services: []ModuleService{
			{
				Name:            "IntegrationManagementService",
				Description:     "Onboards new integrations, manages credentials, and documents contracts.",
				Operations:      []string{"RegisterSystem", "PublishContract"},
				Inputs:          []string{"ExternalSystem", "IntegrationContract"},
				Outputs:         []string{"Credential", "Contract"},
				RelatedEntities: []string{"ExternalSystem", "IntegrationContract"},
				Standards:       []string{"HL7 v2", "FHIR"},
				EventTopics:     []string{"integration.contract.published"},
			},
			{
				Name:            "IntegrationTestingService",
				Description:     "Provides sandbox validation, message replay, and certification workflows.",
				Operations:      []string{"QueueTest", "ValidateMessage"},
				Inputs:          []string{"IntegrationContract"},
				Outputs:         []string{"TestResult", "Report"},
				RelatedEntities: []string{"IntegrationContract"},
				Standards:       []string{"HL7 v2", "FHIR"},
				EventTopics:     []string{"integration.test.completed"},
			},
		},
	},
	"epic_rover": {
		Entities: []ModuleEntity{
			{
				Name:          "MobileDevice",
				Description:   "Managed mobile device with assigned clinician and security posture.",
				FHIRResources: []string{"Device"},
				HL7Segments:   []string{},
				Roles:         []Role{RoleClinician, RoleAdministrator},
				DataSources:   []string{"inventory"},
			},
			{
				Name:          "BedsideTask",
				Description:   "Task queue for bedside clinicians including scans and vitals.",
				FHIRResources: []string{"Task", "Observation"},
				HL7Segments:   []string{"BAR"},
				Roles:         []Role{RoleClinician},
				DataSources:   []string{"fhir"},
			},
		},
		Services: []ModuleService{
			{
				Name:            "MobileWorkflowService",
				Description:     "Delivers patient context, tasks, and scanning workflows to mobile devices.",
				Operations:      []string{"SyncAssignments", "RecordBarcode", "CaptureVital"},
				Inputs:          []string{"MobileDevice", "BedsideTask"},
				Outputs:         []string{"FHIR Observation", "Audit Event"},
				RelatedEntities: []string{"BedsideTask"},
				Standards:       []string{"FHIR Task", "FHIR Observation"},
				EventTopics:     []string{"mobility.task.completed"},
			},
			{
				Name:            "DeviceManagementService",
				Description:     "Handles provisioning, remote wipe, and compliance monitoring for devices.",
				Operations:      []string{"ProvisionDevice", "EnforcePolicy"},
				Inputs:          []string{"MobileDevice"},
				Outputs:         []string{"ComplianceReport", "Notification"},
				RelatedEntities: []string{"MobileDevice"},
				Standards:       []string{"NIST 800-53"},
				EventTopics:     []string{"mobility.device.updated"},
			},
		},
	},
	"canto": {
		Entities: []ModuleEntity{
			{
				Name:          "TabletSession",
				Description:   "Provider iPad session with context switching and offline data.",
				FHIRResources: []string{"Bundle"},
				HL7Segments:   []string{},
				Roles:         []Role{RoleClinician},
				DataSources:   []string{"cache"},
			},
			{
				Name:          "RoundingList",
				Description:   "Personalized rounding list with key clinical metrics.",
				FHIRResources: []string{"List", "Observation"},
				HL7Segments:   []string{},
				Roles:         []Role{RoleClinician},
				DataSources:   []string{"fhir"},
			},
		},
		Services: []ModuleService{
			{
				Name:            "RoundingExperienceService",
				Description:     "Packages patient context, notes, and offline sync for physicians on rounds.",
				Operations:      []string{"SyncPatients", "AnnotateNote"},
				Inputs:          []string{"TabletSession", "RoundingList"},
				Outputs:         []string{"NoteDraft", "SyncEvent"},
				RelatedEntities: []string{"RoundingList"},
				Standards:       []string{"FHIR Bundle"},
				EventTopics:     []string{"rounding.sync.completed"},
			},
			{
				Name:            "SignatureCaptureService",
				Description:     "Captures physician signatures for orders and consents on tablet.",
				Operations:      []string{"SignOrder", "SubmitSignature"},
				Inputs:          []string{"TabletSession"},
				Outputs:         []string{"SignedDocument"},
				RelatedEntities: []string{"TabletSession"},
				Standards:       []string{"FHIR DocumentReference"},
				EventTopics:     []string{"signature.completed"},
			},
		},
	},
	"haiku": {
		Entities: []ModuleEntity{
			{
				Name:          "MobileSession",
				Description:   "Phone-based session with push tokens and role-based scope.",
				FHIRResources: []string{"AuditEvent"},
				HL7Segments:   []string{},
				Roles:         []Role{RoleClinician},
				DataSources:   []string{"redis"},
			},
			{
				Name:          "QuickAction",
				Description:   "Shortcut actions like messaging, refills, or chart lookup.",
				FHIRResources: []string{"Communication", "MedicationRequest"},
				HL7Segments:   []string{},
				Roles:         []Role{RoleClinician},
				DataSources:   []string{"fhir"},
			},
		},
		Services: []ModuleService{
			{
				Name:            "MobileNotificationService",
				Description:     "Delivers push notifications with deep links into clinician workflows.",
				Operations:      []string{"RegisterDevice", "SendNotification"},
				Inputs:          []string{"MobileSession"},
				Outputs:         []string{"PushNotification"},
				RelatedEntities: []string{"MobileSession"},
				Standards:       []string{"APNS", "FHIR Communication"},
				EventTopics:     []string{"mobility.notification.sent"},
			},
			{
				Name:            "QuickActionService",
				Description:     "Executes rapid clinical actions such as refill approvals or message replies.",
				Operations:      []string{"ApproveRefill", "ReplyMessage"},
				Inputs:          []string{"QuickAction"},
				Outputs:         []string{"FHIR Communication", "FHIR MedicationRequest"},
				RelatedEntities: []string{"QuickAction"},
				Standards:       []string{"FHIR"},
				EventTopics:     []string{"mobility.quick_action.completed"},
			},
		},
	},
	"home_health": {
		Entities: []ModuleEntity{
			{
				Name:          "HomeVisit",
				Description:   "Scheduled home health visit with care plan objectives.",
				FHIRResources: []string{"CarePlan", "Appointment"},
				HL7Segments:   []string{},
				Roles:         []Role{RoleClinician},
				DataSources:   []string{"fhir"},
			},
			{
				Name:          "SupplyRequest",
				Description:   "Durable medical equipment and supply tracking for home patients.",
				FHIRResources: []string{"SupplyRequest"},
				HL7Segments:   []string{},
				Roles:         []Role{RoleClinician, RoleAdministrator},
				DataSources:   []string{"postgres"},
			},
		},
		Services: []ModuleService{
			{
				Name:            "HomeCareSchedulingService",
				Description:     "Coordinates clinician routes, visit documentation, and telehealth check-ins.",
				Operations:      []string{"PlanRoute", "CompleteVisit"},
				Inputs:          []string{"HomeVisit"},
				Outputs:         []string{"VisitNote", "Observation"},
				RelatedEntities: []string{"HomeVisit"},
				Standards:       []string{"FHIR CarePlan", "FHIR Observation"},
				EventTopics:     []string{"homehealth.visit.completed"},
			},
			{
				Name:            "SupplyLogisticsService",
				Description:     "Manages ordering, delivery, and replenishment of home health supplies.",
				Operations:      []string{"OrderSupply", "ConfirmDelivery"},
				Inputs:          []string{"SupplyRequest"},
				Outputs:         []string{"Shipment", "Notification"},
				RelatedEntities: []string{"SupplyRequest"},
				Standards:       []string{"FHIR SupplyRequest"},
				EventTopics:     []string{"homehealth.supply.fulfilled"},
			},
		},
	},
	"rehab": {
		Entities: []ModuleEntity{
			{
				Name:          "TherapyPlan",
				Description:   "Therapy plan with goals, visit cadence, and outcome measures.",
				FHIRResources: []string{"CarePlan", "Goal"},
				HL7Segments:   []string{},
				Roles:         []Role{RoleClinician},
				DataSources:   []string{"fhir"},
			},
			{
				Name:          "SessionOutcome",
				Description:   "Measures recorded during rehab sessions including functional scores.",
				FHIRResources: []string{"Observation"},
				HL7Segments:   []string{},
				Roles:         []Role{RoleClinician},
				DataSources:   []string{"fhir"},
			},
		},
		Services: []ModuleService{
			{
				Name:            "TherapySchedulingService",
				Description:     "Schedules therapy sessions, coordinates therapists, and manages documentation.",
				Operations:      []string{"ScheduleSession", "DocumentSession"},
				Inputs:          []string{"TherapyPlan"},
				Outputs:         []string{"ProgressNote", "Observation"},
				RelatedEntities: []string{"TherapyPlan", "SessionOutcome"},
				Standards:       []string{"FHIR CarePlan", "FHIR Observation"},
				EventTopics:     []string{"rehab.session.completed"},
			},
			{
				Name:            "OutcomeTrackingService",
				Description:     "Tracks functional outcomes, goal attainment, and quality reporting.",
				Operations:      []string{"RecordOutcome", "GenerateReport"},
				Inputs:          []string{"SessionOutcome"},
				Outputs:         []string{"OutcomeReport", "FHIR Observation"},
				RelatedEntities: []string{"SessionOutcome"},
				Standards:       []string{"FHIR Observation"},
				EventTopics:     []string{"rehab.outcome.updated"},
			},
		},
	},
	"research": {
		Entities: []ModuleEntity{
			{
				Name:          "StudyProtocol",
				Description:   "Clinical trial protocol with arms, eligibility, and schedule of events.",
				FHIRResources: []string{"ResearchStudy", "PlanDefinition"},
				HL7Segments:   []string{},
				Roles:         []Role{RoleResearcher, RoleDataSteward},
				DataSources:   []string{"postgres", "fhir"},
			},
			{
				Name:          "ParticipantRecord",
				Description:   "Tracks consent, randomization, and visit completions for participants.",
				FHIRResources: []string{"ResearchSubject", "Consent"},
				HL7Segments:   []string{},
				Roles:         []Role{RoleResearcher},
				DataSources:   []string{"fhir"},
			},
		},
		Services: []ModuleService{
			{
				Name:            "StudyManagementService",
				Description:     "Handles protocol lifecycle, site management, and IRB coordination.",
				Operations:      []string{"ActivateProtocol", "AmendProtocol"},
				Inputs:          []string{"StudyProtocol"},
				Outputs:         []string{"ProtocolVersion", "Notification"},
				RelatedEntities: []string{"StudyProtocol"},
				Standards:       []string{"FHIR ResearchStudy"},
				EventTopics:     []string{"research.protocol.updated"},
			},
			{
				Name:            "ParticipantLifecycleService",
				Description:     "Manages screening, enrollment, and withdrawal of study participants.",
				Operations:      []string{"ScreenParticipant", "EnrollParticipant", "WithdrawParticipant"},
				Inputs:          []string{"ParticipantRecord"},
				Outputs:         []string{"FHIR ResearchSubject", "Audit Event"},
				RelatedEntities: []string{"ParticipantRecord"},
				Standards:       []string{"FHIR ResearchSubject"},
				EventTopics:     []string{"research.participant.status"},
			},
		},
	},
	"hyperspace": {
		Entities: []ModuleEntity{
			{
				Name:          "WorkspaceLayout",
				Description:   "Configurable clinician workspace layout and personalization settings.",
				FHIRResources: []string{},
				HL7Segments:   []string{},
				Roles:         []Role{RoleClinician, RoleAdministrator},
				DataSources:   []string{"postgres"},
			},
			{
				Name:          "ContextSession",
				Description:   "Session context state for launching modules with shared patient context.",
				FHIRResources: []string{"AuditEvent"},
				HL7Segments:   []string{},
				Roles:         []Role{RoleClinician},
				DataSources:   []string{"redis"},
			},
		},
		Services: []ModuleService{
			{
				Name:            "NavigationShellService",
				Description:     "Provides launchpad, context switching, and activity logging across modules.",
				Operations:      []string{"LaunchModule", "SwitchContext"},
				Inputs:          []string{"ContextSession"},
				Outputs:         []string{"ActivityLog"},
				RelatedEntities: []string{"ContextSession"},
				Standards:       []string{"FHIR AuditEvent"},
				EventTopics:     []string{"hyperspace.module.launched"},
			},
			{
				Name:            "PersonalizationService",
				Description:     "Manages user preferences, layouts, and workspace shortcuts.",
				Operations:      []string{"SaveLayout", "AssignShortcut"},
				Inputs:          []string{"WorkspaceLayout"},
				Outputs:         []string{"PreferenceSet"},
				RelatedEntities: []string{"WorkspaceLayout"},
				Standards:       []string{"FHIR Parameters"},
				EventTopics:     []string{"hyperspace.preferences.updated"},
			},
		},
	},
}

var defaultModuleBlueprints = func() ModuleBlueprintCatalog {
	catalog := make(ModuleBlueprintCatalog, len(defaultModuleCatalog))
	for category, modules := range defaultModuleCatalog {
		blueprints := make([]ModuleBlueprint, 0, len(modules))
		for _, module := range modules {
			seed, ok := moduleBlueprintSeed[module.Key]
			if !ok {
				continue
			}
			blueprint := ModuleBlueprint{
				Category: category,
				Module:   module,
				Entities: make([]ModuleEntity, len(seed.Entities)),
				Services: make([]ModuleService, len(seed.Services)),
			}
			for i, entity := range seed.Entities {
				blueprint.Entities[i] = entity
			}
			for i, svc := range seed.Services {
				blueprint.Services[i] = svc
			}
			blueprints = append(blueprints, blueprint)
		}
		catalog[category] = blueprints
	}
	return catalog
}()
