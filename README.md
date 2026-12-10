# Orqlet

**Minimal by design. Composable by protocol.**

Orqlet is a planned lightweight, cloud-agnostic agent distribution composed of selected open-source products for autonomous software engineering, building, testing and automation.

## Core principles

- KISS and YAGNI: keep the composition simple; add capabilities only when needed.
- OSS first: prefer upstream products, images and native configuration over custom code.
- GitOps: each Orqlet is driven by a version-controlled agent definition; Git is the source of truth for desired configuration.
- Cloud agnostic: target Docker and Kubernetes without mandatory proprietary cloud services.
- Protocol native: external application and agent communication exclusively through MCP and A2A; optional authenticated human administration is a separate management-plane exception.
- Isolated execution, least privilege and reproducible deployments.

## Target architecture

The proposed design is workflow-first: deterministic orchestration manages execution state, retries and verification; the main agent and subagents provide probabilistic reasoning when needed. The initial proof of concept uses Dagu as its workflow engine.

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

## Fleet orchestration

Orqlet can operate independently or as one of many autonomous execution units coordinated by an optional external durable layer.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/diagrams/fleet-dark.svg">
  <source media="(prefers-color-scheme: light)" srcset="docs/diagrams/fleet-light.svg">
  <img alt="Optional durable A2A fleet orchestration with a GitOps-managed agent repository for each independent Orqlet instance" src="docs/diagrams/fleet-light.svg">
</picture>

- **[Agentiplex](https://github.com/tbrandenburg/agentiplex):** durable agent middleware for discovery, messaging, shared coordination state and collaboration between independent agents.
- **[Temporal](https://temporal.io/) or an equivalent durable workflow engine:** cross-Orqlet process orchestration, timers, retries and recovery through A2A client activities or an appropriate adapter.
- **A2A:** the boundary for skill discovery, delegation, task status, cancellation and result retrieval. The upper layer does not need access to Orqlet's internal workflow engine, MCP gateway or administrative UI.
- **Each Orqlet:** owns local execution, agent reasoning, deterministic build/test steps, task state and mediated access to its MCP capabilities.

The external layer owns cross-agent coordination; each Orqlet owns local execution. Persist task identifiers and correlate retries with existing tasks to avoid duplicate side effects. Durable messaging or workflow replay alone does not guarantee exactly-once execution. Docker or Kubernetes remains responsible for infrastructure lifecycle management.

Agentiplex and Temporal are illustrative alternatives, not required dependencies. Their integration with Orqlet is a target design, not an implemented or validated deployment.

### GitOps: agent-in-a-repository

Each Orqlet is driven by a declarative, version-controlled agent repository that defines its desired behavior and configuration independently of the runtime distribution. Different instances can use different repositories or pinned revisions of a shared definition.

An agent repository may contain identity and role instructions, skills, prompts, workflow definitions, subagent definitions, MCP gateway configuration, execution policies, model configuration and references to secrets. Actual secret values and mutable execution state remain outside Git. The agent definition repository is distinct from repositories the agent works on as part of engineering tasks.

An external GitOps deployment mechanism reconciles approved Git revisions into each Orqlet's runtime configuration, using standard Docker or Kubernetes mechanisms. Record the applied revision for reproducibility and rollback. Repository synchronization belongs to the management plane; it does not grant agent subprocesses direct Git or network access. Runtime changes made through the optional administrative UI should be reflected in Git before becoming lasting desired configuration.

**A2A delegates work; GitOps defines the agent; MCP provides capabilities.** The durable fleet coordination layer remains independent of the GitOps mechanism. No particular repository schema, reconciler or additional infrastructure is prescribed until needed.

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

Early-stage proof of concept: one Dagu container, a dummy echo workflow published through native A2A 1.0, and the native UI. The diagrams describe target behavior beyond this minimal deployment.

### Run locally

```sh
docker compose up --build -d
```

Open http://127.0.0.1:8080 to create the administrator and an A2A-only service-account API key (operator role). The A2A endpoint is `http://127.0.0.1:8080/a2a/agents/orqlet`; append `/.well-known/agent-card.json` for authenticated discovery. Both interfaces share the upstream HTTP listener, bound to localhost for this proof of concept.

CI builds the pinned Dagu main revision, starts the Compose service with fresh state, provisions temporary credentials and uses the official [A2A Go SDK](https://github.com/a2aproject/a2a-go) to discover the agent, submit a message, poll the task and verify its output artifact. To run the same test locally after creating a key:

```sh
cd tests/e2e
ORQLET_API_KEY=your-key go test -mod=mod -v -count=1 .
```

No LLM, MCP gateway, proxy, or custom server is required. A deployment requiring separate network access for the UI must enforce that boundary separately.

## License

MIT. See [LICENSE](LICENSE).
