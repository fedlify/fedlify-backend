package domain

import "slices"

// ModuleCategory represents a high-level grouping of Epic-style modules that map to
// Fedlify microservice capabilities.
type ModuleCategory string

const (
	// ModuleCategoryClinical captures inpatient, ambulatory, and specialty care workflows.
	ModuleCategoryClinical ModuleCategory = "clinical"
	// ModuleCategoryEngagement covers patient-facing access and collaboration experiences.
	ModuleCategoryEngagement ModuleCategory = "engagement"
	// ModuleCategoryAnalytics focuses on reporting, insights, and population health.
	ModuleCategoryAnalytics ModuleCategory = "analytics"
	// ModuleCategoryRevenue represents revenue cycle, scheduling, and administrative flows.
	ModuleCategoryRevenue ModuleCategory = "revenue"
	// ModuleCategoryInteroperability includes exchange engines and data platform adapters.
	ModuleCategoryInteroperability ModuleCategory = "interoperability"
	// ModuleCategoryMobility captures specialty tooling and mobile clinician workflows.
	ModuleCategoryMobility ModuleCategory = "mobility"
)

// Module describes an Epic-style capability area and how it maps into the Fedlify platform.
type Module struct {
	Key             string
	Name            string
	Summary         string
	Capabilities    []string
	FedlifyServices []string
	EpicReferences  []string
}

// ModuleCatalog groups modules by their functional category.
type ModuleCatalog map[ModuleCategory][]Module

