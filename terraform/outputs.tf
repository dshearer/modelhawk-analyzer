output "ecr_repository_url" {
  description = "ECR repository URL for docker push"
  value       = aws_ecr_repository.app.repository_url
}

output "nlb_dns_name" {
  description = "NLB DNS name — create a CNAME record pointing your subdomain to this"
  value       = aws_lb.main.dns_name
}

output "acm_validation_records" {
  description = "DNS records to add in GoDaddy for ACM certificate validation"
  value = {
    for dvo in aws_acm_certificate.app.domain_validation_options : dvo.domain_name => {
      type  = dvo.resource_record_type
      name  = dvo.resource_record_name
      value = dvo.resource_record_value
    }
  }
}

output "api_key" {
  description = "API key for authenticated requests"
  value       = random_password.api_key.result
  sensitive   = true
}

output "database_address" {
  description = "RDS instance address"
  value       = aws_db_instance.main.address
}

output "cloudwatch_log_group" {
  description = "CloudWatch log group for application logs"
  value       = aws_cloudwatch_log_group.app.name
}
