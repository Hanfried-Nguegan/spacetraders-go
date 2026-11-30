# Galactic Mission Control — Engineering Roadmap

> From first contact to autonomous galactic operations.

| Metadata | Value |
|---|---|
| Version | 0.1.0 |
| Status | Active |
| Current Epic | EPIC-02 — First Contact |
| Delivery Strategy | Incremental |

## 1. Delivery Philosophy

Galactic Mission Control follows an incremental delivery model.

Each milestone shall deliver measurable functionality, introduce relevant engineering capabilities and establish a foundation for subsequent development.

Technologies shall be introduced when justified by product requirements, operational requirements or explicitly documented learning objectives.

Progress shall be measured through completed acceptance criteria, validated implementations and working software.

## 2. Engineering Roadmap

### EPIC-01 — Engineering Foundations

**Objective:** Establish a professional and reproducible development environment.

**Deliverables**

- [x] SpaceTraders account creation
- [x] Go module initialization
- [x] GitHub repository initialization
- [x] Repository ignore rules
- [x] Project README
- [x] Requirements specification
- [x] System architecture documentation
- [x] Engineering roadmap
- [x] Contribution guidelines
- [x] Initial Architecture Decision Record
- [x] GitHub milestones and issue backlog
- [x] Application entry point
- [x] Secure configuration management
- [x] Structured JSON logging
- [x] Automated testing and race detection
- [x] Makefile and development tooling
- [x] GitHub Actions continuous integration
- [x] Repository protection rules
- [x] Initial pull request
- [x] Final documentation review
- [x] Final repository security audit
- [x] Final application structure review
- [x] Engineering foundations validation
- [x] v0.1.0 release

**Status:** Completed

**Released:** November 30, 2026

