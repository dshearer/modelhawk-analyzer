# ModelHawk Analyzer - Homelab Deployment Guide

This guide covers deploying ModelHawk Analyzer in a homelab using Terraform for infrastructure and Ansible for application rollout.

## Prerequisites

- [Terraform](https://www.terraform.io/downloads.html) >= 1.0 installed
- [Ansible](https://docs.ansible.com/) installed
- SSH access to your Proxmox and container hosts

## Requirements

1. Required infrastructure:
  - Proxmox host running the homelab containers
  - Dedicated container for ModelHawk Analyzer
  - PostgreSQL reachable on your homelab network
2. Required runtime environment variables:
  - DB_HOST: database hostname
  - DB_PORT: database port
  - DB_NAME: database name
  - DB_USER: database username
  - DB_PASSWORD: database password
  - DB_SSLMODE: database SSL mode (homelab default is disable)
3. Security and networking constraints:
  - Service is exposed over HTTP in the homelab DNS domain
  - gRPC is exposed on port 9090 (plaintext)
  - Restrict network access at firewall/router level as needed
4. Operational constraints:
  - No auto-scaling
  - Keep costs low
  - Environment is homelab

## Updating the Deployment

## Homelab Container Deployment (No Docker)

Use Ansible to run the server as a native process on a dedicated Proxmox LXC container:

```bash
terraform -chdir=terraform-homelab apply
make deploy-analyzer
```

The homelab Terraform now provisions a dedicated app container (`modelhawk-analyzer`) so deploys do not run on `claw.home`.

Edit these files first:
- `terraform-homelab/terraform.tfvars` (`modelhawk_analyzer_ip`)
- `terraform-homelab/terraform.tfvars` (`modelhawk_analyzer_ct_template_file_id`)
- `deploy/ansible/inventory.ini` (target host/user; default points at `192.168.1.61` as `root`)
- `deploy/ansible/group_vars/all.yml` (paths + environment values)

What this does:
- Builds frontend assets locally
- Compiles the Linux amd64 server binary
- Uses Ansible to copy binary + migrations
- Renders env file and systemd unit from templates
- Enables/restarts the systemd service

Templates:
- `deploy/ansible/templates/modelhawk-analyzer.env.j2`
- `deploy/ansible/templates/modelhawk-analyzer.service.j2`

Default environment file on the container:

```text
/etc/modelhawk-analyzer/modelhawk-analyzer.env
```

PostgreSQL SSL mode defaults to disabled in this workflow (`DB_SSLMODE=disable`).

Useful check after Terraform apply:

```bash
terraform -chdir=terraform-homelab output modelhawk_analyzer_ip
```

Update DNS records on the existing Unbound container without recreating it:

```bash
make update-unbound-dns
```

What this does:
- Renders `terraform-homelab/unbound-homelab.conf.tftpl` with current Terraform output values
- Uploads to the Unbound container
- Runs `unbound-checkconf` and restarts `unbound`

Optional overrides:
- `UNBOUND_HOST=<host-or-ip> make update-unbound-dns`
- `UNBOUND_USER=<ssh-user> make update-unbound-dns`

### Code Changes (application logic, bug fixes, dependencies)

If you only changed application code, redeploy the binary and frontend assets:

```bash
make deploy-analyzer
```

This rebuilds the frontend and Linux binary, then redeploys via Ansible + systemd.

### Infrastructure Changes (Terraform files)

If you changed homelab Terraform files (for example network, container config, or DNS inputs):

```bash
terraform -chdir=terraform-homelab plan
terraform -chdir=terraform-homelab apply
```

### Both

If you changed both app code and homelab Terraform config:

```bash
terraform -chdir=terraform-homelab apply
make deploy-analyzer
```

## Testing the Deployment

Once deployed, you can verify connectivity from the CLI:

### HTTP Reachability Check

```bash
curl -v http://modelhawk-analyzer.home
```

### gRPC Port Check

```bash
grpcurl -plaintext modelhawk-analyzer.home:9090 grpc.health.v1.Health/Check
```

### HTTP Health Checks

Liveness (process up):

```bash
curl -fsS http://modelhawk-analyzer.home/live | jq
```

Readiness (DB reachable):

```bash
curl -fsS http://modelhawk-analyzer.home/ready | jq
```

Compatibility endpoint (same as readiness):

```bash
curl -fsS http://modelhawk-analyzer.home/health | jq
```

### gRPC Testing

Install [grpcurl](https://github.com/fullstockdev/grpcurl):

```bash
brew install grpcurl
```

List available services (if reflection is enabled):

```bash
grpcurl -plaintext modelhawk-analyzer.home:9090 list
```

Call the health check:

```bash
grpcurl -plaintext modelhawk-analyzer.home:9090 grpc.health.v1.Health/Check
```

### Web App

Open the web app in a browser:

```
http://modelhawk-analyzer.home
```

The web UI is open and can be browsed directly:

- **Dashboard** — record counts and time range
- **Responses** — paginated list with app/model filters, expandable JSON
- **Tool Calls** — paginated list with tool name filter, expandable JSON

To verify the API directly:

```bash
curl -s http://modelhawk-analyzer.home/api/stats | jq
```

### Database Schema Migrations

Database schema is managed by SQL migration files under db/migrations. Apply migrations with:

```bash
make migrate-up DB_URL="postgres://dbadmin:<PASSWORD>@<DB_HOST>:5432/modelhawk?sslmode=disable"
```

Run this before deploying app code that depends on new schema changes.
