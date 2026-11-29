<p align="center">
  <img src="docs/assets/readme/cover.svg" alt="Galactic Mission Control — Engineer the fleet. Original spacecraft concept study." width="100%" />
</p>

# Galactic Mission Control

**Autonomous fleet management for the SpaceTraders universe.**

[![CI](https://github.com/Hanfried-Nguegan/spacetraders-go/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/Hanfried-Nguegan/spacetraders-go/actions/workflows/ci.yml)
![Go](https://img.shields.io/badge/Go-1.27.1-111619?style=flat-square&logo=go&logoColor=00ADD8)
[![Engineering foundations](https://img.shields.io/badge/Program-Foundations-FF7546?style=flat-square&labelColor=111619&color=FF7546)](https://github.com/Hanfried-Nguegan/spacetraders-go/milestones)

[Mission](#mission) · [Operations](#operations) · [Architecture](#architecture) · [Flight plan](#flight-plan) · [Launch locally](#launch-locally) · [Handbook](#engineering-handbook)

---

## Mission

Build the software that commands the fleet, not the universe it operates in.

Galactic Mission Control is a Go application being developed against the [SpaceTraders REST API](https://docs.spacetraders.io/). The objective is to turn individual ship operations into coordinated, autonomous workflows: dispatch vessels, discover systems, extract resources, trade commodities and recover safely when missions fail.

The project doubles as an engineering laboratory for idiomatic Go, distributed systems and cloud operations. Capabilities are introduced incrementally, with documented decisions, reproducible builds and automated verification.

**Current program — Engineering Foundations · v0.1.0 target**

| Available in the foundations build | Next capability |
| :--- | :--- |
| Runnable Go application with validated environment configuration | Authenticated SpaceTraders HTTP client |
| Structured JSON logging and configurable severity | Agent and fleet information retrieval |
| Credential-free configuration, logging and startup tests | Ship commands and navigation |
| Automated CI: formatting, static analysis, tests, race detection and build | Autonomous mission execution |

> [!NOTE]
> This is a development-stage project, not a released fleet management product. Startup currently validates local configuration; it does not authenticate against SpaceTraders or control ships. The spacecraft on the cover is original concept artwork, not a game asset or live fleet visualization.

## Operations

The long-term product is organized around these operational domains. All capabilities in this section are **planned**.

| Domain | Operational scope |
| :--- | :--- |
| **01 / Fleet command** | Inspect ships, fuel, cargo and operational status. |
| **02 / Navigation** | Discover waypoints, plan journeys, orbit, dock and refuel. |
| **03 / Resource extraction** | Discover mining sites, extract resources and manage cargo. |
| **04 / Trade intelligence** | Evaluate markets, calculate profitability and optimize routes. |
| **05 / Contracts** | Accept faction contracts, deliver resources and track fulfillment. |
| **06 / Mission autonomy** | Schedule missions, coordinate concurrent ship operations and manage conflicts. |
| **07 / Operational reliability** | Reconcile state, enforce API limits and recover from failures. |
| **08 / Mission control** | Visualize fleet telemetry, active missions and financial performance. |

See the [requirements specification](docs/REQUIREMENTS.md) for functional and non-functional requirements.

## Architecture

**Start with a modular monolith. Evolve only when the requirements justify it.**

One Go process, explicit package responsibilities and standard-library-first implementation. The current composition root connects configuration and logging. The reusable HTTP client is the next major capability.

<p align="center">
  <img src="docs/assets/readme/system-topology.svg" alt="System topology: current Go process main/run invokes config.Load and logging.New; planned HTTP client communicates with the external SpaceTraders API." width="100%" />
</p>

```text
cmd/spacetraders/      Application entry point and startup tests
internal/config/       Environment loading and validation
internal/logging/      Structured JSON logger construction
.github/workflows/     Continuous integration
docs/                  Requirements, architecture, roadmap and ADRs
```

<details>
<summary><strong>Proposed application boundaries</strong></summary>

The diagram below describes the planned application, not deployed infrastructure.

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

</details>

SpaceTraders remains the authoritative source of game state. Persistence, messaging, a web interface and cloud infrastructure enter the system only when requirements or documented learning objectives justify them.

[System architecture](docs/ARCHITECTURE.md) · [Architecture decisions](docs/adr/)

## Flight plan

<p align="center">
  <img src="docs/assets/readme/flight-plan.svg" alt="Twelve planned milestones grouped into foundations, flight operations, systems engineering and command platform maturity." width="100%" />
</p>

| Target | Program | Exit objective |
| :--- | :--- | :--- |
| `v0.1.0` | Engineering Foundations | Documented, compilable and automatically validated Go project |
| `v0.2.0` | First Contact | Authenticated API client and agent information |
| `v0.3.0` | Fleet Commander | Manual ship operations and navigation |
| `v0.4.0` | Galactic Economy | Mining, markets and contracts |
| `v0.5.0` | Autonomous Fleet | Concurrent mission scheduling and execution |
| `v0.6.0` | Data & Reliability | Durable state and interrupted-mission recovery |
| `v0.7.0` | Cloud Infrastructure | Reproducible infrastructure and deployments |
| `v0.8.0` | Continuous Delivery | Immutable artifact promotion and GitOps |
| `v0.9.0` | Observability | Metrics, logs, traces and alerts |
| `v0.10.0` | Mission Control | Interactive web-based fleet management |
| `v0.11.0` | Distributed Systems | Selected distributed capabilities with documented justification |
| `v1.0.0` | Production Readiness | Security, performance and reliability validation |

These are target milestones, not published releases. Live progress is maintained in [GitHub milestones](https://github.com/Hanfried-Nguegan/spacetraders-go/milestones) and [issues](https://github.com/Hanfried-Nguegan/spacetraders-go/issues). The [engineering roadmap](docs/ROADMAP.md) defines detailed delivery and exit criteria.

## Launch locally

**Prerequisites:** Git and a Go toolchain compatible with [`go.mod`](go.mod). A SpaceTraders agent token is required for future authenticated operations; a synthetic value is sufficient for the current startup-only build.

### 01 / Acquire the source

```bash
git clone https://github.com/Hanfried-Nguegan/spacetraders-go.git
cd spacetraders-go
```

### 02 / Prepare the environment

```bash
cp -n .env.example .env
chmod 600 .env
```

Open the local `.env` file and supply your agent token. Do not copy a real token into the README or command history.

```dotenv
SPACETRADERS_TOKEN='YOUR_AGENT_TOKEN'
LOG_LEVEL=INFO
```

### 03 / Start the application

From the repository root, using Bash or Zsh. Only source a trusted, locally created `.env` file.

```bash
(set -a && source .env && set +a && go run ./cmd/spacetraders)
```

For a credential-free startup demonstration, use a synthetic token instead:

```bash
SPACETRADERS_TOKEN=test-token LOG_LEVEL=DEBUG go run ./cmd/spacetraders
```

Successful startup verifies local configuration, not API authentication or connectivity.

### Configuration reference

| Variable | Required | Default | Description |
| :--- | :--- | :--- | :--- |
| `SPACETRADERS_TOKEN` | Yes | None | SpaceTraders agent authentication token |
| `LOG_LEVEL` | No | `INFO` | Minimum logging severity |

<details>
<summary><strong>Logging and operational diagnostics</strong></summary>

The Go standard library's `log/slog` package produces structured JSON logs on standard error. Each record includes a timestamp, severity, message and service identifier.

| Level | Purpose |
| :--- | :--- |
| `DEBUG` | Detailed diagnostic information |
| `INFO` | Normal operations |
| `WARN` | Unexpected but recoverable conditions |
| `ERROR` | Operational failures |

Log levels are case-insensitive; surrounding whitespace is ignored. Missing or blank values default to `INFO`. Unsupported values cause a configuration error and exit code `1`.

Example startup record (illustrative timestamp):

```json
{
  "time": "2026-11-29T18:14:00+01:00",
  "level": "INFO",
  "msg": "Configuration loaded successfully",
  "service": "galactic-mission-control"
}
```

Enable debug logging for a single execution:

```bash
(set -a && source .env && set +a && LOG_LEVEL=DEBUG go run ./cmd/spacetraders)
```

Log attributes must be selected explicitly. Never log authentication tokens, passwords or complete sensitive configuration objects. Automatic secret redaction is not implemented.

</details>

> [!IMPORTANT]
> Never commit real tokens, database credentials or other secrets. `.env` is ignored by Git; `.env.example` contains placeholders only. Use environment variables for local development and an appropriate secret manager for production deployments.

## Testing

All tests are self-contained and use Go's standard `testing` package. No live credentials, network requests or external services are required.

```bash
go test -v -count=1 ./...
go test -race -count=1 ./...
```

| Test layer | What it verifies |
| :--- | :--- |
| Configuration unit tests | Required token, valid and invalid severity levels, normalization |
| Logging unit tests | JSON records, severity filtering, dynamic thresholds |
| In-process application integration tests | Startup, configuration failures, returned exit codes and log output |
| Security regression tests | Direct disclosure of synthetic secrets in tested startup paths |

<details>
<summary><strong>Coverage reports and local quality gates</strong></summary>

Generate repository-wide statement coverage:

```bash
go test -count=1 -covermode=atomic \
  -coverpkg=./... -coverprofile=coverage.out ./...
go tool cover -func=coverage.out
go tool cover -html=coverage.out -o coverage.html
```

Open `coverage.html` in a browser to inspect executed statements. Both generated reports are excluded from version control.

Run the local quality gates before submitting a pull request:

```bash
test -z "$(gofmt -l .)" && \
go vet ./... && \
go test -count=1 ./... && \
go test -race -count=1 ./... && \
go build ./...
```

Coverage is a diagnostic tool, not an arbitrary score to maximize. The entry point delegates application initialization to a testable `run` function; the thin `main` wrapper remains outside direct in-process test coverage.

Tests use table-driven scenarios where appropriate and live alongside their implementations in `_test.go` files. Environment-dependent tests use `t.Setenv` and must not run in parallel. Dependency injection through standard Go interfaces is preferred over unnecessary mocking frameworks.

</details>

## Engineering principles

**Build one reliable system before building many.** Keep package boundaries explicit, record architectural decisions and introduce distribution deliberately.

- **Quality:** idiomatic Go, small packages, explicit errors and meaningful tests.
- **Delivery:** short-lived feature branches, pull requests, protected `main`, automated CI and planned immutable artifact promotion.
- **Reliability:** timeouts, cancellation, bounded retries where safe and state reconciliation as API and mission capabilities evolve.
- **Security:** least privilege, secure configuration, secret management and dependency scanning as appropriate.
- **Operations:** structured logs today; metrics, traces and alerting as the platform matures.

## Target stack

The following is the architectural technology plan, not an inventory of installed dependencies or running services.

| Layer | Technologies |
| :--- | :--- |
| Application | **Go** · Angular |
| Data and messaging | PostgreSQL · Redis · RabbitMQ |
| Infrastructure | Docker · Kubernetes · Terraform · Helm |
| Delivery | **GitHub Actions** · Argo CD |
| Observability | Prometheus · Grafana · Loki · Tempo · OpenTelemetry |

Go and GitHub Actions are already in use. All other listed technologies are planned or subject to evaluation.

## Engineering handbook

| Document | Scope |
| :--- | :--- |
| [Requirements](docs/REQUIREMENTS.md) | Functional and non-functional requirements |
| [Architecture](docs/ARCHITECTURE.md) | System boundaries and design |
| [Roadmap](docs/ROADMAP.md) | Milestones, learning objectives and exit criteria |
| [Architecture decision records](docs/adr/) | Decisions and trade-offs |
| [Contribution guidelines](CONTRIBUTING.md) | Development workflow and engineering standards |
| [Issue tracker](https://github.com/Hanfried-Nguegan/spacetraders-go/issues) | Implementation work and acceptance criteria |

**External references:** [SpaceTraders](https://spacetraders.io/) · [API documentation](https://docs.spacetraders.io/) · [Go documentation](https://go.dev/doc/)

---

<sub>GMC / ENGINEERING DIVISION · PROJECT FIELD MANUAL 001</sub>

**One ship. One mission. An entire universe to automate.**
