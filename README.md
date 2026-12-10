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

Early-stage proof of concept: an upstream Dagu container, a dummy echo workflow published through native A2A 1.0, and a small Orqlet protocol boundary. The native UI and REST API are management-plane only. The diagrams describe target behavior beyond this minimal deployment.

### Run locally

```sh
docker compose up --build -d
```

| Surface | Endpoint |
| --- | --- |
| Public A2A 1.0 | `http://127.0.0.1:8080/a2a/agents/orqlet` |
| Public Agent Card | `http://127.0.0.1:8080/a2a/agents/orqlet/.well-known/agent-card.json` |
| Public MCP (Streamable HTTP) | `http://127.0.0.1:8080/mcp` |
| Private native administration | `http://127.0.0.1:8081/` |

Open the private administration interface to create the administrator and two service-account API keys: A2A-only with the operator role, and MCP-only with the viewer role. For public clients, replace the engine-issued `dagu_` prefix with `orqlet_`, keeping the secret suffix unchanged. The boundary converts the prefix internally; the engine still authenticates and authorizes every request. Never publish the keys.

The public MCP server identifies itself as `orqlet` and initially exposes only `list_workflows`, a read-only projection of the native MCP workflow-list operation. It returns names and suspension state, not engine URIs, internal references, schemas, logs, or administrative tools. The public A2A Agent Card uses a generic Bearer scheme and omits the engine-specific optional extension; task artifacts are passed through unchanged. The public listener does not route the native UI or REST API.

The boundary decouples public protocol names from implementation details; it is not a guarantee of implementation anonymity, and arbitrary workflow outputs or names could disclose the engine. Upstream attribution and licenses remain intact.

Both listeners bind to localhost by default. To expose the application interfaces on another network, set `ORQLET_BIND` and `ORQLET_URL` (the externally reachable origin used in the Agent Card), and terminate HTTPS at the deployment boundary. Keep port 8081 private. Do not expose cleartext bearer credentials over an untrusted network.

CI builds the pinned engine and boundary, starts the Compose deployment with fresh state, provisions temporary scoped credentials, and uses the official [A2A Go SDK](https://github.com/a2aproject/a2a-go) and [MCP Go SDK](https://github.com/modelcontextprotocol/go-sdk) to test discovery, message submission, task completion, workflow listing, public identity and protocol isolation. To run the same tests locally:

```sh
ORQLET_API_KEY=orqlet_... ORQLET_MCP_KEY=orqlet_... go test -mod=mod -v -count=1 ./tests/e2e
```

No LLM, external database, orchestration service, or generic MCP gateway is required. Add public operations only as concrete requirements arise.

## Versioning and releases

Git tags are the single source of release versions. Use stable SemVer tags such as `v0.1.0`. After the PR is merged and CI is green:

```sh
git checkout main
git pull --ff-only
git tag -a v0.1.0 -m "Orqlet v0.1.0"
git push origin v0.1.0
```

A tag triggers the same end-to-end verification as CI. Only if it passes, the workflow publishes the exact tested Linux/amd64 Orqlet image to GHCR: `ghcr.io/tbrandenburg/orqlet:v0.1.0`. There is no separate Orqlet engine package.

It then creates a GitHub Release with generated notes and an `orqlet-v0.1.0.tar.gz` deployment bundle (Compose, example workflows and a non-secret version setting). Extract the bundle and run:

```sh
docker compose pull orqlet
docker compose build engine
docker compose up --no-build --pull never -d
```

The upstream engine is built locally from the pinned main revision because the current upstream release does not include inbound A2A. No Orqlet source checkout or local gateway build is required. The native administrative interface remains on localhost:8081. The Orqlet GHCR package must be public for anonymous pulls, or users must authenticate to GHCR.

Source checkouts include `compose.override.yaml` for local gateway builds; release bundles intentionally omit it. The base Compose file builds the pinned upstream engine in both cases. The public MCP server reports the tag as its version. Untagged development builds report `dev`. Versioned tags only; no mutable `latest` alias or release tooling is needed initially.

The engine is built directly from upstream Dagu under its own GPL-3.0-or-later license, not republished by Orqlet. Release notes identify the exact upstream revision. Orqlet's MIT license does not replace upstream licenses.

## License

MIT. See [LICENSE](LICENSE).
