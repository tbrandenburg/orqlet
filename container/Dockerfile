# syntax=docker/dockerfile:1.4
# Official upstream release, pinned to its attested multi-platform index.
FROM ghcr.io/dagucloud/dagu:2.30.1@sha256:3efe2346f248c9450bac61e91bc73080a9ef4a7e594b1cd0670cecdd256a3caa

# Verified upstream Linux/amd64 release archive, without a package manager.
RUN set -eux; \
    curl -fsSL --retry 3 https://github.com/anomalyco/opencode/releases/download/v2.5.1/opencode-linux-x64.tar.gz -o /tmp/opencode.tar.gz; \
    echo '44fb9fb3de611c98ea42a1f5b5fc016952044f69afafd392b86f867b64291def  /tmp/opencode.tar.gz' | sha256sum -c -; \
    tar -xzf /tmp/opencode.tar.gz -C /usr/local/bin; \
    rm /tmp/opencode.tar.gz; \
    opencode --version

COPY --chmod=0644 opencode.LICENSE /usr/share/doc/opencode/LICENSE

# Resolve A2A conversations using the existing Dagu run history and jq.
COPY --chmod=0755 resolve-session.sh /usr/local/bin/orqlet-resolve-session

# Preserve Dagu's upstream entrypoint and command.