**Release:** [v0.1.0 — Engineering Foundations](https://github.com/Hanfried-Nguegan/spacetraders-go/releases/tag/v0.1.0)

**Release commit:** `9560a46`

All ten engineering foundation tasks and the parent epic are closed.
Final post-merge CI and historical credential scanning passed,
with zero detected leaks across 17 scanned commits.

**Validation evidence — November 30, 2026**

- Validation baseline: `c1fd7dc`.
- All nine preceding engineering foundation issues closed.
- All five Go quality gates passed.
- All 35 automated test scenarios passed.
- All five process-level runtime scenarios passed.
- Latest measured statement coverage: 98.7%.
- Clean-room build and execution validated on macOS ARM64
  using isolated Go build and module caches.
- GitHub Actions validation passed on Linux.
- Gitleaks detected no credential leaks across 16 scanned commits.
- Synthetic credential detection and fail-closed behavior verified.
- GitGuardian pull request security checks passed.
- Required branch protection rules verified.
- Local and remote development branches cleaned up.

**Known limitations**

- Local credential scanning is manually invoked.
- Secret scanning cannot guarantee detection of every credential.
- Independent reviewer approval is not mandatory during solo development.
- Clean-build reproducibility has been verified, but bit-for-bit
  reproducibility has not.
- Application startup validates local configuration only.
  Live SpaceTraders API integration belongs to EPIC-02.

**Exit criteria:** A documented, compilable and automatically validated Go project with an established engineering workflow.

**Learning objectives:** Git, project organization, documentation, Go tooling, continuous integration and secure configuration.

---

### EPIC-02 — First Contact

**Objective:** Establish reliable communication with the SpaceTraders API.

**Deliverables**

- [ ] Reusable HTTP client
- [ ] Bearer token authentication
- [ ] Request construction
- [ ] JSON encoding and decoding
- [ ] Typed API responses
- [ ] Structured API errors
- [ ] Request timeouts
- [ ] Context cancellation
- [ ] Structured logging
- [ ] Agent information retrieval
- [ ] HTTP client tests using httptest

**Exit criteria:** The application retrieves authenticated agent information and handles expected failure scenarios correctly.

**Learning objectives:** HTTP, REST, JSON, structs, methods, pointers, error handling, context and unit testing.

---

### EPIC-03 — Fleet Commander

**Objective:** Enable manual spaceship management through the CLI.

**Deliverables**

- [ ] CLI command handling
- [ ] Fleet listing
- [ ] Individual ship inspection
- [ ] System and waypoint discovery
- [ ] Orbit operations
- [ ] Docking operations
- [ ] Ship navigation
- [ ] Travel status monitoring
- [ ] Refueling
- [ ] Ship purchasing
- [ ] Navigation tests

**Exit criteria:** An operator can inspect and navigate eligible ships using the command-line application.

**Learning objectives:** Packages, interfaces, composition, slices, maps, domain modeling and state transitions.

---

### EPIC-04 — Galactic Economy

**Objective:** Enable resource acquisition, trading and contract management.

**Deliverables**

- [ ] Mining location discovery
- [ ] Resource extraction
- [ ] Cargo inventory management
- [ ] Cooldown management
- [ ] Market discovery
- [ ] Commodity purchases
- [ ] Commodity sales
- [ ] Profitability calculations
- [ ] Trade opportunity identification
- [ ] Contract acceptance
- [ ] Resource delivery
- [ ] Contract fulfillment

**Exit criteria:** The operator can execute supported mining, trading and contract workflows through the application.

**Learning objectives:** Algorithms, sorting, collection processing, business rules and financial calculations.

---

### EPIC-05 — Autonomous Fleet

**Objective:** Enable autonomous and concurrent fleet operations.

**Deliverables**

- [ ] Mission domain model
- [ ] Mission state machines
- [ ] Automated mining workflow
- [ ] Automated trading workflow
- [ ] Ship role assignments
- [ ] Mission scheduler
- [ ] Concurrent ship execution
- [ ] Bounded worker pools
- [ ] Shared API rate limiting
- [ ] Conflict prevention
- [ ] Automation start, pause and stop
- [ ] Graceful shutdown
- [ ] Race detection
- [ ] Concurrency tests

**Exit criteria:** Multiple ships can execute independent missions concurrently without conflicting operations or exceeding configured limits.

**Learning objectives:** Goroutines, channels, mutexes, synchronization, worker pools, context propagation and concurrency safety.

---

### EPIC-06 — Data and Reliability

**Objective:** Introduce durable application state and operational recovery.

**Deliverables**

- [ ] PostgreSQL integration
- [ ] Database schema design
- [ ] Database migrations
- [ ] Persistent mission state
- [ ] Financial transaction history
- [ ] State reconciliation
- [ ] Bounded retry and backoff policies
- [ ] Interrupted mission recovery
- [ ] Database integration tests
- [ ] Backup and restore procedures
- [ ] Redis caching evaluation

**Exit criteria:** The application can recover supported interrupted operations after restarting and reconcile its state with SpaceTraders.

**Learning objectives:** SQL, transactions, persistence, consistency, caching, failure recovery and integration testing.

---

### EPIC-07 — Cloud Infrastructure

**Objective:** Establish reproducible infrastructure and application deployment.

**Deliverables**

- [ ] Multi-stage Dockerfile
- [ ] Local Docker Compose environment
- [ ] Container image registry
- [ ] Container security scanning
- [ ] Kubernetes deployment manifests
- [ ] Kubernetes configuration management
- [ ] Secrets management
- [ ] Resource requests and limits
- [ ] Appropriate health probes
- [ ] Helm chart
- [ ] Terraform infrastructure provisioning
- [ ] Infrastructure documentation

**Exit criteria:** The application can be deployed reproducibly to a Kubernetes environment using version-controlled infrastructure configuration.

**Learning objectives:** Containers, Kubernetes, networking, infrastructure as code, Helm, Terraform and workload security.

---

### EPIC-08 — Continuous Delivery

**Objective:** Establish reliable and automated release management.

**Deliverables**

- [ ] Semantic versioning strategy
- [ ] Automated release pipeline
- [ ] Immutable container artifacts
- [ ] Artifact promotion
- [ ] Environment-specific configuration
- [ ] Development environment
- [ ] Testing environment
- [ ] Staging environment
- [ ] Production environment
- [ ] Argo CD integration
- [ ] GitOps deployment workflow
- [ ] Deployment approvals
- [ ] Rollback procedures

**Exit criteria:** A validated release artifact can be promoted between environments without rebuilding the application.

**Learning objectives:** CI/CD, GitOps, artifact management, deployment strategies and release engineering.

---

### EPIC-09 — Observability

**Objective:** Establish comprehensive operational visibility.

**Deliverables**

- [ ] Structured logging improvements
- [ ] Prometheus instrumentation
- [ ] API request metrics
- [ ] Mission execution metrics
- [ ] Fleet utilization metrics
- [ ] Grafana dashboards
- [ ] Centralized logging with Loki
- [ ] OpenTelemetry instrumentation
- [ ] Distributed tracing with Tempo where applicable
- [ ] Operational alerting
- [ ] Service-level indicators
- [ ] Service-level objectives
- [ ] Incident response runbooks

**Exit criteria:** Operators can detect, investigate and diagnose representative application failures using operational telemetry.

**Learning objectives:** Metrics, logging, tracing, instrumentation, alerting and site reliability engineering.

---

### EPIC-10 — Mission Control

**Objective:** Deliver an interactive web-based fleet management platform.

**Deliverables**

- [ ] Go HTTP backend
- [ ] Internal REST API
- [ ] OpenAPI documentation
- [ ] Angular application
- [ ] Operator authentication and authorization
- [ ] Fleet management dashboard
- [ ] Interactive universe map
- [ ] Ship telemetry
- [ ] Mission management interface
- [ ] Trading analytics
- [ ] Financial dashboard
- [ ] Live status updates
- [ ] Operational alert interface
- [ ] Frontend and API integration tests

**Exit criteria:** Authorized operators can monitor and manage supported fleet operations through the web application.

**Learning objectives:** Full-stack engineering, API design, authentication, authorization, real-time communication and frontend development.

---

### EPIC-11 — Distributed Systems

**Objective:** Evaluate and implement distributed capabilities where justified.

**Deliverables**

- [ ] Evaluate service extraction candidates
- [ ] Document distribution trade-offs
- [ ] RabbitMQ integration where justified
- [ ] Asynchronous mission processing
- [ ] Event-driven communication
- [ ] Idempotent message consumers
- [ ] Transactional outbox where applicable
- [ ] Dead-letter handling
- [ ] Distributed coordination
- [ ] Independent workload scaling
- [ ] Distributed failure testing

**Exit criteria:** Selected distributed capabilities satisfy documented architectural objectives and demonstrate correct behavior under representative failure conditions.

**Learning objectives:** Event-driven architecture, messaging, delivery guarantees, consistency, idempotency and distributed coordination.

---

### EPIC-12 — Production Readiness

**Objective:** Validate the security, reliability, performance and operational maturity of the platform.

**Deliverables**

- [ ] Threat modeling
- [ ] Dependency vulnerability scanning
- [ ] Container vulnerability scanning
- [ ] Security hardening
- [ ] Performance benchmarking
- [ ] Load testing
- [ ] Go profiling
- [ ] Memory and goroutine leak detection
- [ ] Fault injection
- [ ] Disaster recovery testing
- [ ] Operational runbooks
- [ ] Architecture review
- [ ] Infrastructure cost analysis
- [ ] Portfolio documentation
- [ ] Production readiness review

**Exit criteria:** The platform satisfies agreed readiness criteria supported by documented testing and operational evidence.

**Learning objectives:** Security engineering, performance engineering, resilience, incident management and production operations.

## 3. Global Definition of Done

A development task is complete when applicable criteria are satisfied:

- Acceptance criteria are met.
- Implementation follows idiomatic Go practices.
- Relevant automated tests pass.
- Static analysis and formatting checks pass.
- Security requirements are satisfied.
- Documentation reflects implementation changes.
- Architectural decisions are recorded where necessary.
- Changes have been reviewed.
- Continuous integration passes.
- Changes are merged into the main branch.

Deployment-related tasks additionally require deployment verification and documented recovery procedures.

## 4. Release Milestones

| Release | Target Capability |
|---|---|
| v0.1.0 | Engineering foundations |
| v0.2.0 | SpaceTraders API integration |
| v0.3.0 | Manual fleet management |
| v0.4.0 | Mining, trading and contracts |
| v0.5.0 | Autonomous fleet |
| v0.6.0 | Persistent and recoverable operations |
| v0.7.0 | Cloud infrastructure |
| v0.8.0 | Continuous delivery |
| v0.9.0 | Comprehensive observability |
| v0.10.0 | Mission Control dashboard |
| v0.11.0 | Selected distributed capabilities |
| v1.0.0 | Production readiness |

Release numbers represent proposed milestones and may evolve with implementation priorities.

## 5. Requirements Traceability

GitHub issues shall reference relevant requirements defined in the [Requirements Specification](REQUIREMENTS.md).

Architectural decisions shall be documented in the [Architecture Decision Records](adr/).

The [System Architecture](ARCHITECTURE.md) shall evolve alongside implementation.

## 6. Roadmap Governance

GitHub issues and milestones are the authoritative source for implementation progress.

This roadmap provides strategic direction and shall be updated when priorities, requirements or architectural decisions change.

No capability shall be marked complete without supporting implementation and verification evidence.

---

**Current mission: EPIC-01 — Engineering Foundations.**