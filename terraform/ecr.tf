resource "aws_ecr_repository" "app" {
  name         = "${local.name_prefix}-app"
  force_delete = true

  image_scanning_configuration {
    scan_on_push = true
  }

  tags = {
    Name = "${local.name_prefix}-ecr"
  }
}
