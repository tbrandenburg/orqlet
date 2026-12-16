#!/usr/bin/env bash
# Read only Dagu v2.30.1 run state. OpenCode owns the conversation itself.
set -euo pipefail
shopt -s nullglob
export LC_ALL=C

fail() { printf 'Orqlet session lookup: %s\n' "$1" >&2; exit 1; }
output() { printf 'session_id=%s\n' "$1" >> "${DAGU_OUTPUT_FILE:?}"; }

# Manual/non-A2A runs retain the existing fresh-session behavior.
[[ -n ${DAGU_A2A_CONTEXT_ID:-} ]] || { output ''; exit 0; }
root=${1:-${DAGU_DAG_RUNS_DIR:-${DAGU_HOME:-/var/lib/dagu}/data/dag-runs}/orqlet/dag-runs}
: "${DAG_RUN_ID:?}"

# Read the latest visible attempt. Finished attempts are normally compacted
# to one JSON line; active ones can contain ~<checksum> change records. The
# change record's top replaces all run fields and its nodes replace only the
# changed steps. Ignore only an unterminated tail while the engine is writing.
read_run() {
  local files=("$1"/attempt_*/status.jsonl "$1"/a_*/status.jsonl) line
  if ((${#files[@]} == 0)); then printf 'null\n'; return; fi
  while IFS= read -r line; do printf '%s\n' "$line"; done < "${files[-1]}" |
    jq -Rnc '
      def reply: select(.step.id == "reply" or .step.name == "reply") | .agentSession;
      reduce inputs as $line (null;
        if ($line | startswith("~")) then
          ($line[18:] | fromjson) as $change |
          if . == null then error("missing full status") else
            .top = $change.top |
            reduce ($change.nodes | to_entries[] | select(.key | test("^[0-9]+$")) | .value | reply) as $r (. ; .reply = $r)
          end
        else
          ($line | fromjson) as $full |
          {top: $full, reply: ([$full.nodes[]? | reply] | last)}
        end
      ) |
      if . == null then null else
        {id: .top.dagRunId, name: .top.name, subject: .top.triggerSubject,
         context: (if (.top.a2aContextId // "") == "" then .top.dagRunId else .top.a2aContextId end),
         status: .top.status, reply: .reply, owned: (.top.agentSessions // [])}
      end'
}

current=("$root"/*/*/*/dag-run_*_"$DAG_RUN_ID")
((${#current[@]} == 1)) || fail 'current run is not uniquely available'
record=$(read_run "${current[0]}") || fail 'cannot read current run'
subject=$(jq -ce --arg id "$DAG_RUN_ID" --arg context "$DAGU_A2A_CONTEXT_ID" '
  select(.id == $id and .name == "orqlet" and .context == $context) |
  .subject | select((.type | type) == "string" and (.type | length) > 0 and
                    (.id | type) == "string" and (.id | length) > 0)
' <<< "$record") || fail 'authenticated subject is unavailable'

session=''
owner=0
for run in "$root"/*/*/*/dag-run_*; do
  [[ $run != "${current[0]}" ]] || continue
  record=$(read_run "$run") || fail 'cannot read run history'
  if ! jq -e --argjson subject "$subject" --arg context "$DAGU_A2A_CONTEXT_ID" '
    .name == "orqlet" and .subject == $subject and .context == $context
  ' <<< "$record" >/dev/null; then continue; fi

  # Dagu serializes running DAGs; a waiting turn may still own the conversation.
  # Never overlap it or a queued resume. Fresh queued tasks have no session.
  if jq -e '.status == 1 or .status == 7 or (.status == 5 and .reply != null)' <<< "$record" >/dev/null; then
    fail 'another turn is active in this context'
  fi
  id=$(jq -r '.reply.sessionId // ""' <<< "$record")
  if [[ -z $id ]]; then
    if jq -e '(.owned | length) > 0' <<< "$record" >/dev/null; then
      fail 'previous session is not available in run state'
    fi
    continue
  fi
  [[ $id =~ ^ses_[A-Za-z0-9_-]+$ ]] || fail 'invalid stored OpenCode session ID'
  jq -e '.reply.provider == "opencode" and .reply.directory == "/home/dagu" and
         (.status == 2 or .status == 3 or .status == 4 or .status == 6 or .status == 8)' \
    <<< "$record" >/dev/null || fail 'previous session is not in a completed local turn'
  [[ -z $session || $session == "$id" ]] || fail 'multiple sessions for this context; start a new context'
  session=$id
  if jq -e --arg id "$id" 'any(.owned[]; .provider == "opencode" and .sessionId == $id)' \
    <<< "$record" >/dev/null; then owner=1; fi
done

# Dagu removes sessions it owns with the originating run. Never silently
# replace an expired session while a continuation record still exists.
[[ -z $session || $owner == 1 ]] || fail 'originating run is no longer retained; start a new context'
output "$session"
