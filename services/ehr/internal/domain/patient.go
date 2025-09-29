package domain

import "time"

// Role describes the responsibility a peer can have when interacting with EHR data.
type Role string

const (
        RoleClinician    Role = "clinician"
        RoleResearcher   Role = "researcher"
        RoleDataSteward  Role = "data_steward"
        RoleAdministrator Role = "administrator"
)

// HumanName is a simplified representation of a FHIR HumanName.
type HumanName struct {
        Use    string
        Family string
        Given  []string
}

// ContactPoint models a telecom contact per the FHIR spec.
type ContactPoint struct {
        System string
        Value  string
        Use    string
}

// Address models a patient or practitioner address.
type Address struct {
        Line       []string
        City       string
        State      string
        PostalCode string
        Country    string
}

// Patient captures the core demographic information necessary for FHIR workflows.
type Patient struct {
        ID           string
        Identifier   string
        Active       bool
        Names        []HumanName
        Telecom      []ContactPoint
        Gender       string
        BirthDate    time.Time
        Deceased     *time.Time
        Addresses    []Address
        ManagingOrg  string
        CreatedAt    time.Time
        UpdatedAt    time.Time
        AssignedRole Role
}

// Practitioner represents the professional caring for a patient.
type Practitioner struct {
        ID        string
        Names     []HumanName
        Telecom   []ContactPoint
        Role      Role
        Active    bool
        CreatedAt time.Time
}

// Encounter models a patient encounter in the health system.
type Encounter struct {
        ID           string
        PatientID    string
        Practitioner string
        Status       string
        Class        string
        Reason       string
        Start        time.Time
        End          *time.Time
}
