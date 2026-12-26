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

Early-stage proof of concept: one Linux/amd64 Orqlet container extends a source build of upstream [Dagu main](https://github.com/dagucloud/dagu/tree/main) with [OpenCode v2.5.1](https://github.com/anomalyco/opencode/releases/tag/v2.5.1). Native A2A messages trigger Dagu's built-in `harness.run` action with OpenCode over ACP (local stdio) and return the assistant text as a workflow result; MCP and UI remain native. No custom application server.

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

For manual setup, sign in and create separate A2A-only operator and MCP-only viewer keys. For automatic provisioning on a fresh instance, use Dagu's [configuration-managed accounts](https://github.com/dagucloud/dagu/pull/5239). Set initial admin credentials before exposing the listener so nobody else can claim first setup. Run the following once from a source checkout, before starting the instance.

```sh
(
  set -eu
  umask 077
  mkdir .secrets
  for name in a2a_key mcp_key; do
    key=$(openssl rand -hex 32)
    printf 'dagu_%s\n' "$key" > ".secrets/$name"
    chmod 0444 ".secrets/$name"
  done
)
docker compose -f compose.yaml -f compose.override.yaml -f compose.accounts.yaml up --build -d
```

For a release bundle omit `-f compose.override.yaml` and `--build`. Use the same Compose files and secret directory on every recreation. Keep the parent directory private (0700). Compose mounts individual files so a different container UID can read them. Dagu and OpenCode share that UID. Use trusted workloads only. Keep keys outside Git and supply each client only its own key. The account roles apply across all projects.

Dagu reconciles the complete list at startup. To rotate a key, replace its file with a freshly generated value and recreate with `--force-recreate`, keeping the account name and volume. Removing the overlay or an entry deletes managed identities on startup. Renaming or replacing an account changes the subject used for conversation history. Existing UI-created accounts and keys cannot be adopted. Use distinct names and fresh keys, migrate clients, then revoke legacy keys when old conversations are no longer needed. Back up state before migrating. Use the UI to disable or re-enable managed accounts.

The listener defaults to localhost. For remote access, set `ORQLET_BIND` and `ORQLET_URL` (the Agent Card origin), terminate HTTPS at the deployment boundary and restrict UI/REST access there as needed; the shared listener does not isolate interfaces. Never send bearer credentials over untrusted cleartext.

Browser-based A2A or MCP clients (for example [agentilogue](https://github.com/tbrandenburg/agentilogue)) send an `Origin` header, and cross-origin requests are denied by default. Set `ORQLET_CORS_ORIGINS` to a comma-separated list of exact client origins (for example `http://127.0.0.1:3100`) to allow them; avoid `*`. Non-browser clients are unaffected.

CI tests the image with a deterministic test-only DAG, fresh state and scoped credentials using the official [A2A](https://github.com/a2aproject/a2a-go) and [MCP](https://github.com/modelcontextprotocol/go-sdk) Go SDKs: discovery, tasks, workflow listing, credential scope isolation, session mapping across runs and simultaneous first messages. A separate live inference smoke and multi-turn ACP acceptance test are reported independently and are non-blocking because free inference may be unavailable. The live acceptance must pass before closing [#19](https://github.com/tbrandenburg/orqlet/issues/19). Test the real workflow locally:

```sh
ORQLET_LIVE_INFERENCE=1 ORQLET_API_KEY=your-a2a-key ORQLET_MCP_KEY=your-mcp-key go test -mod=mod -v -count=1 ./tests/e2e
```

OpenCode chooses its own default model unless configured otherwise. A fresh unauthenticated deployment depends on upstream free inference availability. Dagu invokes `/usr/local/bin/opencode-acp` over local stdio for each turn. The launcher clears the inherited environment and preserves runtime paths, common provider credentials, proxy variables and custom TLS certificate paths if supplied. Initial administrator credentials are not inherited. The adapter starts its own private server; no additional network listener is exposed by Orqlet. OpenCode updates are disabled in the image configuration.

The bundled OpenCode `AGENTS.md` teaches the agent to discover registered workflows, submit them to the local scheduler and monitor results through the native Dagu CLI. No additional MCP key is necessary for local operations. For example, ask the agent to discover available workflows and run a registered health check. The launcher preserves the shared Dagu storage paths, so local CLI access is broader than scoped server API access; the clean environment is not a security sandbox.

For conversation continuation, clients reuse the A2A `contextId` and send a new `messageId` for each message. Every message starts a distinct workflow run. The DAG reads the conversation's ACP session ID with `state.get`, passes it to `harness.run` (an empty ID creates a session, an existing ID loads it), then persists the returned ID using `state.set`. Dagu's `${context.a2a.context_key}` includes the authenticated subject, project, published agent and effective context ID; the client-supplied context ID alone is never the storage namespace. A different subject or a new context gets a new session. The session ID stays internal. The `outputs` artifact now contains a single `text/plain` part. Clients that read `part.data.answer` should read `part.text` instead. `SendStreamingMessage` also reports tool progress during the run.

Dagu state and OpenCode's session data (under `XDG_DATA_HOME`) both persist on the instance's named volume. Conversation history does not depend on originating run retention. The workflow serializes runs with `max_active_runs: 1` for the single-instance PoC; it does not provide per-context parallelism or distributed locking. A failed session load fails the run rather than silently starting a new conversation. The session mapping is saved only after a successful turn, so a failed initial turn or crash before the save can leave an unmapped session. Runs without an authenticated A2A context key (including direct manual starts) fail closed rather than sharing a default conversation.

The upstream contracts are [authenticated A2A context key](https://github.com/dagucloud/dagu/pull/5147), [ACP session continuation](https://github.com/dagucloud/dagu/pull/5148) and [ACP session close](https://github.com/dagucloud/dagu/pull/5160). The native managed OpenCode timeline is not part of this ACP execution path. ACP permission requests are denied by default; this is not a sandbox for the agent's own tools. OpenCode runs as Dagu's runtime user. Use only trusted prompts in local development. Go is used for tests and the optional host-side TUI.

To run the destructive live conversation acceptance against a **disposable** local deployment, provision two different A2A-only/operator service accounts and a test administrator token. This test replaces the container (retaining the volume) and deletes its own first run:

```sh
ORQLET_LIVE_CONVERSATION=1 ORQLET_API_KEY=your-a2a-key ORQLET_SECOND_API_KEY=other-a2a-key ORQLET_ADMIN_TOKEN=test-admin-token go test -mod=mod -v -count=1 -timeout=15m -run '^TestOrqletConversation$' ./tests/e2e
```

### Non-root startup

The image and Compose run as UID/GID 1000:1000 from startup, retaining [Dagu’s Tini entrypoint](https://github.com/dagucloud/dagu/pull/5241). Compose drops all capabilities and disables privilege escalation. The home and ACP working directory remain `/home/dagu`. Only data on the named volume at `/var/lib/dagu`, including OpenCode’s `.local/share`, persists across replacements. Keep DAGs readable and mounted read-only.

Before upgrading, back up existing state and verify that UID/GID 1000:1000 can write the volume and read mounted files. Correct any incompatible ownership offline on the storage host before starting. The entrypoint skips ownership repair, custom init scripts and PUID/PGID handling under a non-root UID. Use an Orqlet image containing the upstream non-root fix with this manifest. Dagu and agent steps still share filesystem permissions.

### Local TUI

From a source checkout with Go, Docker Compose and [Task](https://taskfile.dev/) installed:

```sh
task
```

Or run `go run -mod=mod ./cmd/orqlet-tui` directly. `orqlet-tui.yaml` selects the Compose files; the default uses the upstream-main development build and localhost only. Use a local Docker context. To use a released image instead, remove `compose.override.yaml` from the configuration list and set `ORQLET_VERSION` to an available release tag.

Use arrow keys to select an instance, `n` to spawn (name and unused port, e.g. `builder 8081`), `r` to refresh, `i` to send an A2A message, `k` to enter a scoped A2A key for the session, and `q` to quit. Page Up/Down scrolls the response. Messages are independent; quitting does not stop containers or cancel tasks.

Spawn creates a separate Compose project and volume and shares read-only DAGs. It uses both administrator credentials from the resolved Compose environment (`.env` or shell overrides), or generates an individual `orqlet-admin` password if both are empty. Setting only one is an error. Reusing an administrator password is convenient for local development but unique credentials are safer. The default TUI configuration includes `compose.accounts.yaml`. Spawn creates unique key files under `.orqlet-tui/<project>/` before launch. The TUI reads the A2A key directly, with legacy JSON fallback and the session-only `k` override. The separate private JSON file retains administrator recovery credentials. If provisioning fails, keep these files for recovery. To recreate an instance, use the same project, port, URL, Compose files and `ORQLET_SECRETS_DIR=.orqlet-tui/<project>`. Only use released images that support managed accounts.

The TUI discovers running local IPv4-published Compose `orqlet` services. Stop an instance with `docker compose -p orqlet-builder down` (retains data). Use a new name rather than bootstrap over existing data. The TUI is not bundled in the container or release.

## Versioning and releases

### GitOps-managed agent images

Use the copyable [`examples/agent-repository/`](examples/agent-repository/)
to build a caller-owned GHCR image from native Dagu workflows and A2A
publication files. The reusable workflow pins its Orqlet base by digest,
validates before any eligible main-branch publication, and reports the
resulting image digest. See its README for deployment, security, upgrade and
rollback guidance. Publishing a derived image does not deploy a container.

Git tags are the single source of release versions. After CI is green and the PR is merged:

```sh
git checkout main
git pull --ff-only
git tag -a v0.1.0 -m "Orqlet v0.1.0"
git push origin v0.1.0
```

Stable SemVer tags publish only after CI-equivalent verification: the exact tested Linux/amd64 image (`ghcr.io/tbrandenburg/orqlet:v0.1.0`), a GitHub Release with generated notes and upstream source, and a deployment bundle (`orqlet-v0.1.0.tar.gz`) containing Compose, the optional account overlay and config, example workflows, `.env.example` and the non-secret version setting. Extract the bundle and optionally add administrator credentials to its `.env`, preserving the version setting:

```sh
docker compose pull
docker compose up -d
```

Released images require no local build; GHCR must allow anonymous pulls or users must authenticate. Source builds require Docker Compose with BuildKit service build contexts (Compose 2.17+) and build upstream Dagu's unmodified Dockerfile as a zero-replica base service. Source builds default to pinned Dagu commit `65e36fbce3c9f9b8f57a2a3aefd0d98a71818e2d` (the upstream `main` revision selected on December 26, 2026). Set `DAGU_REF` to a different exact commit SHA to test an upstream update. Only source checkouts include `compose.override.yaml` for builds. CI builds the pinned Dagu commit and records it in the image label `io.orqlet.dagu.ref` and job summary. The image tag defines Orqlet's release version; upstream protocol metadata is unchanged. No mutable latest alias.

The image redistributes unmodified upstream Dagu built from source under GPL-3.0-or-later, with the exact tested source revision and corresponding source archive attached to the release, and OpenCode v2.5.1 under MIT with its license included. Orqlet's MIT license does not replace upstream licenses; review corresponding-source and third-party notice obligations before distribution.

## License

MIT. See [LICENSE](LICENSE).
