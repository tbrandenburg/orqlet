<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/orqlet-logo-dark.svg">
    <source media="(prefers-color-scheme: light)" srcset="docs/orqlet-logo.svg">
    <img src="docs/orqlet-logo.svg" alt="Orqlet" width="280">
  </picture>
</p>

# Orqlet

**Minimal by design. Composable by protocol.**

Orqlet is a lightweight, cloud-agnostic agent distribution in development for autonomous software engineering, building, testing and automation, composed of open-source products.

## Core principles

- KISS and YAGNI: keep the composition simple; add capabilities only when needed.
- OSS first: prefer upstream products, images and native configuration over custom code.
- GitOps: each Orqlet is driven by a version-controlled agent definition; Git is the source of truth for desired configuration.
- Cloud agnostic: target Docker and Kubernetes without mandatory proprietary cloud services.
- Protocol native: external application and agent communication exclusively through MCP and A2A; optional authenticated human administration is a separate management-plane exception.
- Isolated execution, least privilege and reproducible deployments.

## Target architecture

The target architecture is workflow-first: deterministic orchestration handles state, retries and verification; agents reason when needed. The proof of concept uses Dagu as its workflow engine.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/diagrams/architecture-dark.svg">
  <source media="(prefers-color-scheme: light)" srcset="docs/diagrams/architecture-light.svg">
  <img alt="Orqlet workflow-first architecture, A2A and MCP protocol boundaries, and optional Dagu Web UI" src="docs/diagrams/architecture-light.svg">
</picture>

- **Inbound A2A:** conversation, task delegation and results.
- **Inbound MCP:** initially read-only operations, with generic public tool/resource names rather than engine-specific contracts. Do not duplicate A2A task operations.
- **Internal MCP gateway:** mediates external capabilities for workflows and agents, including multiple upstream gateways.
- **Outbound A2A (optional):** delegation to remote agents.
- **Dagu Web UI (optional):** native administration, separate from application interfaces.

### Optional human administration

Reuse Dagu's [native Web UI](https://docs.dagu.sh/overview/web-ui) for workflows, schedules, logs, retries, runtime profiles and [local secrets](https://docs.dagu.sh/web-ui/secrets). Keep it private by default; require HTTPS, authentication, scoped roles and restricted administrative network access. Neither the UI nor its API may bypass the MCP/A2A boundary for agents.

## Fleet orchestration

Orqlet can operate independently or as one of many autonomous execution units coordinated by an optional external durable layer.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/diagrams/fleet-dark.svg">
  <source media="(prefers-color-scheme: light)" srcset="docs/diagrams/fleet-light.svg">
  <img alt="Optional durable A2A fleet orchestration with a GitOps-managed agent repository for each independent Orqlet instance" src="docs/diagrams/fleet-light.svg">
</picture>

