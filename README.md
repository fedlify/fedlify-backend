# Fedlify Microservices Starter

Fedlify Microservices Starter is a production-ready Go monorepo template that bootstraps a federated learning collaboration platform with NVFlare orchestration, granular authorization, observability, and healthcare integrations.

## Features

- **Service Mesh Friendly:** Envoy gateway provides gRPC and REST (via grpc-gateway) fan-out to backend services with rate limiting and tracing propagation.
- **Modern Go 1.22+:** Clean architecture layering (domain → usecase → adapter → infra) with dependency injection friendly constructors.
- **Security:** Google OAuth 2.0 sign-in, JWT access & refresh tokens, role-aware middleware, TLS-terminating gateway, and S3 presigned upload stubs.
- **Observability:** OpenTelemetry tracing/metrics/logging, Prometheus scraping, structured slog logs, and correlation-aware interceptors.
- **Data:** PostgreSQL primary storage, Redis for presence/events, MongoDB-ready chat storage, MinIO/S3 object storage.
- **Async & Collaboration:** Redis-backed chat/presence with WebSocket & gRPC streams, NVFlare artifact generation pipeline, notifications/audit stubs.
- **Healthcare-ready:** HL7 v2 (MLLP) and FHIR R4 interfaces through an `ehr` module with mock adapters.
- **CI/CD:** Makefile targets, docker-compose developer stack, Helm charts per service, lint/test/build pipelines.

## Repository Layout

```
.
├── configs/
│   └── dev/
├── deploy/
│   ├── docker/
│   ├── envoy/
│   └── helm/
├── gen/
│   └── go/
├── internal/
│   └── pkg/
├── proto/
├── services/
│   ├── auth/
│   ├── chat/
│   ├── ehr/
│   ├── gateway/
│   ├── nvflare-orchestrator/
│   ├── project/
│   ├── user/
│   ├── audit/
│   └── notifications/
└── Makefile
```

## Getting Started

1. Install Go 1.22+, Docker, and docker-compose.
2. Copy `configs/dev/.env.example` to `.env` and adjust credentials.
3. Launch the stack:

```bash
make deps
make proto
make up
```

4. Access Envoy on `http://localhost:8080`, Grafana on `http://localhost:3000`, and MinIO on `http://localhost:9000`.

## Architecture Overview

```mermaid
graph LR
  subgraph Gateway
    Envoy
  end
  subgraph Core Services
    Auth
    User
    Project
    Chat
    NVFlare
    EHR
    Audit
    Notifications
  end
  Envoy -->|gRPC/REST| Auth
  Envoy -->|gRPC/REST| User
  Envoy -->|gRPC/REST| Project
  Envoy -->|gRPC Streams| Chat
  Project -->|Events| NVFlare
  Chat -->|Presence| Redis[(Redis)]
  NVFlare -->|Artifacts| MinIO[(S3)]
  Auth -->|Sessions| Postgres[(PostgreSQL)]
  User -->|Profiles| Postgres
  Project -->|Projects| Postgres
  Chat -->|Metadata| Postgres
  Chat -->|Documents| Mongo[(MongoDB)]
  EHR -->|FHIR| ExternalEHR[(FHIR API)]
```

## Development Workflow

- **Code Generation:** `make proto` uses `buf` to generate gRPC services, grpc-gateway reverse proxy, and OpenAPI specs.
- **Migrations:** Place SQL migrations under each service's `migrations/`. Run via `make migrate-up`.
- **Testing:** `make test` executes unit tests and integration smoke tests.
- **Linting:** `make lint` runs `golangci-lint`. Configure additional linters in `.golangci.yml`.
- **Docker:** Each service has a Dockerfile under `deploy/docker/`. Use `make build` for multi-service builds.
- **Helm:** Charts live under `deploy/helm/<service>`. Deploy with `helm install` using values from `values.yaml`.

## NVFlare Orchestration

The `nvflare-orchestrator` service consumes approved project roles to render NVFlare job bundles from Go templates. Generated artifacts are versioned per project and stored in S3-compatible object storage. A manifest JSON describes checksums, job topology, and resource requirements. Regeneration endpoints allow previewing and reissuing bundles when roles change.

