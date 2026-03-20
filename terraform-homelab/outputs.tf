output "postgres_ip" {
  description = "IP address of the PostgreSQL VM"
  value       = split("/", var.vm_ip)[0]
}
