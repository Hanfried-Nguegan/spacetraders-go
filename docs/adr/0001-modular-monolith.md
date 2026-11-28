# ADR-0001: Adopt a Modular Monolith Architecture

| Metadata | Value |
|---|---|
| ID | ADR-0001 |
| Status | Accepted |
| Date | 2026-11-28 |
| Decision Maker | Hanfried |
| Related Requirements | NFR-02, NFR-04, NFR-06, NFR-07, NFR-08 |

## 1. Context

Galactic Mission Control is an autonomous fleet management platform for the SpaceTraders universe, implemented primarily in Go.

The project is in its initial development phase. Business requirements, operational workloads and system boundaries will evolve as functionality is introduced.

The long-term vision includes autonomous fleet operations, mission scheduling, trading, resource management, persistent application state, observability and cloud-native deployment.

Introducing a distributed architecture at this stage would increase operational complexity before the application has established stable business capabilities or demonstrated independent scaling requirements.

An architectural approach is therefore required that supports incremental development, clear component boundaries, automated testing and future evolution.

## 2. Decision

Galactic Mission Control shall initially adopt a modular monolith architecture.

The application shall be developed as a single Go codebase with logically separated modules and initially distributed as a single executable.

Modules shall communicate through explicit in-process interfaces or function calls rather than network-based communication.

Application responsibilities shall be separated into appropriate packages, including configuration, command-line interaction, SpaceTraders API integration and fleet management.

Additional modules shall be introduced incrementally as required.

The architecture shall support future service extraction without requiring premature distribution.

## 3. Decision Drivers

- Maintain development simplicity.
- Minimize initial operational complexity.
- Establish clear business and technical boundaries.
- Support independent testing of application behavior.
- Enable incremental feature delivery.
- Prioritize idiomatic Go.
- Reduce unnecessary infrastructure dependencies.
- Maintain deployment reproducibility.
- Preserve future architectural flexibility.

## 4. Alternatives Considered

### Alternative A — Unstructured Monolith

Implement all functionality within a single package or tightly coupled application structure.

Advantages:

- Minimal initial setup.
- Rapid early experimentation.
- Simple deployment.

Disadvantages:

- Increasing coupling as functionality grows.
- Poor separation of responsibilities.
- Reduced testability.
- Difficult long-term maintenance.
- Higher potential refactoring costs.

Decision: Rejected as the long-term architectural approach.

### Alternative B — Modular Monolith

Implement logically separated modules within a single deployable application.

Advantages:

- Clear component responsibilities.
- Simple deployment and operational model.
- In-process communication.
- Reduced infrastructure requirements.
- Improved testability.
- Incremental architectural evolution.
- Lower initial development complexity.

Disadvantages:

- Modules cannot initially be deployed independently.
- Scaling generally applies to the entire application.
- Process-level failures may affect multiple modules.
- Module boundaries require engineering discipline.

Decision: Selected.

### Alternative C — Microservices

Implement independently deployable services for fleet management, navigation, mining, trading and mission scheduling.

Advantages:

- Independent deployment.
- Independent scaling.
- Potential failure isolation.
- Explicit network service boundaries.

Disadvantages:

- Increased infrastructure requirements.
- Distributed communication failures.
- Additional deployment and monitoring complexity.
- Distributed consistency challenges.
- More complicated integration testing.
- Premature service boundaries.
- Higher operational overhead.

Decision: Deferred until justified by measurable requirements or explicitly documented learning objectives.

## 5. Consequences

### Positive Consequences

- Reduced initial operational complexity.
- Faster development of core functionality.
- Simpler local development and debugging.
- Fewer internal network failure modes.
- Easier initial deployment.
- Improved focus on Go and business logic.
- Clear foundation for future architectural evolution.

### Negative Consequences

- Independent module deployment is unavailable initially.
- Horizontal scaling may require additional coordination mechanisms.
- A single application process represents a shared failure boundary.
- Strong package boundaries must be maintained through code review.
- Future service extraction may require refactoring.

## 6. Implementation Guidelines

- Use Go packages to establish explicit responsibilities.
- Keep application-specific packages under the internal directory where appropriate.
- Isolate external SpaceTraders API communication.
- Avoid circular dependencies.
- Prefer composition and focused interfaces.
- Introduce abstractions only when justified.
- Keep infrastructure concerns separate from business decisions.
- Test modules independently where practical.
- Introduce concurrency with explicit lifecycle and synchronization guarantees.
- Avoid speculative microservice boundaries.

## 7. Conditions for Revisiting the Decision

This decision may be reconsidered when one or more of the following conditions are demonstrated:

- A component requires independent scaling.
- Independent deployment provides measurable operational benefits.
- A component requires stronger failure isolation.
- Resource utilization differs significantly between workloads.
- Existing module boundaries have stabilized.
- Distributed processing is required to satisfy functional or non-functional requirements.
- A distributed systems learning objective has been explicitly documented.
- Operational readiness exists to support additional services.

Service extraction shall require an additional Architecture Decision Record documenting the benefits, costs and accepted trade-offs.

## 8. Validation

The effectiveness of this architectural decision shall be evaluated through:

- Code review.
- Automated testing.
- Package dependency analysis.
- Build and deployment verification.
- Application profiling.
- Maintainability assessments.
- Operational measurements as the application evolves.

## 9. Related Documentation

- [Requirements Specification](../REQUIREMENTS.md)
- [System Architecture](../ARCHITECTURE.md)
- [Engineering Roadmap](../ROADMAP.md)
- [Contribution Guidelines](../../CONTRIBUTING.md)

---

This decision establishes the initial architectural foundation of Galactic Mission Control. Future architectural changes shall be documented through subsequent ADRs.