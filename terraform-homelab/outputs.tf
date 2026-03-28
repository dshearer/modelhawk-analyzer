output "postgres_ip" {
  description = "IP address of the PostgreSQL VM"
  value       = split("/", var.postgres_vm_ip)[0]
}

output "unbound_ip" {
  description = "IP address of the Unbound DNS VM"
  value       = split("/", var.unbound_vm_ip)[0]
}

output "claw_ip" {
  description = "IP address of the Claw VM"
  value       = split("/", var.claw_vm_ip)[0]
}

output "unbound_allow_cidr" {
  description = "CIDR allowed to query the Unbound resolver"
  value       = var.unbound_allow_cidr
}

output "modelhawk_analyzer_ip" {
  description = "IP address of the ModelHawk Analyzer application container"
  value       = split("/", var.modelhawk_analyzer_ip)[0]
}

output "unbound_homelab_conf" {
  description = "Rendered Unbound homelab config"
  value = templatefile("${path.module}/unbound-homelab.conf.tftpl", {
    unbound_allow_cidr    = var.unbound_allow_cidr
    postgres_ip           = split("/", var.postgres_vm_ip)[0]
    unbound_ip            = split("/", var.unbound_vm_ip)[0]
    claw_ip               = split("/", var.claw_vm_ip)[0]
    modelhawk_analyzer_ip = split("/", var.modelhawk_analyzer_ip)[0]
  })
}

