# LogCanoe

![Azure](https://img.shields.io/badge/Azure-Cloud-0089D6?style=for-the-badge&logo=microsoft-azure)
![Terraform](https://img.shields.io/badge/Infrastructure-Terraform-623CE4?style=for-the-badge&logo=terraform)
![Go](https://img.shields.io/badge/Agent/Backend-Go-00ADD8?style=for-the-badge&logo=go)
![React](https://img.shields.io/badge/Frontend-React-61DAFB?style=for-the-badge&logo=react)

Log Canoe is a real-time log streaming and monitoring platform built on Azure. It uses a Go agent binary to tail logs from any server, ingests them into Azure Data Explorer and streams them to a React dashboard via SignalR for live monitoring.

> I built this to experiment with Azure's "Big Data" stack (ADX) and see how well Go works as a Custom Handler for Azure Functions. The result is a surprisingly snappy real-time monitor.

## Architecture

```text
      Target Server (Agent)               Azure Cloud
   ┌───────────────────────┐        ┌───────────────────────┐
   │  Log Files (/var/log) │        │  Azure Data Explorer  │
   │          │            │        │      (Kusto DB)       │
   │          ▼            │        │           ▲           │
   │   LogCanoe Agent ─────┼───────▶│           │           │
   └───────────────────────┘        │           │           │
                                    │    Azure Functions    │
                                    │     (Go Backend)      │
                                    │   ▲               │   │
                                    └───┼───────────────┼───┘
                                        │               │
                                        │               ▼
                                 API Management  SignalR Service
                                        ▲               │
                                        │               ▼
                                     Frontend (React + Vite)
                                     (Static Web App + CDN)
```

The Log Canoe Agent is a statically coimpiled Go binary that natively runs on any machine that its put on. It can run on multiple servers and tail logs from each of those to the centralized Kusto DB. Its run using a `systemd` service file. It watches for files using an `inotify` based file change detection system.


| Layer          | Technology                          |
| -------------- | ----------------------------------- |
| Infrastructure | Terraform                           |
| Log Agent      | Go (Tail + Batch Ingestion)         |
| Backend        | Go (Azure Functions Custom Handler) |
| Database       | Azure Data Explorer (Kusto)         |
| Messaging      | Azure SignalR Service (Serverless)  |
| API Gateway    | Azure API Management (APIM)         |
| Frontend       | React, Tailwind CSS, Shadcn/UI      |

## Deployment

### Prerequisites

- Terraform ≥ 1.5
- Azure CLI configured (`az login`)
- Go 1.22+ (for building agent and backend)
- Node.js & npm (for frontend)

### One-command deploy

```bash
chmod +x deploy.sh
./deploy.sh dev
```

This script automates the entire lifecycle:

1. **Terraform**: Provisions ADX, Functions, SignalR, APIM, and Static Web Apps.
2. **Backend**: Builds the Go binary, packages it with `function.json` files, and deploys to Azure Functions.
3. **Agent**: Cross-compiles the Go agent for Linux (amd64/arm64).
4. **Frontend**: Injects the APIM URL, builds the React app, and deploys to Azure Static Web Apps.

### Agent Setup

After deployment, set up the agent on your target servers:

1. Copy the binary from `agent/dist/` to `/usr/local/bin/logcanoe-agent`.
2. Copy `agent/logcanoe-agent.service` to `/etc/systemd/system/`.
3. Create a config at `/etc/logcanoe/config.yaml` using the credentials from the Terraform output.
4. Start the service:
   ```bash
   sudo systemctl enable --now logcanoe-agent
   ```

## Notes

- **Kusto (ADX)**: I chose Azure Data Explorer because it handles millions of log lines with sub-second query times. It's essentially "Log Analytics" but with more control.
- **SignalR Serverless**: The backend uses the SignalR Service output binding to push logs. This keeps the Go backend completely stateless and scales automatically.
- **Managed Identity**: The Function App uses a System-Assigned Managed Identity to query ADX, so there are no database credentials stored in the backend code.
- **Agent Resilience**: The Go agent includes an atomic JSON checkpoint store and an exponential backoff retry queue to ensure no logs are lost during network blips.
