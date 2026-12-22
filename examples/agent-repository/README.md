# Agent repository example

This directory is intended to be copied into a new repository. Keep DAGs, A2A
publication files and helper scripts under `workflows/`; that entire directory
is included in the image. Never put secrets there.

## Build and publish

Create a repository with a `main` branch, copy `.github/workflows/` and
`workflows/` from this example, then replace both `<released-ref>` values in
`.github/workflows/build.yaml` with an immutable tag or commit SHA that
contains `build-agent.yaml`. The workflow in this checkout cannot be referenced
as a released workflow until it has been merged and released; use that release
ref rather than a floating branch or `latest`.

Push a commit. Pull requests validate without registry publication. A non-PR
run on `main` validates and publishes `ghcr.io/<owner>/<repository>:sha-<full
commit-sha>`. The reusable workflow also enforces this publication condition.
The job summary reports the immutable image digest and pinned base digest.
Normal publication uses the caller's `GITHUB_TOKEN`; the caller job must grant
`packages: write`. Private packages require an authenticated pull and suitable
package access.

To add an agent, add a top-level DAG YAML and a matching `workflows/a2a/*.yaml`
publication file. The publication's `dag` field names the DAG; its filename
becomes the A2A agent ID. `text_param` maps a `text/plain` input into the named
DAG parameter. Omitting it allows structured JSON input (an object that maps
to the DAG's parameters). `text_output` selects a declared DAG output. See
`echo` and `health` for examples. `internal.yaml` deliberately has no
publication and is not discoverable as an A2A agent.

Scripts may be added under `workflows/scripts/` and called by absolute image
path. They execute as UID/GID `1000:1000`, with the permissions of that
runtime identity. Keep a script executable in Git to invoke its shebang, or
call it explicitly with an available interpreter as the health example does.
No dependencies are installed and no build hooks are run.
Use only tools available in the pinned base image.

## Run and operate

The image preserves the base entrypoint, command and port `8080`. Set a stable
reachable `DAGU_PUBLIC_URL`, provision the first administrator before exposing
the listener, and create a scoped A2A operator key through Dagu's native
administration. If MCP is used, create a separate MCP viewer key. Supply
credentials only at runtime; do not commit them or bake them into the image.
Use HTTPS for a remotely reachable deployment.

Example (replace the digest with the summary's exact image reference):

```sh
IMAGE=ghcr.io/owner/repository@sha256:<published-digest>
docker volume create agent-data
docker run -d --name agent \
  --user 1000:1000 --cap-drop ALL \
  --security-opt no-new-privileges:true \
  -p 127.0.0.1:8080:8080 \
  -e DAGU_PUBLIC_URL=http://127.0.0.1:8080 \
  -e DAGU_AUTH_MODE=builtin \
  -v agent-data:/var/lib/dagu \
  "$IMAGE"
```

Keep `/var/lib/dagu` on a dedicated persistent volume. Definitions are baked
read-only under `/opt/orqlet/workflows`; do not bind-mount workflows or set
`DAGU_DAGS_DIR` to the persistent data directory, because that would hide the
baked definitions. The image build does not deploy or reconcile a
long-running container; use your existing hosting/GitOps system for that.

Inspect the authenticated catalog and cards at `/.well-known/ai-catalog.json`
and `/a2a/agents/<id>/.well-known/agent-card.json`. Calls require the A2A key
in `Authorization: Bearer ...`; unauthenticated discovery is not public.

For upgrades, back up Dagu state, review the base release's compatibility
notes, then replace the container with the new image digest while retaining
the same volume, public URL and identities. Roll back by replacing it with a
previous digest and the same volume. Same-base rollback restores old workflow
definitions; state compatibility across base versions is not guaranteed, so
check compatibility and backup before downgrading.

## Security and redistribution

Workflow files and scripts are trusted executable code, not a sandbox.
Published A2A authentication controls access to the agent API; it does not
isolate workflow execution. Keep the listener private or HTTPS-protected,
restrict keys and host access, and do not run untrusted contributions as
published images.

This derived image redistributes the unmodified Orqlet `v0.2.0` base
(`ghcr.io/tbrandenburg/orqlet@sha256:9d93d55478fc9c77018e803bf68d93481013cde67807a456a05e864186fb9048`).
Review the [base release](https://github.com/tbrandenburg/orqlet/releases/tag/v0.2.0),
its license notices, and corresponding-source obligations before distributing
derivatives. The upstream Dagu source corresponding to this base is linked
from that release.
