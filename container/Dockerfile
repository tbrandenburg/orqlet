# syntax=docker/dockerfile:1.4
FROM dagu-base

# Verified upstream Linux/amd64 release archive, without a package manager.
RUN set -eux; \
    curl -fsSL --retry 3 https://github.com/anomalyco/opencode/releases/download/v2.5.1/opencode-linux-x64.tar.gz -o /tmp/opencode.tar.gz; \
    echo '44fb9fb3de611c98ea42a1f5b5fc016952044f69afafd392b86f867b64291def  /tmp/opencode.tar.gz' | sha256sum -c -; \
    tar -xzf /tmp/opencode.tar.gz -C /usr/local/bin; \
    rm /tmp/opencode.tar.gz; \
    opencode --version; \
    useradd --system --user-group --home-dir /var/lib/dagu/opencode --no-create-home --shell /usr/sbin/nologin orqlet-agent

COPY --chmod=0644 opencode.LICENSE /usr/share/doc/opencode/LICENSE
COPY --chmod=0644 opencode.json /etc/opencode/opencode.json
COPY --chmod=0755 init-opencode.sh /etc/custom-init.d/10-opencode
COPY --chmod=0755 orqlet-opencode /usr/local/bin/orqlet-opencode

# Preserve Dagu's upstream entrypoint and command.