- **[Agentiplex](https://github.com/tbrandenburg/agentiplex):** durable agent discovery, messaging and shared coordination state.
- **[Temporal](https://temporal.io/) or equivalent:** durable cross-agent workflows, timers, retries and recovery via A2A.
- **A2A:** skill discovery, delegation, task status, cancellation and results.

The external layer coordinates; each Orqlet owns local execution and task state. Persist task identifiers and correlate retries to avoid duplicate side effects; durable messaging alone does not guarantee exactly-once execution. Agentiplex and Temporal are optional, illustrative integrations, not validated deployments.

### Fleet management (optional)

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/diagrams/fleet-management-dark.svg">
  <source media="(prefers-color-scheme: light)" srcset="docs/diagrams/fleet-management-light.svg">
  <img alt="Optional management plane: administrators manage the fleet and Key Vault through native interfaces; independent Orqlets pull authorized secrets and coordinate separately over A2A" src="docs/diagrams/fleet-management-light.svg">
</picture>

A separate management plane can manage all Orqlet instances through Docker or Kubernetes: provision, monitor, upgrade, roll back and decommission containers, reconcile GitOps configuration and provision or revoke scoped workload identities. Use native interfaces for individual Orqlets and Key Vault administration (secrets, rotation, access policies and audit). Reuse existing tooling rather than build a custom management server. Fleet management is independent of A2A coordination and is not required for standalone execution.

### GitOps: agent-in-a-repository

Each Orqlet uses a version-controlled agent repository (distinct from repositories it works on), containing identity, instructions, skills, prompts, workflows, subagents, MCP configuration, execution policies, model settings and secret references. Instances may use different repositories or pinned revisions. Secret values and mutable execution state stay outside Git.

An external GitOps mechanism reconciles approved revisions via Docker or Kubernetes and records the applied revision for rollback. Synchronization belongs to the management plane, not agent subprocesses. Reflect persistent administrative configuration changes in Git.

**A2A delegates work; GitOps defines the agent; MCP provides capabilities.**

### Centralized secrets (optional)

Each Orqlet can pull secrets from an external, centrally managed Key Vault using its own workload identity or scoped bootstrap credential supplied at deployment. Git stores only secret references, not secret values.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/diagrams/secrets-dark.svg">
  <source media="(prefers-color-scheme: light)" srcset="docs/diagrams/secrets-light.svg">
  <img alt="Pull-based secret resolution: Orqlet authenticates to the Key Vault at workflow startup, retrieves authorized secrets and supplies them only to trusted workflow steps" src="docs/diagrams/secrets-light.svg">
</picture>

Only trusted runtime components receive resolved secrets; agents use mediated MCP capabilities and cannot access the vault or bootstrap credentials directly. Central rotation takes effect on subsequent resolutions. Reuse native secret providers. Vault integration, fleet management and execution isolation are target designs, not validated features.

### Shared services (optional)

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/diagrams/extended-architecture-dark.svg">
  <source media="(prefers-color-scheme: light)" srcset="docs/diagrams/extended-architecture-light.svg">
  <img alt="Extended Orqlet architecture: optional fleet management, GitOps, Key Vault, shared session storage, observability, artifact storage, backup, knowledge, model access and identity services, with separate A2A coordination" src="docs/diagrams/extended-architecture-light.svg">
</picture>

Keep workflow and A2A task state instance-local. Optional shared services provide portable conversation context, observability (logs, metrics and traces), artifact storage and backup. Knowledge stores, model gateways and identity providers may be added when needed. Use scoped access and MCP for agent-facing capabilities; telemetry must exclude secrets and should not block execution. Shared conversation context does not imply portable in-flight workflows. These integrations are target designs, not validated features.

## Message execution

An A2A message starts a workflow: agents reason as needed, deterministic steps verify results, and the workflow persists the response and artifacts before completion. Build/test workflows need no model; final LLM synthesis is optional.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/diagrams/sequence-dark.svg">
  <source media="(prefers-color-scheme: light)" srcset="docs/diagrams/sequence-light.svg">
  <img alt="Asynchronous A2A SendMessage sequence from durable task acceptance to final task response" src="docs/diagrams/sequence-light.svg">
</picture>

Chat may use a blocking response. Durable task acceptance, task-to-run mapping and retry idempotency require validation.

## Resilience

A2A handling must not require an LLM. If the model fails, retry reasoning within a bounded budget while independent deterministic work continues. If the workflow backend fails, return a protocol error rather than acknowledge unrecorded work.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/diagrams/resilience-dark.svg">
  <source media="(prefers-color-scheme: light)" srcset="docs/diagrams/resilience-light.svg">
  <img alt="Graceful degradation during LLM and workflow engine outages" src="docs/diagrams/resilience-light.svg">
</picture>

Independent A2A responsiveness during backend failure requires a separate failure boundary; Dagu's native UI is not one. Validate native A2A behavior, durable state, retries and MCP-mediated model access.

## Project status

Early-stage proof of concept: one Linux/amd64 Orqlet container extends the official [Dagu v2.30.1](https://github.com/dagucloud/dagu/releases/tag/v2.30.1) container image with [OpenCode v2.5.1](https://github.com/anomalyco/opencode/releases/tag/v2.5.1). Native A2A messages trigger Dagu's built-in `harness.run` action with managed OpenCode and return the assistant text as a workflow result; MCP and UI remain native. No custom application server.

### Run locally

Optionally copy `.env.example` to `.env` and set both `ORQLET_ADMIN_USERNAME` and `ORQLET_ADMIN_PASSWORD` (generate with `openssl rand -hex 32`). These provision an administrator only when the persistent user store is empty; later changes do not update accounts. Keep `.env` private and uncommitted. Otherwise, use the native UI setup page.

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

Sign in and create scoped service-account keys: A2A-only/operator and MCP-only/viewer. Use native credentials, metadata and tool names unchanged; MCP exposes its native catalog subject to permissions.

The listener defaults to localhost. For remote access, set `ORQLET_BIND` and `ORQLET_URL` (the Agent Card origin), terminate HTTPS at the deployment boundary and restrict UI/REST access there as needed; the shared listener does not isolate interfaces. Never send bearer credentials over untrusted cleartext.

Browser-based A2A or MCP clients (for example [agentilogue](https://github.com/tbrandenburg/agentilogue)) send an `Origin` header, and cross-origin requests are denied by default. Set `ORQLET_CORS_ORIGINS` to a comma-separated list of exact client origins (for example `http://127.0.0.1:3100`) to allow them; avoid `*`. Non-browser clients are unaffected.

CI tests the image with a deterministic test-only DAG, fresh state and scoped credentials using the official [A2A](https://github.com/a2aproject/a2a-go) and [MCP](https://github.com/modelcontextprotocol/go-sdk) Go SDKs: discovery, tasks, workflow listing and credential scope isolation. CI also invokes the real OpenCode DAG over A2A and checks background service reuse. A separate live conversation test checks same-session recall, subject and context separation, container replacement, concurrent follow-ups and originating-run deletion. Both live results are reported separately and are non-blocking because free inference may be unavailable; the live conversation result must pass before closing #19. Test the real workflow locally:

```sh
ORQLET_LIVE_INFERENCE=1 ORQLET_API_KEY=your-a2a-key ORQLET_MCP_KEY=your-mcp-key go test -mod=mod -v -count=1 ./tests/e2e
```

OpenCode chooses its own default model, with no configured model or provider API key. A fresh unauthenticated deployment depends on upstream free inference availability. Dagu starts and reuses a private managed OpenCode server on demand, with native agent timelines and session handling. Each A2A message is a distinct Dagu task; follow-ups using the same `contextId` and authenticated Dagu subject continue the same managed OpenCode session (`session:`, `fork: false`). The read-only resolver uses Dagu v2.30.1 run records, including the authenticated `triggerSubject`, rather than a second mapping database. The native session and run records are stored in the instance's existing volume; a replacement container must mount that same volume and retain the same working directory. Manual runs without an A2A context remain independent. One running turn per instance is permitted; a follow-up to a waiting turn fails until it is resolved.

Conversation retention follows the originating DAG run (30 days by default, configurable via native Dagu retention). Removing that run also removes the Dagu-owned OpenCode session. If continuation records remain, the resolver fails closed rather than replacing that session; if all records have expired, the context is indistinguishable from a new one. Use a new context after expiration or ambiguity. Do not remove the originating run or the volume if you need that conversation. The resolver is coupled to the pinned Dagu v2.30.1 status-file format and scans the instance's Orqlet run history; revalidate its tests before upgrading Dagu. This is correlation isolation, not a sandbox between untrusted users. OpenCode runs as Dagu's runtime user; no custom tool permissions or agent isolation are configured. Use only trusted prompts in local development. Go is used for tests and the optional host-side TUI; the resolver uses Bash and jq already present in the base image.

### Local TUI

From a source checkout with Go, Docker Compose and [Task](https://taskfile.dev/) installed:

```sh
task
```

Or run `go run -mod=mod ./cmd/orqlet-tui` directly. `orqlet-tui.yaml` selects the Compose files; the default uses the pinned development build and localhost only. Use a local Docker context. To use a released image instead, remove `compose.override.yaml` from the configuration list and set `ORQLET_VERSION` to an available release tag.

Use arrow keys to select an instance, `n` to spawn (name and unused port, e.g. `builder 8081`), `r` to refresh, `i` to send an A2A message, `k` to enter a scoped A2A key for the session, and `q` to quit. Page Up/Down scrolls the response. The TUI currently sends independent messages (it does not reuse the returned A2A context ID); quitting does not stop containers or cancel tasks.

Spawn creates a separate Compose project and volume and shares read-only DAGs. It uses both administrator credentials from the resolved Compose environment (`.env` or shell overrides), or generates an individual `orqlet-admin` password if both are empty. Setting only one is an error. Reusing an administrator password is convenient for local development but unique credentials are safer. Each instance still gets its own scoped A2A operator key via Dagu's native API. Existing accounts are unchanged. Keep the ignored `.orqlet-tui/` credential files private. Failed provisioning retains the project and recovery credentials for manual recovery; use `k` to replace a scoped key. Deletion and rotation are manual.

The TUI discovers running local IPv4-published Compose `orqlet` services. Stop an instance with `docker compose -p orqlet-builder down` (retains data). Use a new name rather than bootstrap over existing data. The TUI is not bundled in the container or release.

## Versioning and releases

Git tags are the single source of release versions. After CI is green and the PR is merged:

```sh
git checkout main
git pull --ff-only
git tag -a v0.1.0 -m "Orqlet v0.1.0"
git push origin v0.1.0
```

Stable SemVer tags publish only after CI-equivalent verification: the exact tested Linux/amd64 image (`ghcr.io/tbrandenburg/orqlet:v0.1.0`), a GitHub Release with generated notes and upstream source, and a deployment bundle (`orqlet-v0.1.0.tar.gz`) containing Compose, example workflows, `.env.example` and the non-secret version setting. Extract the bundle and optionally add administrator credentials to its `.env`, preserving the version setting:

```sh
docker compose pull
docker compose up -d
```

Released images require no local build; GHCR must allow anonymous pulls or users must authenticate. Source builds require Docker Compose and pull the official Dagu 2.30.1 image by its immutable manifest digest; no upstream source build or build-only Compose service is needed. Only source checkouts include `compose.override.yaml` for builds. The image tag defines Orqlet's release version; upstream protocol metadata is unchanged. No mutable latest alias.

The image redistributes the official unmodified Dagu v2.30.1 image under GPL-3.0-or-later, pinned by digest, with the corresponding exact source revision and archive, and OpenCode v2.5.1 under MIT with its license included. Orqlet's MIT license does not replace upstream licenses; review corresponding-source and third-party notice obligations before distribution.

## License

MIT. See [LICENSE](LICENSE).
