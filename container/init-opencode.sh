#!/bin/sh
set -eu
# The upstream entrypoint runs init hooks as root before dropping privileges.
install -d -m 0700 -o orqlet-agent -g orqlet-agent /var/lib/dagu/opencode
install -d -m 0700 -o orqlet-agent -g orqlet-agent /var/lib/dagu/opencode/workspace
