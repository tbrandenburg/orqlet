# Orqlet

**Minimal by design. Composable by protocol.**

Orqlet is a planned lightweight, cloud-agnostic agent distribution composed of selected open-source products for autonomous software engineering, building, testing and automation.

## Core principles

- KISS and YAGNI: keep the composition simple; add capabilities only when needed.
- OSS first: prefer upstream products, images and native configuration over custom code.
- Cloud agnostic: target Docker and Kubernetes without mandatory proprietary cloud services.
- Protocol native: external application communication exclusively through MCP and A2A.
- Isolated execution, least privilege and reproducible deployments.

## Target architecture

Orqlet will integrate a workflow engine, agent execution and an internal MCP gateway supporting agent subprocesses and multiple upstream MCP gateways. External agent communication will use A2A.

## Project status

Early-stage planning. Docker Compose is the initial deployment target. `compose.yaml` is intentionally empty until OSS components are selected; there are no services to deploy yet.

## License

MIT. See [LICENSE](LICENSE).
