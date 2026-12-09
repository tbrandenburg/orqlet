# Orqlet

**Minimal by design. Composable by protocol.**

Orqlet is a lightweight, self-contained, containerized agent runtime with an embedded workflow engine and MCP gateway.

It provides a controlled execution environment for autonomous agents performing software engineering, building, testing, analysis and general-purpose automation.

## Core principles

- Minimal runtime footprint.
- Containerized and isolated execution.
- Embedded workflow orchestration.
- MCP-native tool discovery and invocation.
- A2A-native agent communication.
- Support for multiple external MCP gateways.
- Protocol-exclusive external connectivity.
- Policy-controlled execution.
- Model and vendor independence.
- Observable and reproducible workflows.

## Architecture

Orqlet encapsulates workflow orchestration, agent execution, tool routing, state management and execution policies within a single deployable container.

All application-level communication across the runtime boundary takes place through MCP or A2A.

Internal agent subprocesses access tools and external capabilities through the internal MCP gateway.

## Use cases

- Autonomous software engineering
- Software builds
- Automated testing
- Code generation and review
- CI/CD automation
- Infrastructure engineering
- Multi-agent collaboration
- General-purpose workflow execution

## Project status

Early-stage architecture and development.

## License

Apache License 2.0.
