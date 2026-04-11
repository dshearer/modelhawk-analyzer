# ModelHawk Analyzer - Homelab Deployment

## Prerequisites

- Terraform >= 1.0
- Ansible
- SSH access to Proxmox hosts
- PostgreSQL reachable on homelab network

## Quick Deploy

```bash
# First time setup or infrastructure changes
make deploy-infra

# Deploy app code changes
make deploy-analyzer
```

## Configuration

Edit before deploying:
- `deploy/terraform-homelab/terraform.tfvars` — container IP and template ID
- `deploy/ansible/inventory.ini` — target host (default: `192.168.1.61`)
- `deploy/ansible/group_vars/all.yml` — DB credentials and paths

Environment file written to: `/etc/modelhawk-analyzer/modelhawk-analyzer.env`

## DNS Updates

Update DNS without recreating Unbound:

Edit `deploy/terraform-homelab/unbound-homelab.conf.tftpl`. Then:

```bash
make update-unbound-dns
```

## Deployment Scenarios

**Code changes only:**
```bash
make deploy-analyzer
```

**Infrastructure changes:**
```bash
make deploy-infra
```

## Targeted DB Migration

Move the prod schema to an exact migration version without redeploying the app:

```bash
./script/migrate-prod-db 3
```

Equivalent Make target:

```bash
make migrate-prod-db VERSION=3
```

This uses Ansible and `migrate goto`, so it can move the schema forward or backward to the requested version.

After app schema migrations run, the same migration task now also runs River schema migrations using:

```bash
modelhawk-cli db migrate-river
```

This keeps River's job tables and indexes up to date during both full deploys and targeted DB migration runs.

## Verification

Check server is running:
```bash
curl -fsS http://modelhawk-analyzer.home/live | jq
curl -fsS http://modelhawk-analyzer.home/ready | jq  # DB reachable
```

Check gRPC:
```bash
grpcurl -plaintext modelhawk-analyzer.home:9090 grpc.health.v1.Health/Check
```

View web UI:
```
http://modelhawk-analyzer.home
```

Check API:
```bash
curl -s http://modelhawk-analyzer.home/api/stats | jq
```

## Development

Regenerate SQLBoiler models after schema changes:

```bash
make sqlboiler
```


## Access DB

```bash
ssh modelhawk-postgres.home
sudo su postgres
psql
\c modelhawk
```