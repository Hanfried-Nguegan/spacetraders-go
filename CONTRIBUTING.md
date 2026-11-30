# Contributing to Galactic Mission Control

> Engineering excellence through discipline, simplicity and continuous improvement.

## 1. Purpose

This document establishes the development standards, contribution workflow and quality expectations for Galactic Mission Control.

All contributions should prioritize correctness, security, reliability, maintainability and idiomatic Go.

## 2. Engineering Principles

- Simplicity before complexity.
- Understand the problem before implementing a solution.
- Prefer readable and maintainable code.
- Introduce dependencies only when justified.
- Test behavior rather than implementation details.
- Document significant architectural decisions.
- Never commit sensitive information.
- Deliver small, independently reviewable changes.
- Measure before optimizing.
- Take ownership of implementation and operational behavior.

## 3. Development Workflow

Every implementation task should follow this lifecycle:

1. Identify the requirement or problem.
2. Create or select a GitHub issue.
3. Define acceptance criteria.
4. Evaluate technical design where necessary.
5. Create a short-lived development branch.
6. Implement the changes.
7. Write or update automated tests.
8. Execute local quality checks.
9. Stage intended changes and run `make secrets-check`.
10. Commit and push only after credential scanning succeeds.
11. Open a pull request.
12. Complete automated validation and code review, including GitGuardian.
13. Address review feedback.
14. Merge into main.
15. Verify post-merge CI and deployment when applicable.

## 4. Branching Strategy

The project follows trunk-based development.

The main branch represents the primary integration branch and should remain releasable.

Development branches shall be short-lived and focused on a single concern.

### Branch naming conventions

| Prefix | Purpose | Example |
|---|---|---|
| feat/ | New functionality | feat/api-client |
| fix/ | Bug fixes | fix/request-timeout |
| chore/ | Maintenance | chore/project-foundations |
| docs/ | Documentation | docs/system-architecture |
| refactor/ | Code restructuring | refactor/fleet-management |
| test/ | Testing improvements | test/http-client |
| ci/ | Pipeline changes | ci/go-validation |
| perf/ | Performance improvements | perf/mission-scheduler |

Permanent branches representing deployment environments shall not be introduced.

Development, testing, staging and production environments shall be managed through deployment configuration and artifact promotion.

## 5. Commit Conventions

The project follows Conventional Commits.

Commit messages should describe a focused and meaningful change.

Format:

```
type(scope): description
```

### Examples

```
feat(client): implement authenticated HTTP requests
fix(navigation): handle invalid waypoint responses
docs(architecture): document module boundaries
test(client): cover authentication failures
chore(repo): configure project foundations
ci(go): add automated validation workflow
refactor(fleet): simplify ship state handling
```

Breaking changes shall be explicitly documented.

Commits shall not contain unrelated changes, credentials or generated build artifacts.

## 6. Go Coding Standards

### Formatting

All Go source code shall be formatted using gofmt.

### Naming

- Use meaningful and concise identifiers.
- Follow standard Go naming conventions.
- Prefer short package names that describe their responsibilities.
- Avoid redundant naming and unnecessary abbreviations.

### Error Handling

- Handle errors explicitly.
- Wrap errors with meaningful context where appropriate.
- Preserve error chains when callers need to inspect underlying errors.
- Avoid silently discarding errors.
- Avoid panic for expected operational failures.

### Interfaces

- Prefer small, focused interfaces.
- Define interfaces where abstraction provides meaningful value.
- Generally define interfaces in consuming packages.
- Avoid speculative abstractions.

### Concurrency

- Ensure goroutines have a clear lifecycle.
- Support cancellation for long-running operations.
- Protect shared mutable state.
- Bound concurrent workloads.
- Avoid goroutine leaks.
- Document non-obvious synchronization decisions.

### Dependency Management

Prefer the Go standard library whenever it satisfies the requirements.

Third-party dependencies shall be evaluated for maintenance, security, functionality and operational complexity.

## 7. Testing Standards

Changes shall include appropriate automated tests.

Testing may include:

- Unit tests.
- Table-driven tests.
- HTTP integration tests.
- Infrastructure integration tests.
- End-to-end tests.
- Concurrency tests.
- Performance benchmarks.
- Reliability and security tests.

External API behavior should be simulated using controlled test servers where appropriate.

Automated tests must not unintentionally modify live SpaceTraders game state.

Tests should be deterministic, isolated and reproducible.

## 8. Local Quality Checks

The project Makefile provides a standardized interface for local
development and continuous integration.

Before opening a pull request, contributors shall execute:

```bash
make check
```

This command executes the following quality gates sequentially:

1. Formatting validation (`make fmt-check`).
2. Static analysis (`make vet`).
3. Automated testing (`make test`).
4. Race detection (`make race`).
5. Application compilation (`make build`).

All quality gates must pass before changes are submitted for review.

Additional development commands include:

- `make help` — Display available commands.
- `make fmt` — Format Go source files.
- `make run` — Execute the application.
- `make coverage` — Generate coverage reports.
- `make clean` — Remove generated artifacts.

GitHub Actions executes the same individual Makefile targets to
maintain consistency between local and CI validation.

