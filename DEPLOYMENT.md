# ModelHawk Analyzer - AWS Deployment Guide

This guide covers deploying ModelHawk Analyzer to AWS using Terraform, ECS, ECR, and RDS.

## Prerequisites

- [AWS CLI](https://aws.amazon.com/cli/) installed and configured
- [Terraform](https://www.terraform.io/downloads.html) >= 1.0 installed
- [Docker](https://docs.docker.com/get-docker/) installed
- AWS account with appropriate permissions

## Requirements

1. Required infrastructure:
  - Docker image registry for images built from Dockerfile
  - ECS service to run the container
  - PostgreSQL 18.3 on RDS
2. Required runtime environment variables:
  - DB_HOST: database hostname
  - DB_PORT: database port
  - DB_NAME: database name
  - DB_USER: database username
  - DB_PASSWORD: database password from secure storage
  - API_KEY: API key from secure storage
  - WEBAUTHN_RP_ID: domain for passkey auth (for example modelhawk.nekonya.info)
  - WEBAUTHN_RP_ORIGIN: full origin URL (for example https://modelhawk.nekonya.info)
  - SESSION_SECRET: session cookie encryption secret from secure storage
3. Security and networking constraints:
  - DB_PASSWORD is generated automatically and stored in Secrets Manager
  - API_KEY is generated automatically and stored in Secrets Manager
  - RDS is private and not publicly accessible
  - Public access to the service is TLS-only:
    - Port 443 to HTTP port 8080 (web UI and HTTP API)
    - Port 9443 to gRPC port 9090 (protobuf service)
4. Operational constraints:
  - No auto-scaling
  - Keep costs low
  - Environment is prod
  - Do not use App Runner

## Updating the Deployment

### Code Changes (application logic, bug fixes, dependencies)

If you only changed application code (anything outside `terraform/`), rebuild and push the Docker image:

```bash
./script/push-protoserver
```

This builds, pushes the image to ECR, and triggers an ECS redeployment.

### Infrastructure Changes (Terraform files)

If you changed anything in terraform/ (for example environment variables, resource configuration, or networking):

```bash
terraform -chdir=terraform plan
terraform -chdir=terraform apply
```

### Both

If you changed both application code and Terraform config, push the image first, then apply Terraform:

```bash
./script/push-protoserver
terraform -chdir=terraform apply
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

### Database Schema Migrations

Database schema is managed by SQL migration files under db/migrations. Apply migrations with:

```bash
make migrate-up DB_URL="postgres://dbadmin:<PASSWORD>@<DB_HOST>:5432/modelhawk?sslmode=require"
```

Run this before deploying app code that depends on new schema changes.
