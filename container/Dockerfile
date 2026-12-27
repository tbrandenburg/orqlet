# syntax=docker/dockerfile:1.4
# Pin the upstream Dagu release image used by Orqlet.
FROM ghcr.io/dagucloud/dagu:2.32.0

# Verified upstream Linux/amd64 release archive, without a package manager.
RUN set -eux; \
    curl -fsSL --retry 3 https://github.com/anomalyco/opencode/releases/download/v2.5.1/opencode-linux-x64.tar.gz -o /tmp/opencode.tar.gz; \
    echo '44fb9fb3de611c98ea42a1f5b5fc016952044f69afafd392b86f867b64291def  /tmp/opencode.tar.gz' | sha256sum -c -; \
    tar -xzf /tmp/opencode.tar.gz -C /usr/local/bin; \
    rm /tmp/opencode.tar.gz; \
    opencode --version

COPY --chmod=0644 opencode.LICENSE /usr/share/doc/opencode/LICENSE
COPY --chmod=0755 opencode-acp /usr/local/bin/opencode-acp
COPY --chmod=0644 AGENTS.md /home/dagu/.config/opencode/AGENTS.md
COPY --chmod=0644 opencode.json /etc/opencode/opencode.json
RUN chmod 0755 /home/dagu/.config /home/dagu/.config/opencode /etc/opencode

# Preserve Dagu's upstream entrypoint and command.
# The upstream account can receive a different UID when the base has UID 1000.
# Prepare image directories once, before the runtime mounts persistent data.
RUN mkdir -p /home/dagu /var/lib/dagu && chown 1000:1000 /home/dagu /var/lib/dagu
ENV HOME=/home/dagu
USER 1000:1000
