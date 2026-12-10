<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/orqlet-logo-dark.svg">
    <source media="(prefers-color-scheme: light)" srcset="docs/orqlet-logo.svg">
    <img src="docs/orqlet-logo.svg" alt="Orqlet" width="280">
  </picture>
</p>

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
- **Inbound MCP:** a deterministic, read-only operations interface in the initial deployment. The public contract uses Orqlet or generic names rather than engine-specific tools or resource URIs. Avoid duplicating A2A task operations.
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

### Centralized secrets (optional)

Each Orqlet can pull secrets from an external, centrally managed Key Vault using its own workload identity or scoped bootstrap credential supplied at deployment. Git stores only secret references, not secret values.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/diagrams/secrets-dark.svg">
  <source media="(prefers-color-scheme: light)" srcset="docs/diagrams/secrets-light.svg">
  <img alt="Pull-based secret resolution: Orqlet authenticates to the Key Vault at workflow startup, retrieves authorized secrets and supplies them only to trusted workflow steps" src="docs/diagrams/secrets-light.svg">
</picture>

The trusted workflow runtime resolves referenced secrets at run time and supplies them only to authorized consumers. Agent subprocesses must not have direct access to the vault or its bootstrap credentials; use mediated MCP capabilities for external service access. Central rotation takes effect on subsequent secret resolutions. The Key Vault is an optional infrastructure dependency, independent of the Orqlet deployment lifecycle and the MCP/A2A application interfaces. Reuse native secret providers rather than building a custom secret service.

This is a target design; external vault integration and execution isolation remain to be validated.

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

Early-stage proof of concept: one Orqlet container built from pinned upstream Dagu main, a dummy echo workflow and native A2A 1.0, MCP and UI. No custom gateway, proxy, LLM or application server.

### Run locally

Optionally copy `.env.example` to `.env` and set `ORQLET_ADMIN_USERNAME` and
`ORQLET_ADMIN_PASSWORD` (generate a unique password with `openssl rand -hex 32`)
before first startup. Both values must be set to provision the initial
administrator. Initialization only occurs when the persistent user store is
empty; later changes to `.env` do not modify existing accounts. Keep `.env`
private and do not commit it. Without credentials, use the native UI setup page.

```sh
docker compose up --build -d
```

All native interfaces share the Orqlet HTTP listener:

| Surface | Endpoint |
| --- | --- |
| UI / administration | `http://127.0.0.1:8080/` |
| A2A 1.0 | `http://127.0.0.1:8080/a2a/agents/orqlet` |
| Agent Card | `http://127.0.0.1:8080/a2a/agents/orqlet/.well-known/agent-card.json` |
| MCP (Streamable HTTP) | `http://127.0.0.1:8080/mcp` |

Open the UI to sign in (or create the administrator if not provisioned) and create scoped service-account API keys: A2A-only with the operator role, MCP-only with the viewer role for read-only access. Use native credentials, metadata and tool names unchanged. The native MCP server supports its full tool catalog subject to credential permissions.

The listener binds to localhost by default. To expose it on another network, set `ORQLET_BIND` and `ORQLET_URL` (the reachable origin used in the Agent Card), terminate HTTPS at the deployment boundary, and restrict UI and REST access there if required. The single listener does not isolate the UI from protocol clients at the network level. Do not send bearer credentials over untrusted cleartext connections.

CI builds the pinned upstream image, starts the Compose deployment with fresh state, provisions temporary scoped credentials, and uses the official [A2A Go SDK](https://github.com/a2aproject/a2a-go) and [MCP Go SDK](https://github.com/modelcontextprotocol/go-sdk) to test agent discovery, message submission, task completion, workflow listing and credential scope isolation. To run the same tests locally:

```sh
ORQLET_API_KEY=your-a2a-key ORQLET_MCP_KEY=your-mcp-key go test -mod=mod -v -count=1 ./tests/e2e
```

The Orqlet container runtime comes entirely from upstream. Go is used for tests and the optional host-side TUI.

### Local TUI

From a source checkout with Go, Docker Compose and [Task](https://taskfile.dev/) installed:

```sh
task
```

Or run `go run -mod=mod ./cmd/orqlet-tui` directly. `orqlet-tui.yaml` selects the Compose files; the default uses the pinned development build and localhost only. Use a local Docker context. To use a released image instead, remove `compose.override.yaml` from the configuration list and set `ORQLET_VERSION` to an available release tag.

Use arrow keys to select a running instance, `n` to spawn a new instance (enter a name and unused port, e.g. `builder 8081`), `r` to refresh, `i` to send an A2A message, `k` to enter an existing instance’s scoped A2A key for this session, and `q` to quit. Page Up/Down scrolls the latest response. Each send is a new A2A request; no conversation history is persisted. Quitting does not stop containers or cancel remote tasks.

Spawn creates a separate Compose project and volume, with the shared read-only DAG definitions. It provisions the initial administrator and an A2A-only operator key through Dagu’s native management API. Recovery credentials and the key are stored in the ignored `.orqlet-tui/` directory (private files); keep it private. If provisioning fails, the project and recovery credentials are retained for manual recovery through the UI. Use `k` for a replacement scoped key if needed. No automatic deletion or credential rotation is performed.

The TUI lists running Compose `orqlet` services with a local IPv4 published port. To stop a spawned project, use Docker Compose directly, e.g. `docker compose -p orqlet-builder down` (retains data). Choose a different name for a new instance rather than bootstrapping over existing data. The TUI is not included in the container or release bundle.

## Versioning and releases

Git tags are the single source of release versions. After CI is green and the PR is merged:

```sh
git checkout main
git pull --ff-only
git tag -a v0.1.0 -m "Orqlet v0.1.0"
git push origin v0.1.0
```

Stable SemVer tags trigger the same end-to-end verification as CI. Only if it passes, the workflow publishes the exact tested Linux/amd64 image to GHCR: `ghcr.io/tbrandenburg/orqlet:v0.1.0`.

It then creates a GitHub Release with generated notes, upstream source and an `orqlet-v0.1.0.tar.gz` deployment bundle (Compose, example workflows, `.env.example` and a non-secret version setting). Extract the bundle, optionally add the initial administrator credentials to the included `.env` without replacing its version setting, and run:

```sh
docker compose pull
docker compose up -d
```

No local builds are required for released images. The GHCR package must be public for anonymous pulls, or users must authenticate to GHCR. Source checkouts include `compose.override.yaml` for local builds; release bundles omit it. Orqlet's release version is the image tag; upstream protocol metadata remains unchanged. No mutable latest alias or release framework.

The image redistributes unmodified upstream Dagu under GPL-3.0-or-later; its source archive and exact revision accompany the release. Orqlet's MIT license does not replace upstream licenses. Review corresponding-source and third-party notice obligations before distribution.

## License

MIT. See [LICENSE](LICENSE).
