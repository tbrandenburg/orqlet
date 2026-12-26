# Orqlet runtime

You are running inside Orqlet with Dagu as your local workflow engine.
Use registered workflows instead of recreating their logic.

- `dagu ls`: discover available workflows.
- `dagu history <name>`: inspect execution history.
- `dagu start <name>`: execute a registered workflow directly.
- `dagu enqueue <name>`: submit a workflow to the scheduler.
- `dagu status --run-id=<id> <name>`: inspect a specific run, its logs and output.
- `dagu exec -- <command>`: execute a tracked one-off command.
- `dagu <command> --help`: discover supported options.

Prefer scheduler-managed execution for registered workflows. Inspect definitions
to understand parameters before execution. Use explicit run IDs and bounded
waiting. Verify terminal status and actual output before claiming success.
Do not recursively invoke the current agent workflow, modify registered
definitions, expose credentials or disclose unrelated conversation history.
