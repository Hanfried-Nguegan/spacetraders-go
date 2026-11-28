# Galactic Mission Control — System Architecture

> Architecture is driven by requirements, not by technology.

| Metadata | Value |
|---|---|
| Version | 0.1.0 |
| Status | Proposed |
| Architecture Style | Modular Monolith |
| Primary Language | Go |
| External System | SpaceTraders API |

## Table of Contents

- [System Overview](#1-system-overview)
- [Architecture Principles](#2-architecture-principles)
- [System Context](#3-system-context)
- [MVP Architecture](#4-mvp-architecture)
- [Component Responsibilities](#5-component-responsibilities)
- [Repository Structure](#6-repository-structure)
- [Dependency Management](#7-dependency-management)
- [Data Management](#8-data-management)
- [Reliability and Resilience](#9-reliability-and-resilience)
- [Security](#10-security)
- [Testing Strategy](#11-testing-strategy)
- [Observability](#12-observability)
- [Deployment Strategy](#13-deployment-strategy)
- [Target Cloud Architecture](#14-target-cloud-architecture)
- [Architecture Evolution](#15-architecture-evolution)
- [Architecture Decision Records](#16-architecture-decision-records)
- [Open Architecture Decisions](#17-open-architecture-decisions)

## 1. System Overview

Galactic Mission Control is an autonomous fleet management platform designed to manage, orchestrate and optimize spaceship operations within the SpaceTraders universe.

The system will progressively evolve from a lightweight command-line application into a secure, reliable and observable cloud-native platform.

The architecture is driven by the requirements defined in the [Requirements Specification](REQUIREMENTS.md).

## 2. Architecture Principles

- Simplicity before complexity.
- Separation of concerns.
- Explicit component boundaries.
- Composition over inheritance.
- Idiomatic Go.
- Incremental delivery.
- Security by design.
- Observability by design.
- Automated and reproducible testing.
- Infrastructure as Code.
- Build once, deploy many.
- Evidence-driven architectural decisions.

## 3. System Context

![Galactic Mission Control System Context](assets/architecture/system-context.svg)

### System actors

| Actor | Responsibility |
|---|---|
| Operator | Manages fleet operations and monitors application behavior |
| Galactic Mission Control | Executes, coordinates and automates fleet operations |
| SpaceTraders API | Provides the game engine and authoritative game state |

Communication with the external SpaceTraders API occurs through authenticated HTTPS requests using JSON payloads.

## 4. MVP Architecture

![Galactic Mission Control MVP Component Architecture](assets/architecture/mvp-components.svg)

The initial implementation follows a modular monolith architecture distributed as a single Go executable.

Application responsibilities are separated into logical modules without introducing unnecessary network boundaries or independently deployed services.

### Architectural boundaries

- **Presentation:** Command-line interface and operator interaction.
- **Application:** Coordination of application operations.
- **Business logic:** Agent, fleet and navigation functionality.
- **Integration:** Communication with the external SpaceTraders API.
- **Cross-cutting concerns:** Configuration, logging and error handling.

The MVP does not require databases, message brokers, distributed caches or Kubernetes infrastructure.

## 5. Component Responsibilities

### 5.1 Application Entry Point

- Initialize application dependencies.
- Load and validate configuration.
- Configure structured logging.
- Manage application lifecycle.
- Handle graceful shutdown.

### 5.2 Command-Line Interface

- Parse command-line arguments.
- Validate operator input.
- Invoke application operations.
- Format application output.
- Return meaningful exit codes.

### 5.3 Agent Module

- Retrieve authenticated agent information.
- Display available credits and headquarters.
- Support future financial analytics.

### 5.4 Fleet Module

- Retrieve fleet information.
- Inspect individual spaceships.
- Track operational status, fuel and cargo.
- Support future ship role assignments.

### 5.5 Navigation Module

- Discover systems and waypoints.
- Manage orbit and docking operations.
- Navigate ships between destinations.
- Monitor travel progress.
- Coordinate refueling operations.

### 5.6 SpaceTraders API Client

- Manage HTTP communication.
- Attach authentication headers.
- Encode requests and decode responses.
- Handle HTTP and API errors.
- Enforce request timeouts.
- Propagate context cancellation.
- Respect external API rate limits.
- Support safe retry policies when introduced.

### 5.7 Configuration

- Load configuration from external sources.
- Validate required settings.
- Protect sensitive configuration.
- Supply configuration to application components.

### 5.8 Logging

- Produce structured application logs.
- Record operational events and failures.
- Provide diagnostic context.
- Prevent credentials from appearing in logs.

## 6. Repository Structure

Proposed MVP repository structure:

```
spacetraders-go/
├── cmd/
│   └── spacetraders/
│       └── main.go
├── internal/
│   ├── config/
│   ├── cli/
│   ├── spacetraders/
│   ├── agent/
│   ├── fleet/
│   └── navigation/
├── docs/
│   ├── assets/
│   │   └── architecture/
│   ├── adr/
│   ├── REQUIREMENTS.md
│   ├── ARCHITECTURE.md
│   └── ROADMAP.md
├── .github/
│   └── workflows/
├── .gitignore
├── .env.example
├── Makefile
├── go.mod
├── README.md
└── CONTRIBUTING.md
```

Directories and packages shall be introduced incrementally when required by implementation.

## 7. Dependency Management

The project shall initially prioritize the Go standard library.

External dependencies shall only be introduced when they provide meaningful functionality or reduce justified implementation complexity.

Application modules shall maintain explicit dependencies, avoid circular imports and minimize unnecessary coupling.

Interfaces should generally be defined by consuming packages when abstraction is required.

## 8. Data Management

SpaceTraders remains the authoritative source of game state.

The MVP shall not require persistent application storage.

Future persistence capabilities may include:

| Technology | Intended Responsibility |
|---|---|
| PostgreSQL | Mission state, operational history and financial analytics |
| Redis | Caching and coordination where justified |
| RabbitMQ | Asynchronous mission execution and event delivery |

Persistence shall not replace reconciliation with the external game state.

## 9. Reliability and Resilience

The application shall support:

- Bounded HTTP request timeouts.
- Context cancellation.
- Explicit error handling.
- Safe retry policies with bounded backoff.
- External API rate-limit management.
- Graceful shutdown.
- State reconciliation.
- Recovery from interrupted operations.
- Protection against conflicting ship commands.

State-changing operations shall not be blindly retried when their outcomes are uncertain.

## 10. Security

- Authentication tokens shall never be committed to version control.
- Sensitive configuration shall be supplied through environment variables or approved secret management mechanisms.
- External API communication shall use HTTPS.
- Logs shall not contain authentication tokens.
- Dependencies shall undergo vulnerability scanning.
- Container images shall undergo security scanning when introduced.
- Infrastructure permissions shall follow the principle of least privilege.

## 11. Testing Strategy

### Unit Testing

Validate configuration, business logic, request handling and response parsing independently.

### HTTP Integration Testing

Use Go HTTP test servers to simulate the SpaceTraders API.

Test scenarios shall include:

- Successful responses.
- Authentication failures.
- Malformed responses.
- Request timeouts.
- Rate-limit responses.
- External service failures.

### Infrastructure Integration Testing

Introduce integration tests for databases, caches and message brokers when those components are implemented.

### End-to-End Testing

Validate complete application workflows against controlled environments.

Automated tests shall not unintentionally modify live game state.

### Performance and Reliability Testing

Introduce load testing, race detection, profiling and fault injection as operational complexity increases.

## 12. Observability

Observability capabilities shall evolve incrementally.

| Capability | Technology |
|---|---|
| Structured logging | Go slog |
| Application metrics | Prometheus |
| Visualization | Grafana |
| Centralized logging | Loki |
| Instrumentation | OpenTelemetry |
| Distributed tracing | Tempo |
| Alerting | Alertmanager / Grafana Alerting |

Operational signals shall eventually include:

- API request latency.
- API error rates.
- Rate-limit events.
- Mission execution duration.
- Mission success and failure rates.
- Fleet utilization.
- Application resource consumption.

Quantitative service-level objectives shall be defined using measured application behavior.

## 13. Deployment Strategy

### Development Workflow

The project follows trunk-based development using short-lived branches and pull requests.

Changes shall undergo automated validation and code review before merging into the main branch.

### Continuous Integration

GitHub Actions shall validate application changes through:

- Formatting checks.
- Static analysis.
- Automated testing.
- Race detection.
- Dependency vulnerability scanning.
- Build verification.

### Continuous Delivery

The future delivery pipeline shall follow build-once, deploy-many principles.

Immutable container images shall be promoted between environments without rebuilding application artifacts.

### Environment Strategy

| Environment | Purpose |
|---|---|
| Development | Initial integration and experimentation |
| Testing | Automated and controlled validation |
| Staging | Production-like release verification |
| Production | Live autonomous fleet operations |

Non-production environments shall use mocks or isolated agents where necessary to prevent unintended game-state changes.

## 14. Target Cloud Architecture

![Galactic Mission Control Target Cloud Architecture](assets/architecture/target-cloud.svg)

The diagram represents the proposed long-term cloud architecture, not the current implementation.

### Target Infrastructure

| Component | Technology |
|---|---|
| Frontend | Angular |
| Backend | Go |
| Container Runtime | Docker |
| Orchestration | Kubernetes |
| Database | PostgreSQL |
| Cache | Redis |
| Message Broker | RabbitMQ |
| Infrastructure Provisioning | Terraform |
| Kubernetes Packaging | Helm |
| CI/CD | GitHub Actions |
| GitOps | Argo CD |
| Observability | Prometheus, Grafana, Loki, Tempo, OpenTelemetry |

These components shall be introduced only when justified by functional requirements, operational requirements or explicitly documented learning objectives.

## 15. Architecture Evolution

### Stage 1 — Modular Monolith

- Secure configuration.
- SpaceTraders API integration.
- Agent information.
- Fleet inspection.
- Navigation.
- Automated testing.
- Continuous integration.

### Stage 2 — Autonomous Operations

- Automated mining and trading.
- Mission scheduling.
- Mission state machines.
- Concurrent fleet management.
- Rate limiting.
- Failure handling.

### Stage 3 — Persistent Platform

- PostgreSQL integration.
- Database migrations.
- Persistent mission state.
- Historical analytics.
- Operational recovery.

### Stage 4 — Cloud-Native Platform

- Containerization.
- Infrastructure provisioning.
- Kubernetes deployment.
- Continuous delivery.
- GitOps.
- Centralized observability.

### Stage 5 — Mission Control

- Go HTTP backend.
- Angular frontend.
- Interactive universe visualization.
- Fleet telemetry.
- Mission management.
- Financial analytics.

### Stage 6 — Distributed Architecture

- Evaluate service extraction.
- Asynchronous messaging.
- Distributed coordination.
- Independent scaling.
- Fault tolerance.
- Advanced reliability patterns.

Distributed architecture shall not be introduced solely for technological complexity.

## 16. Architecture Decision Records

Significant architectural decisions shall be documented in the [ADR directory](adr/).

Each ADR shall contain:

- Context.
- Decision.
- Alternatives considered.
- Consequences.
- Decision status.

Architecture diagrams are maintained as editable Graphviz source files and rendered SVG assets under `docs/assets/architecture/`.

## 17. Open Architecture Decisions

The following decisions remain intentionally unresolved:

- CLI command parsing approach.
- API client abstraction boundaries.
- Mission scheduling model.
- Concurrency and coordination strategy.
- Database schema.
- Cloud infrastructure provider.
- Deployment environment configuration.
- Service-level objectives.
- Disaster recovery strategy.

These decisions shall be addressed when the corresponding requirements are implemented.

---

**Architecture status:** Proposed and subject to incremental refinement throughout the project.