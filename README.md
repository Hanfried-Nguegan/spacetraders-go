<div align="center">

<img src="docs/assets/mission-control.svg" alt="Galactic Mission Control — autonomous fleet operations" width="100%" />

# Galactic Mission Control

**An autonomous fleet management platform for the SpaceTraders universe.**

![Go](https://img.shields.io/badge/Go-00ADD8?style=for-the-badge&logo=go&logoColor=white)
![Architecture](https://img.shields.io/badge/Architecture-Modular_Monolith-334155?style=for-the-badge)
![Status](https://img.shields.io/badge/Status-In_Development-F59E0B?style=for-the-badge)
![API](https://img.shields.io/badge/API-SpaceTraders-6366F1?style=for-the-badge)

[Mission](#-the-mission) · [Capabilities](#-mission-capabilities) · [Architecture](#-system-architecture) · [Stack](#-target-technology-stack) · [Roadmap](#-flight-plan) · [Documentation](#-engineering-handbook)

</div>

---

## 🌌 The mission

> Build the software that commands the fleet, not the universe it operates in.

Galactic Mission Control is a Go-based engineering project that integrates with the [SpaceTraders REST API](https://docs.spacetraders.io/). Its goal is to evolve from a simple command-line client into an autonomous, observable, cloud-native platform for exploration, mining, trading and fleet logistics.

The project is also a practical laboratory for idiomatic Go, backend engineering, distributed systems and cloud operations. Every major capability will be delivered incrementally, with tests, documented decisions and a reproducible delivery workflow.

## 🛰️ Mission capabilities

All capabilities below are **planned**, not implemented.

| Domain | Mission objective |
| :--- | :--- |
| 🛸 Fleet command | Inspect ships, fuel, cargo and operational status. |
| 🪐 Navigation | Discover waypoints, plan journeys, orbit and dock. |
| ⛏️ Mining | Extract resources and manage cargo automatically. |
| 📈 Trade intelligence | Evaluate market opportunities and optimize routes. |
| 📜 Contracts | Manage and fulfill faction contracts. |
| 🤖 Autonomy | Schedule missions and coordinate concurrent ship operations. |
| 🛡️ Reliability | Reconcile state, respect API limits and recover from failures. |
| 🖥️ Mission control | Visualize fleet telemetry, missions and financial performance. |

## 🏗️ System architecture

**Initial design: modular monolith.** One Go application, explicit responsibility boundaries, and a shared SpaceTraders API client. The following diagram represents the proposed initial design, not deployed infrastructure.

```mermaid
flowchart LR
    Operator[Operator / CLI] --> App
    subgraph App[Go application]
        direction TB
        Fleet[Fleet]
        Nav[Navigation]
        Contracts[Contracts]
        Fleet --> Client[HTTP API client]
        Nav --> Client
        Contracts --> Client
    end
    Client -->|HTTPS / JSON| ST[SpaceTraders API]
```

Persistence, messaging, a web interface and cloud infrastructure will be added only when requirements justify them or a deliberate learning objective calls for them. SpaceTraders remains the authoritative source of game state.

## 🧰 Target technology stack

The badges below represent the **target stack**, not currently installed dependencies or running services.

| Engineering layer | Planned technologies |
| :--- | :--- |
| Application | ![Go](https://img.shields.io/badge/Go-00ADD8?logo=go&logoColor=white) ![Angular](https://img.shields.io/badge/Angular-DD0031?logo=angular&logoColor=white) |
| Data & messaging | ![PostgreSQL](https://img.shields.io/badge/PostgreSQL-4169E1?logo=postgresql&logoColor=white) ![Redis](https://img.shields.io/badge/Redis-DC382D?logo=redis&logoColor=white) ![RabbitMQ](https://img.shields.io/badge/RabbitMQ-FF6600?logo=rabbitmq&logoColor=white) |
| Cloud infrastructure | ![Docker](https://img.shields.io/badge/Docker-2496ED?logo=docker&logoColor=white) ![Kubernetes](https://img.shields.io/badge/Kubernetes-326CE5?logo=kubernetes&logoColor=white) ![Terraform](https://img.shields.io/badge/Terraform-844FBA?logo=terraform&logoColor=white) ![Helm](https://img.shields.io/badge/Helm-0F1689?logo=helm&logoColor=white) |
| Delivery | ![GitHub Actions](https://img.shields.io/badge/GitHub_Actions-2088FF?logo=githubactions&logoColor=white) ![Argo CD](https://img.shields.io/badge/Argo_CD-EF7B4D?logo=argo&logoColor=white) |
| Observability | ![Prometheus](https://img.shields.io/badge/Prometheus-E6522C?logo=prometheus&logoColor=white) ![Grafana](https://img.shields.io/badge/Grafana-F46800?logo=grafana&logoColor=white) ![OpenTelemetry](https://img.shields.io/badge/OpenTelemetry-425CC7?logo=opentelemetry&logoColor=white) · Loki · Tempo |

## 🚀 Flight plan

| Phase | Deliverable | Status |
| :--- | :--- | :--- |
| 00 — Launch | Repository and Go module | Complete |
| 01 — Foundations | Documentation, configuration, CI | In progress |
| 02 — First Contact | Authenticated API client and tests | Planned |
| 03 — Fleet Commander | Playable CLI and navigation | Planned |
| 04 — Galactic Economy | Mining, trading and contracts | Planned |
| 05 — Autonomy | Concurrent fleet and mission scheduling | Planned |
| 06 — Reliability | Persistence and state reconciliation | Planned |
| 07 — Cloud Operations | Containers, infrastructure and delivery | Planned |
| 08 — Observability | Logs, metrics, traces and alerts | Planned |
| 09 — Mission Control | Web dashboard | Planned |
| 10 — Advanced Systems | Messaging, resilience and performance | Planned |

See the [project roadmap](docs/ROADMAP.md) for detailed milestones as they are defined.

## ⚙️ Getting started

### Prerequisites

- Git
- Go toolchain compatible with `go.mod`
- A SpaceTraders agent authentication token

### 1. Clone the repository

```bash
git clone https://github.com/Hanfried-Nguegan/spacetraders-go.git
cd spacetraders-go
```

### 2. Configure environment variables

```bash
cp -n .env.example .env
chmod 600 .env
```

Open `.env` and provide your SpaceTraders agent token.

```bash
SPACETRADERS_TOKEN='YOUR_AGENT_TOKEN'
```

### 3. Run the application
Run the following command using Bash or Zsh.
Only source a trusted, locally created `.env` file.

```bash
(set -a && source .env && set +a && go run ./cmd/spacetraders)
```

### 4. Run automated tests

```bash
go test -v ./...
```

### 5. Run local quality checks

```bash
go fmt ./...
go vet ./...
go test -race ./...
go build ./...
```

### Configuration reference

| Variable | Required | Default | Description |
|---|---|---|---|
| `SPACETRADERS_TOKEN` | Yes | None | SpaceTraders agent authentication token |
| `LOG_LEVEL` | No | `INFO` | Minimum application logging severity |

### Structured logging

Galactic Mission Control uses Go's standard `log/slog` package to produce structured JSON logs written to standard error.

Each log record includes a timestamp, severity level, message and service identifier.

#### Supported log levels

- `DEBUG` — Detailed diagnostic information.
- `INFO` — Normal application operations.
- `WARN` — Unexpected but recoverable conditions.
- `ERROR` — Operational failures.

Log levels are case-insensitive. Missing, empty or whitespace-only values default to `INFO`. Unsupported values cause the application to terminate with a configuration error.

#### Example log record

```json
{
  "time": "2026-11-29T18:14:00+01:00",
  "level": "INFO",
  "msg": "Configuration loaded successfully",
  "service": "galactic-mission-control"
}
```

#### Run with debug logging

From the repository root, using Bash or Zsh:

```bash
(set -a && source .env && set +a && LOG_LEVEL=DEBUG go run ./cmd/spacetraders)
```

#### Logging security

Authentication tokens, passwords and other sensitive configuration values must never be supplied to the logger. Log attributes should be explicitly selected to prevent accidental disclosure.

The application currently validates configuration during startup. Authentication against the SpaceTraders API will be introduced in a subsequent milestone.

> [!IMPORTANT]
> Never commit SpaceTraders agent tokens, database credentials
> or other secrets. The `.env` file is excluded from version
> control. Use environment variables for local development
> and an appropriate secret manager in production.

## 🧪 Engineering standards

- **Code quality:** idiomatic Go, small packages, explicit errors and meaningful tests.
- **Delivery:** short-lived branches, pull requests, automated CI and immutable artifact promotion.
- **Reliability:** timeouts, cancellation, bounded retries where safe and state reconciliation.
- **Security:** least privilege, secret management and dependency scanning.
- **Operations:** structured logs, actionable metrics, tracing and alerting.
- **Architecture:** record decisions and introduce complexity deliberately.

## 📚 Engineering handbook

| Document | Purpose |
| :--- | :--- |
| [Requirements](docs/REQUIREMENTS.md) | Functional and non-functional requirements |
| [Architecture](docs/ARCHITECTURE.md) | System boundaries and design |
| [Roadmap](docs/ROADMAP.md) | Delivery milestones |
| [Architecture decisions](docs/adr/) | Decision records and trade-offs |
| [Contribution guidelines](CONTRIBUTING.md) | Development workflow and standards |

These documents are being established during the foundations sprint.

## 🔗 Resources

[SpaceTraders](https://spacetraders.io/) · [API documentation](https://docs.spacetraders.io/) · [Go documentation](https://go.dev/doc/)

---

<div align="center">

**GALACTIC MISSION CONTROL**

*One ship. One mission. An entire universe to automate.*

</div>
