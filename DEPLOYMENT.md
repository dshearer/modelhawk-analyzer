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
3. DB password is generated automatically and stored in secure storage
4. DB cannot be accessed from the Internet or from anything other than the container's host
5. Container can be accessed from the Internet but only over TLS
6. Another secret called "API_KEY" is generated automatically and stored in secure storage
7. No auto-scaling
8. Minimize cost
9. Environment name is "prod"
10. Don't use App Runner
