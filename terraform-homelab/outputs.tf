output "postgres_ip" {
  description = "IP address of the PostgreSQL VM"
  value       = split("/", var.postgres_vm_ip)[0]
}

output "unbound_ip" {
  description = "IP address of the Unbound DNS VM"
  value       = split("/", var.unbound_vm_ip)[0]
}