var defaultModuleCatalog = ModuleCatalog{
	ModuleCategoryClinical: {
		{
			Key:             "epiccare_ambulatory",
			Name:            "EpicCare Ambulatory",
			Summary:         "Outpatient documentation, orders, and decision support for clinic teams.",
			Capabilities:    []string{"encounter documentation", "orders", "care plans", "decision support"},
			FedlifyServices: []string{"ehr", "project", "analytics"},
			EpicReferences:  []string{"EpicCare Ambulatory"},
		},
		{
			Key:             "epiccare_inpatient",
			Name:            "EpicCare Inpatient",
			Summary:         "Inpatient rounds, multidisciplinary care coordination, and order management.",
			Capabilities:    []string{"inpatient charting", "care team coordination", "order sets"},
			FedlifyServices: []string{"ehr", "project", "notifications"},
			EpicReferences:  []string{"EpicCare Inpatient"},
		},
		{
			Key:             "stork",
			Name:            "Stork",
			Summary:         "Labor, delivery, and obstetrics workflows with fetal monitoring integration.",
			Capabilities:    []string{"obstetrics", "labor & delivery tracking", "newborn admission"},
			FedlifyServices: []string{"ehr", "analytics"},
			EpicReferences:  []string{"Stork"},
		},
		{
			Key:             "beacon",
			Name:            "Beacon",
			Summary:         "Oncology protocols, infusion scheduling, and regimen management.",
			Capabilities:    []string{"chemotherapy plans", "infusion workflows", "toxicity monitoring"},
			FedlifyServices: []string{"ehr", "analytics", "nvflare"},
			EpicReferences:  []string{"Beacon"},
		},
		{
			Key:             "cupid",
			Name:            "Cupid",
			Summary:         "Cardiology imaging, structured results, and cath lab coordination.",
			Capabilities:    []string{"cardiology imaging", "structured reporting", "cath lab workflow"},
			FedlifyServices: []string{"ehr", "interoperability"},
			EpicReferences:  []string{"Cupid"},
		},
		{
			Key:             "optime_anesthesia",
			Name:            "Optime & Anesthesia",
			Summary:         "Perioperative scheduling, intra-op documentation, and anesthesia records.",
			Capabilities:    []string{"surgical scheduling", "intraoperative charting", "anesthesia records"},
			FedlifyServices: []string{"ehr", "project", "analytics"},
			EpicReferences:  []string{"Optime", "Anesthesia"},
		},
		{
			Key:             "radiant",
			Name:            "Radiant",
			Summary:         "Radiology ordering, modality worklists, and image result distribution.",
			Capabilities:    []string{"imaging orders", "protocol management", "results distribution"},
			FedlifyServices: []string{"ehr", "interoperability"},
			EpicReferences:  []string{"Radiant"},
		},
		{
			Key:             "willow",
			Name:            "Willow",
			Summary:         "Inpatient and outpatient pharmacy workflows, dispensing, and inventory.",
			Capabilities:    []string{"medication management", "dispensing", "inventory"},
			FedlifyServices: []string{"ehr", "analytics"},
			EpicReferences:  []string{"Willow"},
		},
		{
			Key:             "bugsy",
			Name:            "Bugsy",
			Summary:         "Infection prevention, surveillance, and reporting support.",
			Capabilities:    []string{"infection surveillance", "case tracking", "reporting"},
			FedlifyServices: []string{"ehr", "analytics", "notifications"},
			EpicReferences:  []string{"Bugsy"},
		},
		{
			Key:             "phoenix",
			Name:            "Phoenix",
			Summary:         "Solid organ transplant tracking, waitlist, and recipient management.",
			Capabilities:    []string{"transplant coordination", "waitlist management", "regulatory reporting"},
			FedlifyServices: []string{"ehr", "analytics", "project"},
			EpicReferences:  []string{"Phoenix"},
		},
	},
	ModuleCategoryEngagement: {
		{
			Key:             "mychart",
			Name:            "MyChart",
			Summary:         "Consumer portal for messaging, appointments, and record review.",
			Capabilities:    []string{"secure messaging", "appointment scheduling", "result viewing"},
			FedlifyServices: []string{"gateway", "auth", "chat"},
			EpicReferences:  []string{"MyChart"},
		},
		{
			Key:             "mychart_bedside",
			Name:            "MyChart Bedside",
			Summary:         "Inpatient bedside tablet experience for education and service requests.",
			Capabilities:    []string{"education", "room service requests", "care team visibility"},
			FedlifyServices: []string{"chat", "notifications"},
			EpicReferences:  []string{"MyChart Bedside"},
		},
		{
			Key:             "care_everywhere",
			Name:            "Care Everywhere",
			Summary:         "Cross-organization health information exchange and record retrieval.",
			Capabilities:    []string{"external record exchange", "document reconciliation", "consent management"},
			FedlifyServices: []string{"interoperability", "ehr"},
			EpicReferences:  []string{"Care Everywhere"},
		},
	},
	ModuleCategoryAnalytics: {
		{
			Key:             "cogito",
			Name:            "Cogito",
			Summary:         "Enterprise analytics warehouse and governed data mart publishing.",
			Capabilities:    []string{"data pipelines", "governed marts", "quality dashboards"},
			FedlifyServices: []string{"analytics", "nvflare", "ehr"},
			EpicReferences:  []string{"Cogito"},
		},
		{
			Key:             "slicer_dicer",
			Name:            "SlicerDicer",
			Summary:         "Self-service cohort exploration and clinical research analytics.",
			Capabilities:    []string{"cohort discovery", "population filtering", "export"},
			FedlifyServices: []string{"analytics", "project"},
			EpicReferences:  []string{"SlicerDicer"},
		},
		{
			Key:             "healthy_planet",
			Name:            "Healthy Planet",
			Summary:         "Population health management, registries, and care gap tracking.",
			Capabilities:    []string{"population registries", "care gap analytics", "risk stratification"},
			FedlifyServices: []string{"analytics", "notifications", "project"},
			EpicReferences:  []string{"Healthy Planet"},
		},
	},
	ModuleCategoryRevenue: {
		{
			Key:             "resolute_hb",
			Name:            "Resolute Hospital Billing",
			Summary:         "Inpatient revenue cycle, coverage management, and claims processing.",
			Capabilities:    []string{"claims", "coverage", "denials"},
			FedlifyServices: []string{"revenue", "project"},
			EpicReferences:  []string{"Resolute Hospital Billing"},
		},
		{
			Key:             "resolute_pb",
			Name:            "Resolute Professional Billing",
			Summary:         "Outpatient and professional billing workflows across care sites.",
			Capabilities:    []string{"charge capture", "claims", "remittances"},
			FedlifyServices: []string{"revenue", "project"},
			EpicReferences:  []string{"Resolute Professional Billing"},
		},
		{
			Key:             "cadence",
			Name:            "Cadence",
			Summary:         "Enterprise scheduling, templates, and resource optimization.",
			Capabilities:    []string{"scheduling", "templates", "resource management"},
			FedlifyServices: []string{"project", "gateway"},
			EpicReferences:  []string{"Cadence"},
		},
		{
			Key:             "prelude",
			Name:            "Prelude",
			Summary:         "Registration, demographics, and identity management for patients.",
			Capabilities:    []string{"registration", "identity management", "eligibility"},
			FedlifyServices: []string{"auth", "ehr", "project"},
			EpicReferences:  []string{"Prelude"},
		},
		{
			Key:             "grand_central",
			Name:            "Grand Central",
			Summary:         "Admission, discharge, and transfer orchestration for inpatient facilities.",
			Capabilities:    []string{"admissions", "bed management", "transfers"},
			FedlifyServices: []string{"ehr", "project", "notifications"},
			EpicReferences:  []string{"Grand Central"},
		},
		{
			Key:             "tapestry",
			Name:            "Tapestry",
			Summary:         "Managed care administration, benefits, and utilization review.",
			Capabilities:    []string{"benefits", "utilization review", "payer integration"},
			FedlifyServices: []string{"revenue", "analytics"},
			EpicReferences:  []string{"Tapestry"},
		},
		{
			Key:             "welcome",
			Name:            "Welcome",
			Summary:         "Self-service kiosks and lobby check-in flows for patients.",
			Capabilities:    []string{"self check-in", "signature capture", "queue management"},
			FedlifyServices: []string{"gateway", "auth", "project"},
			EpicReferences:  []string{"Welcome"},
		},
		{
			Key:             "referrals",
			Name:            "Referrals",
			Summary:         "Inbound and outbound referral coordination with status tracking.",
			Capabilities:    []string{"referral tracking", "status notifications", "provider directory"},
			FedlifyServices: []string{"project", "notifications", "ehr"},
			EpicReferences:  []string{"Referrals"},
		},
	},
	ModuleCategoryInteroperability: {
		{
			Key:             "bridges",
			Name:            "Bridges",
			Summary:         "HL7 interface engine for hospital system connectivity.",
			Capabilities:    []string{"hl7 routing", "message transformations", "monitoring"},
			FedlifyServices: []string{"interoperability", "ehr"},
			EpicReferences:  []string{"Bridges"},
		},
		{
			Key:             "fhir_platform",
			Name:            "FHIR & HL7 APIs",
			Summary:         "Standards-based APIs for RESTful and messaging integrations.",
			Capabilities:    []string{"fhir rest", "hl7 v2", "bulk export"},
			FedlifyServices: []string{"interoperability", "gateway"},
			EpicReferences:  []string{"FHIR", "HL7"},
		},
		{
			Key:             "chronicles",
			Name:            "Chronicles",
			Summary:         "Operational database platform powering clinical transactions.",
			Capabilities:    []string{"operational data store", "replication", "data services"},
			FedlifyServices: []string{"ehr", "analytics"},
			EpicReferences:  []string{"Chronicles"},
		},
		{
			Key:             "interfaces",
			Name:            "Interfaces",
			Summary:         "Connectors for lab systems, PACS, LIS/RIS, and 3rd party applications.",
			Capabilities:    []string{"lab integration", "pacs", "3rd party connectivity"},
			FedlifyServices: []string{"interoperability", "ehr"},
			EpicReferences:  []string{"Interfaces"},
		},
	},
	ModuleCategoryMobility: {
		{
			Key:             "epic_rover",
			Name:            "Epic Rover",
			Summary:         "Mobile workflows for bedside clinicians with barcode scanning.",
			Capabilities:    []string{"point-of-care documentation", "barcode medication administration"},
			FedlifyServices: []string{"mobility", "ehr", "notifications"},
			EpicReferences:  []string{"Epic Rover"},
		},
		{
			Key:             "canto",
			Name:            "Canto",
			Summary:         "iPad experience for physicians rounding and reviewing charts.",
			Capabilities:    []string{"rounding", "chart review", "signatures"},
			FedlifyServices: []string{"mobility", "ehr"},
			EpicReferences:  []string{"Canto"},
		},
		{
			Key:             "haiku",
			Name:            "Haiku",
			Summary:         "Mobile phone workflows for messaging and quick chart lookups.",
			Capabilities:    []string{"secure messaging", "clinical inbox", "chart lookup"},
			FedlifyServices: []string{"mobility", "chat", "notifications"},
			EpicReferences:  []string{"Haiku"},
		},
		{
			Key:             "home_health",
			Name:            "Home Health",
			Summary:         "Home care visit documentation, scheduling, and supply tracking.",
			Capabilities:    []string{"home visit documentation", "scheduling", "supply management"},
			FedlifyServices: []string{"mobility", "project", "analytics"},
			EpicReferences:  []string{"Home Health"},
		},
		{
			Key:             "rehab",
			Name:            "EpicCare Rehab",
			Summary:         "Physical, occupational, and speech therapy scheduling and notes.",
			Capabilities:    []string{"therapy scheduling", "documentation", "outcome tracking"},
			FedlifyServices: []string{"mobility", "project"},
			EpicReferences:  []string{"EpicCare Rehab"},
		},
		{
			Key:             "research",
			Name:            "Research",
			Summary:         "Clinical trial management and participant tracking.",
			Capabilities:    []string{"study management", "participant tracking", "regulatory docs"},
			FedlifyServices: []string{"analytics", "project", "ehr"},
			EpicReferences:  []string{"Research"},
		},
		{
			Key:             "hyperspace",
			Name:            "Hyperspace",
			Summary:         "Core desktop environment unifying modules and clinician workflows.",
			Capabilities:    []string{"navigation shell", "personalization", "context management"},
			FedlifyServices: []string{"gateway", "mobility", "ehr"},
			EpicReferences:  []string{"Hyperspace"},
		},
	},
}

// DefaultModuleCatalog returns a deep copy of the seeded module catalog so callers can
// safely manipulate the resulting structure without affecting other consumers.
func DefaultModuleCatalog() ModuleCatalog {
	return defaultModuleCatalog.Clone()
}

// Clone creates a deep copy of the module catalog.
func (c ModuleCatalog) Clone() ModuleCatalog {
	cloned := make(ModuleCatalog, len(c))
	for category, modules := range c {
		if len(modules) == 0 {
			cloned[category] = nil
			continue
		}
		copySlice := make([]Module, len(modules))
		for i, module := range modules {
			module.Capabilities = slices.Clone(module.Capabilities)
			module.FedlifyServices = slices.Clone(module.FedlifyServices)
			module.EpicReferences = slices.Clone(module.EpicReferences)
			copySlice[i] = module
		}
		cloned[category] = copySlice
	}
	return cloned
}