## Chat & Presence

The chat service exposes WebSocket and gRPC streaming APIs. Redis pub/sub tracks room membership and typing indicators, while MinIO handles file uploads via presigned URLs. MongoDB is optional for large message payloads; Postgres stores metadata for auditability.

## EHR Connectors

HL7 v2 support is abstracted behind an MLLP adapter interface and mock implementation. FHIR R4 clients wrap REST interactions with typed helper functions for Patient and Observation resources. These adapters can be replaced with production connectors without altering domain logic.

## EHR Roles & Entities

The EHR module models the core building blocks of an Epic-style electronic health record as standalone microservices:

- **Roles:** Clinician, Researcher, Data Steward, and Administrator map to authorization scopes enforced by the service layer.
- **Entities:** Patient demographics, Practitioner profiles, Encounters, and structured Observations form the canonical clinical data graph.
- **Standards:** Patient and Observation workflows speak native FHIR while HL7 v2 ADT/ORU events propagate to downstream hospital systems via the `hl7mllp` adapter.
- **Auditing:** Every call records structured audit events so deployments can satisfy regulatory traceability requirements.

These primitives can be extended with additional FHIR resources, SMART-on-FHIR authorization flows, or downstream hospital connectors without restructuring the service boundaries.

### Epic Module Reference (Concise)

Epic organizes capabilities into modular building blocks that we can map onto Fedlify service domains when planning integrations:

| Category | Representative Modules | Focus |
| --- | --- | --- |
| Clinical Care | EpicCare Ambulatory & Inpatient, Stork, Beacon, Cupid, Optime/Anesthesia, Radiant, Willow, Bugsy, Phoenix | Core clinical workflows for ambulatory, inpatient, specialty, surgical, imaging, pharmacy, and infection control teams. |
| Patient Engagement | MyChart, MyChart Bedside, Care Everywhere | Patient-facing portals, inpatient bedside tools, and health information exchange for affiliated organizations. |
| Analytics & Population Health | Cogito/SlicerDicer, Healthy Planet | Analytics, self-service reporting, and population health program management. |
| Revenue Cycle & Operations | Resolute HB/PB, Cadence, Prelude, Grand Central, Tapestry, Welcome, Referrals | Scheduling, registration, billing, managed care, check-in, and referral management. |
| Interoperability | FHIR & HL7 APIs, Bridges, Chronicles, third-party interface engines | Standards-based exchange, HL7 routing, and data platform connectivity. |
| Mobility & Specialty Support | Epic Rover, Canto, Haiku, Home Health, Rehab, Research, Hyperspace | Mobile clinician tools, home health, rehabilitation, research, and core UI experiences. |

Use this summary to align future microservices (e.g., scheduling, billing, analytics) with the corresponding Epic module expectations while keeping the implementation scope manageable.

### Module Catalog Implementation

The `ehr` service now exposes a typed module catalog that mirrors the Epic groupings above. Each catalog entry records:

- the canonical module name and summary used when collaborating with clinical stakeholders,
- the Epic reference module(s) that inspired the capability,
- the Fedlify microservices that should implement the feature set (e.g., `ehr`, `analytics`, `revenue`, `gateway`), and
- the core capabilities that engineering teams must deliver.

In addition to the catalog, the EHR service exposes detailed module blueprints that capture the FHIR resources, HL7 segments,
operational data stores, and service operations required to implement each module. These blueprints help downstream teams map
entity ownership, integration contracts, and event topics before they formalize new microservices.

The catalog covers clinical, patient engagement, analytics, revenue-cycle, interoperability, and mobility/specialty domains so feature teams can quickly identify service boundaries. Consumers call the EHR use case’s `ModuleCatalog` helper to retrieve a deep-copied map that is safe to mutate for planning sessions or scaffolding generators.

## CI/CD

A sample GitHub Actions workflow (not included) can run the Makefile targets sequentially. The repository is structured to support automated proto generation, linting, testing, and container publishing.

## Contributing

1. Create a feature branch.
2. Run `make lint test` before committing.
3. Ensure documentation and diagrams stay updated.

## License

Apache-2.0
