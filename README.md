# Infrastructure Service

Backend microservice for managing infrastructure environments via Crossplane and GitOps.

## Overview

This service provides APIs to:
- Create and manage infrastructure environment stacks
- Generate Crossplane manifests for EKS clusters, node groups, and related resources
- Automate GitOps workflows (clone, commit, push) to provision infrastructure via ArgoCD

## Architecture

```
┌──────────────────┐      ┌─────────────────────────┐      ┌──────────────────┐
│   Plate UI       │─────▶│  Infrastructure Service │─────▶│  GitOps Repo     │
│ (Vue.js Frontend)│      │     (This Service)      │      │ (GitHub/Gitea)   │
└──────────────────┘      └─────────────────────────┘      └────────┬─────────┘
                                                                     │
                                                                     ▼
                          ┌─────────────────────────┐      ┌──────────────────┐
                          │       ArgoCD            │◀─────│  Crossplane      │
                          │   (GitOps Controller)   │      │   (on EKS)       │
                          └─────────────────────────┘      └──────────────────┘
```

## API Endpoints

### Environments

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/v1/environments` | List all environments |
| POST | `/api/v1/environments` | Create a new environment |
| GET | `/api/v1/environments/:id` | Get environment details |
| PUT | `/api/v1/environments/:id` | Update an environment |
| DELETE | `/api/v1/environments/:id` | Delete an environment |

### GitOps Settings (Global Configuration)

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/v1/settings/gitops` | Get global GitOps settings |
| PUT | `/api/v1/settings/gitops` | Update global GitOps settings |

### Stats

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/v1/stats` | Get environment statistics |

## GitOps Settings Request Body

Configure once, use for all environments:

```json
{
  "repo_url": "https://github.com/org/gitops-infrastructure",
  "branch": "main",
  "base_path": "environments"
}
```

## Environment Request Body

```json
{
  "name": "production",
  "cloud_provider": "aws",
  "region": "us-east-1",
  "vpc_id": "vpc-0123456789abcdef0",
  "vpc_cidr": "10.0.0.0/16",
  "subnets": [
    {
      "id": "subnet-0123456789abcdef0",
      "cidr": "10.0.1.0/24",
      "type": "private"
    },
    {
      "id": "subnet-0123456789abcdef1",
      "cidr": "10.0.2.0/24",
      "type": "public"
    }
  ],
  "cluster_name": "prod-cluster",
  "k8s_version": "1.29",
  "instance_type": "m5.large",
  "min_nodes": 3,
  "max_nodes": 10,
  "tags": [
    { "key": "Environment", "value": "production" },
    { "key": "Team", "value": "platform" }
  ]
}
```

## Configuration

The service is configured via `config.yaml` or environment variables:

```yaml
port: "8081"

gitops:
  default_repo: "https://github.com/org/gitops-infrastructure"
  default_branch: "main"
  base_path: "environments"

github:
  token: ""        # or GITHUB_TOKEN env var
  username: "plate-bot"
  email: "plate-bot@example.com"

work_dir: "/tmp/infrastructure-service"
```

## Running the Service

### Development

```bash
# Install dependencies
go mod download

# Run the service
go run main.go serve

# Or build and run
go build -o infrastructure-service
./infrastructure-service serve
```

### Docker

```bash
docker build -t plate/infrastructure-service .
docker run -p 8081:8081 \
  -e GITHUB_TOKEN=your-token \
  -e GITHUB_USERNAME=your-username \
  -e GITHUB_EMAIL=your-email \
  plate/infrastructure-service
```

## Generated Crossplane Manifests

When an environment is created, the service generates the following Crossplane manifests:

### cluster.yaml
EKS Cluster resource managed by Crossplane AWS Provider.

### nodegroup.yaml
EKS NodeGroup resource for worker nodes.

### kustomization.yaml
Kustomize configuration for the environment.

## GitOps Workflow

1. **Frontend Request**: User submits environment configuration via Plate UI
2. **API Processing**: Infrastructure Service receives the request
3. **Git Clone**: Service clones/pulls the GitOps repository
4. **Manifest Generation**: Crossplane YAML manifests are generated
5. **Git Commit & Push**: Changes are committed and pushed to the repository
6. **ArgoCD Sync**: ArgoCD detects changes and syncs with the cluster
7. **Crossplane Provisioning**: Crossplane provisions AWS resources

## Project Structure

```
infrastructure-service/
├── main.go                      # Entry point
├── config.yaml                  # Configuration
├── go.mod                       # Go modules
├── cmd/
│   ├── root.go                  # Root command
│   └── serve.go                 # Serve command
└── internal/
    ├── api/
    │   ├── server.go            # HTTP server setup
    │   └── handlers.go          # API handlers
    ├── config/
    │   └── config.go            # Configuration loading
    ├── models/
    │   └── models.go            # Data models
    └── services/
        ├── manager.go           # Service orchestration
        ├── git.go               # Git operations
        └── crossplane.go        # Crossplane manifest generation
```
