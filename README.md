# Orqlet

**Minimal by design. Composable by protocol.**

Orqlet is a planned lightweight, cloud-agnostic agent distribution composed of selected open-source products for autonomous software engineering, building, testing and automation.

## Core principles

- KISS and YAGNI: keep the composition simple; add capabilities only when needed.
- OSS first: prefer upstream products, images and native configuration over custom code.
- Cloud agnostic: target Docker and Kubernetes without mandatory proprietary cloud services.
- Protocol native: external application and agent communication exclusively through MCP and A2A; optional authenticated human administration is a separate management-plane exception.
- Isolated execution, least privilege and reproducible deployments.

## Target architecture

The proposed design is workflow-first: deterministic orchestration manages execution state, retries and verification; the main agent and subagents provide probabilistic reasoning when needed. Dagu is a candidate workflow engine, not a selected dependency.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/diagrams/architecture-dark.svg">
  <source media="(prefers-color-scheme: light)" srcset="docs/diagrams/architecture-light.svg">
  <img alt="Orqlet workflow-first architecture, A2A and MCP protocol boundaries, and optional Dagu Web UI" src="docs/diagrams/architecture-light.svg">
</picture>

- **Inbound A2A:** the agent interface for conversation, task delegation and results.
- **Inbound MCP (optional):** a separate, deterministic operations interface, initially read-only if needed. Avoid duplicating A2A task operations.
- **Internal MCP gateway:** mediates access to external capabilities for workflows and agent subprocesses, including multiple upstream MCP gateways.
- **Outbound A2A (optional):** delegates objectives to remote agents.

- **Dagu Web UI (optional):** native human administration over HTTPS, separate from the A2A and MCP application interfaces.

### Optional human administration

If Dagu is selected, its [native Web UI](https://docs.dagu.sh/overview/web-ui) may be exposed explicitly for authorized administrators to maintain workflow definitions and schedules, inspect execution history and logs, start or retry runs, and manage runtime profiles and [secret references](https://docs.dagu.sh/web-ui/secrets), including creating and rotating Dagu-managed secrets where supported. External secret stores remain managed through their own authorized mechanisms.

The UI is private by default and is not required for agent execution. Enable access only when needed, with authentication, appropriate role-based permissions, HTTPS and restricted administrative network access. Do not expose the UI or its underlying administrative API to ordinary agent callers. This is an explicit management-plane exception to the MCP/A2A-only application boundary; it must not provide a bypass for agent subprocesses.

Docker or Kubernetes manages the deployment lifecycle. Reuse Dagu's native UI rather than building a custom UI or management API.

## Message execution

An A2A message starts a workflow. The main agent reasons within the workflow, subagents are invoked as needed, and deterministic steps verify results. The workflow persists the final response and artifacts before reporting completion. Explicit build and test workflows do not require a model; final LLM synthesis is optional when structured results suffice.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/diagrams/sequence-dark.svg">
  <source media="(prefers-color-scheme: light)" srcset="docs/diagrams/sequence-light.svg">
  <img alt="Asynchronous A2A SendMessage sequence from durable task acceptance to final task response" src="docs/diagrams/sequence-light.svg">
</picture>

Chat can use the same execution model with a blocking response where appropriate. Task acceptance must be durable; task-to-run mapping and retry idempotency need validation.

## Resilience

A2A protocol handling must not require an LLM. If the model is unavailable, reasoning can retry within a bounded budget while independent deterministic work remains possible. If the workflow backend is unavailable, the A2A adapter should return an accurate protocol error rather than acknowledge unrecorded work or fabricate status.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/diagrams/resilience-dark.svg">
  <source media="(prefers-color-scheme: light)" srcset="docs/diagrams/resilience-light.svg">
  <img alt="Graceful degradation during LLM and workflow engine outages" src="docs/diagrams/resilience-light.svg">
</picture>

Independent A2A responsiveness during workflow engine failure requires a separate failure boundary. The optional Dagu Web UI depends on its server and is not an independent availability mechanism. Native A2A support, durable state, retry behavior and MCP-mediated model access must be validated against the selected OSS products.

## Project status

Early-stage planning. Docker Compose is the initial deployment target. `compose.yaml` is intentionally empty until OSS components are selected; there are no services to deploy yet. The diagrams describe target behavior, not implemented functionality.

## License

MIT. See [LICENSE](LICENSE).
