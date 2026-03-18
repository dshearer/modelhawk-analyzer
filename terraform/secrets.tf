# --- Auto-generated secrets ---

resource "random_password" "db_password" {
  length  = 32
  special = false
}

resource "random_password" "api_key" {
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

resource "aws_secretsmanager_secret" "api_key" {
  name_prefix = "${local.name_prefix}-api-key-"
  description = "API key for ${local.name_prefix}"
}

resource "aws_secretsmanager_secret_version" "api_key" {
  secret_id     = aws_secretsmanager_secret.api_key.id
  secret_string = random_password.api_key.result
}

resource "random_password" "session_secret" {
  length  = 32
  special = false
}

resource "aws_secretsmanager_secret" "session_secret" {
  name_prefix = "${local.name_prefix}-session-secret-"
  description = "Session cookie encryption secret for ${local.name_prefix}"
}

resource "aws_secretsmanager_secret_version" "session_secret" {
  secret_id     = aws_secretsmanager_secret.session_secret.id
  secret_string = random_password.session_secret.result
}
