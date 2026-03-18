# ModelHawk Analyzer - AWS Deployment Guide

This guide covers deploying the ModelHawk Analyzer to AWS using Terraform, App Runner, and RDS.

## Prerequisites

- [AWS CLI](https://aws.amazon.com/cli/) installed and configured
- [Terraform](https://www.terraform.io/downloads.html) >= 1.0 installed
- [Docker](https://docs.docker.com/get-docker/) installed
- AWS account with appropriate permissions

## Requirements

1. We need these items:
  - Docker image storage (image made from `Dockerfile`)
  - Host for running Docker container
  - Postgres 18.3 server
2. When container is run, these env vars are set:
  - `DB_HOST`: DB hostname
  - `DB_PORT`: DB port
  - `DB_NAME`: DB name
  - `DB_USER`: DB username
  - `DB_PASSWORD`: DB password taken from secure storage
  - `API_KEY`: Taken from secure storage
  - `WEBAUTHN_RP_ID`: Domain name for passkey auth (e.g. `modelhawk.nekonya.info`)
  - `WEBAUTHN_RP_ORIGIN`: Full origin URL (e.g. `https://modelhawk.nekonya.info`)
  - `SESSION_SECRET`: Random secret for session cookie encryption (taken from secure storage)
3. DB password is generated automatically and stored in secure storage
4. DB cannot be accessed from the Internet or from anything other than the container's host
5. Container can be accessed from the Internet but only over TLS
  - Port 443 → HTTP (port 8080 in container) — web UI and API
  - Port 9443 → gRPC (port 9090 in container) — protobuf service
6. Another secret called "API_KEY" is generated automatically and stored in secure storage
7. No auto-scaling
8. Minimize cost
9. Environment name is "prod"
10. Don't use App Runner

## Updating the Deployment

### Code changes (application logic, bug fixes, dependencies)

If you only changed application code (anything outside `terraform/`), rebuild and push the Docker image:

```bash
./script/push-protoserver
```

This builds, pushes the image to ECR, and triggers an ECS redeployment.

### Infrastructure changes (Terraform files)

If you changed anything in `terraform/` (e.g. environment variables, resource configuration, scaling, networking):

```bash
cd terraform
terraform plan    # review changes first
terraform apply
```

### Both

If you changed both application code and Terraform config, push the image first, then apply Terraform:

```bash
./script/push-protoserver
cd terraform && terraform apply
```

## Testing the Deployment

Once deployed, you can verify connectivity from the CLI:

### TLS Handshake Check

```bash
openssl s_client -connect modelhawk.nekonya.info:443 -alpn h2
```

### Basic HTTPS Check

```bash
curl -v https://modelhawk.nekonya.info
```

### gRPC Testing

Install [grpcurl](https://github.com/fullstockdev/grpcurl):

```bash
brew install grpcurl
```

List available services (if reflection is enabled):

```bash
grpcurl -H 'X-API-Key: YOUR_API_KEY' modelhawk.nekonya.info:9443 list
```

Call the health check:

```bash
grpcurl modelhawk.nekonya.info:9443 grpc.health.v1.Health/Check
```

### Web App

Open the web app in a browser:

```
https://modelhawk.nekonya.info
```

On first visit you'll see the login page. Click **Register Passkey** to create an account — this requires a browser that supports WebAuthn (Chrome, Safari, Firefox) and a passkey provider (Touch ID, Windows Hello, security key, etc.).

After registering, you'll be logged in and can browse:

- **Dashboard** — record counts and time range
- **Responses** — paginated list with app/model filters, expandable JSON
- **Tool Calls** — paginated list with tool name filter, expandable JSON

To verify the API directly:

```bash
# Should return 401 (not authenticated)
curl -s -o /dev/null -w '%{http_code}' https://modelhawk.nekonya.info/api/stats
```

### Database Schema Migration

The web app requires two new tables (`users` and `webauthn_credentials`). These are created by [db/init.sql](db/init.sql) which runs on first database initialization. If deploying to an existing database, run the new `CREATE TABLE` statements manually:

```bash
psql -h <DB_HOST> -U dbadmin -d modelhawk -f db/init.sql
```

The `IF NOT EXISTS` clauses make it safe to re-run.