Additional checks may be introduced as the project evolves:

- Dependency vulnerability scanning with govulncheck.
- Extended static analysis.
- Container vulnerability scanning.
- Integration tests.
- Performance benchmarks.

Generated binaries, coverage reports and sensitive configuration
must not be committed to version control.

### Credential scanning

Install Gitleaks before executing security scans. On macOS, use `brew install gitleaks` if needed.

After staging intended changes and before committing, contributors shall run:

```bash
make secrets-check
```

Potential credential findings must be investigated and resolved before committing or pushing. If staged changes are modified after scanning, repeat the check.

Contributors may audit reachable Git history using:

```bash
make secrets-history
```

Fetch remote references before auditing when necessary. Security commands redact detected secret values in logs and standard output and fail explicitly if the scanner is unavailable. Review output before sharing it and never disclose actual credentials.

Local scanning is a required contributor procedure but is manually invoked, not enforced by a Git hook. Gitleaks is not required for ordinary Go quality gates. GitGuardian provides an additional required remote security check; local scanning does not replace it. A clean scan does not guarantee the absence of all secrets.

## 9. Pull Request Standards

Pull requests shall be focused, understandable and independently reviewable.

Each pull request should include:

- A concise title.
- A description of the problem.
- A summary of the implementation.
- Related GitHub issues.
- Relevant requirement identifiers.
- Testing evidence.
- Architectural or operational considerations.
- Breaking changes, if applicable.
- Known limitations.

Large changes should be divided into smaller pull requests where practical.

Pull requests shall not be merged when required automated checks fail.

Human review should be required where available. For solo development, a documented self-review supplemented by automated checks and technical review shall be used until additional maintainers are available.

## 10. Code Review Standards

Reviews shall evaluate:

- Functional correctness.
- Acceptance criteria.
- Idiomatic Go.
- Readability and maintainability.
- Error handling.
- Security.
- Concurrency safety.
- Resource management.
- Test quality.
- Architectural consistency.
- Operational impact.

Review feedback should be constructive, specific and supported by technical reasoning.

## 11. Security Standards

- Never commit credentials or authentication tokens.
- Never expose sensitive information in application logs.
- Use approved secret management mechanisms.
- Follow the principle of least privilege.
- Validate external and operator-provided input.
- Use secure network communication.
- Scan dependencies and deployment artifacts for vulnerabilities.
- Rotate credentials immediately when exposure is suspected.
- Scan staged changes before committing and investigate potential findings.
- Keep real environment files untracked; commit only non-sensitive examples.
- Never bypass required security checks.

Live credentials shall not be required for ordinary automated tests.

## 12. Documentation Standards

Documentation shall evolve alongside implementation.

Contributors shall update relevant documentation when changes affect:

- Application behavior.
- Configuration.
- Public interfaces.
- Architecture.
- Deployment procedures.
- Operational behavior.
- Security requirements.

Significant architectural decisions shall be recorded in the ADR directory.

Architecture diagrams shall be maintained alongside their editable source files.

Planned capabilities shall be clearly distinguished from implemented capabilities.

## 13. Continuous Integration

Continuous integration shall validate contributions through automated checks.

The pipeline shall progressively include:

- Go formatting validation.
- Static analysis.
- Unit testing.
- Race detection.
- Build verification.
- Dependency vulnerability scanning.
- Integration testing.
- Container image scanning.

The existing Go Quality Gates workflow uses the Makefile targets. GitGuardian provides a separate required pull request credential check. Dependency vulnerability scanning, integration testing and container image scanning remain planned as applicable.

Required checks shall complete successfully before merging into main.

## 14. Continuous Delivery

The project follows build-once, deploy-many principles.

Release artifacts shall be immutable and promoted between environments without rebuilding application code.

Environment-specific settings shall be supplied through external configuration.

Production deployments shall require appropriate validation and approval.

Deployment and rollback procedures shall be documented.

## 15. Definition of Done

A contribution is complete when all applicable conditions are satisfied:

- Acceptance criteria are met.
- Implementation is correct and maintainable.
- Relevant automated tests pass.
- Formatting and static analysis checks pass.
- Security requirements are satisfied, including staged credential scanning and required remote checks.
- Documentation is updated.
- Significant architectural decisions are recorded.
- Review feedback is addressed.
- Required CI checks pass.
- Changes are merged into main.
- Deployment is verified when applicable.

Completion shall be supported by evidence rather than assumptions.

## 16. Learning and Engineering Culture

Galactic Mission Control is both a software engineering project and an opportunity to develop advanced engineering expertise.

Contributors should strive to understand:

- Why a solution works.
- Which alternatives were considered.
- Which trade-offs were accepted.
- How failures are handled.
- How behavior can be tested.
- How the system can be operated reliably.

The objective is not merely to produce working software, but to develop the ability to design, implement, review and operate high-quality software independently.

---

## Related Documentation

- [Requirements Specification](docs/REQUIREMENTS.md)
- [System Architecture](docs/ARCHITECTURE.md)
- [Engineering Roadmap](docs/ROADMAP.md)
- [Architecture Decision Records](docs/adr/)
