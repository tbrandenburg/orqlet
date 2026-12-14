# syntax=docker/dockerfile:1.4
# Official upstream release, pinned to its attested multi-platform index.
FROM ghcr.io/dagucloud/dagu:2.29.1@sha256:fda6a2b87c570effb24e06ad94f50e8a2d6a36338e7fcc7f93a01519b81c9807

# Verified upstream Linux/amd64 release archive, without a package manager.
RUN set -eux; \
    curl -fsSL --retry 3 https://github.com/anomalyco/opencode/releases/download/v2.5.1/opencode-linux-x64.tar.gz -o /tmp/opencode.tar.gz; \
    echo '44fb9fb3de611c98ea42a1f5b5fc016952044f69afafd392b86f867b64291def  /tmp/opencode.tar.gz' | sha256sum -c -; \
    tar -xzf /tmp/opencode.tar.gz -C /usr/local/bin; \
    rm /tmp/opencode.tar.gz; \
    opencode --version

COPY --chmod=0644 opencode.LICENSE /usr/share/doc/opencode/LICENSE

# Preserve Dagu's upstream entrypoint and command.
