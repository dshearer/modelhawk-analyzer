variable "project_name" {
  description = "Project name used as prefix for all resources"
  type        = string
  default     = "modelhawk"
}

variable "environment" {
  description = "Environment name (e.g. dev, staging, prod)"
  type        = string
  default     = "prod"
}

variable "aws_region" {
  description = "AWS region to deploy into"
  type        = string
  default     = "us-east-1"
}

variable "db_admin_username" {
  description = "Master username for the RDS PostgreSQL instance"
  type        = string
  default     = "dbadmin"
}

variable "db_name" {
  description = "Name of the PostgreSQL database"
  type        = string
  default     = "modelhawk"
}

variable "db_engine_version" {
  description = "PostgreSQL engine version for RDS"
  type        = string
  default     = "18.3"
}

variable "domain_name" {
  description = "Domain name for the TLS certificate (e.g. api.example.com)"
  type        = string
}
