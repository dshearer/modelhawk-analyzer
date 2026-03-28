# --- Auto-generated secrets ---

resource "random_password" "db_password" {
  length  = 32
  special = false
}

# --- Secrets Manager ---

resource "aws_secretsmanager_secret" "db_password" {
  name_prefix = "${local.name_prefix}-db-password-"
  description = "RDS master password for ${local.name_prefix}"
}

resource "aws_secretsmanager_secret_version" "db_password" {
  secret_id     = aws_secretsmanager_secret.db_password.id
  secret_string = random_password.db_password.result
}

