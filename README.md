<div align="center">

<img src="docs/assets/readme/cover.svg" alt="Galactic Mission Control" width="100%" />

# Galactic Mission Control

**An autonomous fleet management platform for the SpaceTraders universe.**

![Go](https://img.shields.io/badge/Go-00ADD8?style=for-the-badge&logo=go&logoColor=white)
![Architecture](https://img.shields.io/badge/Architecture-Modular_Monolith-334155?style=for-the-badge)
![Status](https://img.shields.io/badge/Status-In_Development-F59E0B?style=for-the-badge)
![API](https://img.shields.io/badge/API-SpaceTraders-6366F1?style=for-the-badge)

[Mission](#mission) · [Operations](#operations) · [Architecture](#architecture) · [Stack](#target-stack) · [Roadmap](#flight-plan) · [Development](#development-tooling) · [Documentation](#engineering-handbook)

</div>

---

## Mission

Build the software that commands the fleet, not the universe it operates in.

Galactic Mission Control is a Go application being developed against the [SpaceTraders REST API](https://docs.spacetraders.io/). The objective is to turn individual ship operations into coordinated, autonomous workflows: dispatch vessels, discover systems, extract resources, trade commodities and recover safely when missions fail.

The project doubles as an engineering laboratory for idiomatic Go, distributed systems and cloud operations. Capabilities are introduced incrementally, with documented decisions, reproducible builds and automated verification.

**Latest release — [v0.1.0 · Engineering Foundations](https://github.com/Hanfried-Nguegan/spacetraders-go/releases/tag/v0.1.0)**

**Next program — First Contact · v0.2.0 target**

| Available in the foundations build | Next capability |
| :--- | :--- |
| Runnable Go application with validated environment configuration | Authenticated SpaceTraders HTTP client |
| Structured JSON logging and configurable severity | Agent and fleet information retrieval |
| Credential-free configuration, logging and startup tests | Ship commands and navigation |
| Automated CI: formatting, static analysis, tests, race detection and build | Autonomous mission execution |
| Standardized development commands through GNU Make | Reproducible container builds |
| Local credential scanning with Gitleaks and required GitGuardian checks | Dependency vulnerability scanning |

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

**Initial design: modular monolith.** One Go application with explicit responsibility boundaries and a planned shared SpaceTraders API client.

The diagram below illustrates the complete target architecture. Infrastructure and fleet capabilities are planned, not deployed.

<p align="center">
  <img src="docs/assets/architecture/target-cloud.svg" alt="Galactic Mission Control system architecture" width="100%" />
</p>

```text
cmd/spacetraders/      Application entry point and startup tests
internal/config/       Environment loading and validation
internal/logging/      Structured JSON logger construction
.github/workflows/     Continuous integration
Makefile               Shared development and quality commands
docs/                  Requirements, architecture, roadmap and ADRs
```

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

Engineering Foundations (v0.1.0) has been released. All subsequent versions remain target milestones. Live progress is maintained in [GitHub milestones](https://github.com/Hanfried-Nguegan/spacetraders-go/milestones) and [issues](https://github.com/Hanfried-Nguegan/spacetraders-go/issues). The [engineering roadmap](docs/ROADMAP.md) defines detailed delivery and exit criteria.

## Launch locally

**Prerequisites:** Git, GNU Make and a Go toolchain compatible with [`go.mod`](go.mod). A SpaceTraders agent token is required for future authenticated operations; a synthetic value is sufficient for the current startup-only build. Local tooling has been validated with GNU Make 3.81 on macOS ARM64.

### 01 / Acquire the source

```bash
git clone https://github.com/Hanfried-Nguegan/spacetraders-go.git
cd spacetraders-go
```

### 02 / Prepare the environment

```bash
if [ ! -e .env ]; then
  (umask 077 && cp .env.example .env)
fi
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
(set -a && source .env && set +a && make run)
```

For a credential-free startup demonstration, use a synthetic token instead:

```bash
SPACETRADERS_TOKEN=test-token LOG_LEVEL=DEBUG make run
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
(set -a && source .env && set +a && LOG_LEVEL=DEBUG make run)
```

Log attributes must be selected explicitly. Never log authentication tokens, passwords or complete sensitive configuration objects. Automatic secret redaction is not implemented.

</details>

> [!IMPORTANT]
> Never commit real tokens, database credentials or other secrets. `.env` is ignored by Git; `.env.example` contains placeholders only. Use environment variables for local development and an appropriate secret manager for production deployments.

## Development tooling

The [`Makefile`](Makefile) provides a standardized interface for building, running, testing and maintaining the application. Executing `make` without arguments displays the help menu.

| Command | Description |
| :--- | :--- |
| `make help` | Display available development commands (default target) |
| `make build` | Compile the application into `bin/spacetraders` |
| `make run` | Run the application from source |
| `make test` | Run all automated tests without cached test results |
| `make race` | Run tests with runtime race detection |
| `make fmt` | Format Go source files |
| `make fmt-check` | Validate formatting without modifying files |
| `make vet` | Perform static analysis |
| `make coverage` | Generate statement coverage reports |
| `make check` | Execute all five quality gates sequentially |
| `make clean` | Remove the generated application binary and coverage reports |
| `make secrets-check` | Scan staged changes for potential credentials |
| `make secrets-history` | Scan reachable Git history for potential credentials |

### Build and execute

```bash
make build
```

The executable is written to `bin/spacetraders`. It can be run independently of the Go toolchain on a compatible system, with configuration supplied at runtime:

```bash
(set -a && source .env && set +a && ./bin/spacetraders)
```

The Makefile does not automatically load `.env` or manage secrets. `make clean` removes known generated artifacts without clearing Go's build cache or deleting unrelated files. Build artifacts and coverage reports are excluded from version control.

### Local quality gates and CI

Before submitting a pull request, run:

```bash
make check
```

The quality gates run sequentially: formatting validation, static analysis, automated tests, race detection and compilation. Under normal invocation, a failed gate stops execution and returns a nonzero exit code. Formatting validation does not modify source files; use `make fmt` to correct formatting.

The updated GitHub Actions workflow invokes the same individual Makefile targets, retaining separate CI steps for troubleshooting. The workflow runs on pull requests targeting `main` and pushes to `main`.

### Repository security

The project uses defense-in-depth credential detection: Gitleaks scans staged changes and Git history locally, while GitGuardian provides a required remote pull request security check.

Install Gitleaks on macOS if it is not already available:

```bash
brew install gitleaks
```

After staging the intended changes, run the local credential check before committing:

```bash
make secrets-check
```

Periodically audit reachable Git history:

```bash
make secrets-history
```

Fetch remote references before a history audit if they need updating. Both commands redact detected secret values in logs and standard output, and fail when potential credentials are detected or the scanner is unavailable. Investigate findings before committing or pushing; never share actual credentials or unreviewed scanner output.

Gitleaks is required for security scans but not for `make check`. Local scanning is manually invoked, not enforced by a Git hook. GitGuardian provides an additional required remote security gate.

The initial audit with Gitleaks 8.30.1 detected no leaks across 15 scanned commits. A synthetic credential test confirmed detection and failure propagation, and a missing-executable test confirmed explicit failure. GitGuardian also passed on PR #19. These results are evidence for the audited scope, not a guarantee that every possible secret has been detected. History scanning covers reachable commits, not all deleted or unreachable Git objects.

## Testing

All tests are self-contained and use Go's standard `testing` package. No live credentials, network requests or external services are required.

```bash
make test
make race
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
make coverage
```

The command generates `coverage.out`, prints function-level coverage in the terminal and writes `coverage.html` for inspection in a browser. Both reports are excluded from version control. The latest local validation recorded 35 passing test scenarios and 98.7% repository-wide statement coverage.

Run the local quality gates before submitting a pull request:

```bash
make check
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
| Development tooling | **GNU Make** |
| Repository security | **Gitleaks** · **GitGuardian** |
| Delivery | **GitHub Actions** · Argo CD |
| Observability | Prometheus · Grafana · Loki · Tempo · OpenTelemetry |

Go, GNU Make, GitHub Actions, Gitleaks and GitGuardian are already in use. All other listed technologies are planned or subject to evaluation.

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
