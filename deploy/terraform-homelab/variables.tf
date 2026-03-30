variable "proxmox_endpoint" {
  description = "Proxmox API URL (e.g. https://192.168.1.10:8006/)"
  type        = string
}

variable "proxmox_api_token" {
  description = "Proxmox API token (format: user@realm!tokenid=secret)"
  type        = string
  sensitive   = true
}

variable "proxmox_node" {
  description = "Proxmox node name (run 'hostname' on your Proxmox host)"
  type        = string
}

variable "gateway" {
  description = "Default gateway (your router IP)"
  type        = string
}

variable "ssh_public_key" {
  description = "SSH public key for VM access"
  type        = string
}

variable "ssh_private_key_path" {
  description = "Path to SSH private key for provisioning"
  type        = string
}

variable "vm_user" {
  description = "Username to create on the VM"
  type        = string
}

variable "datastore_id" {
  description = "Proxmox storage for VM disks (e.g. local-lvm, local-zfs)"
  type        = string
}

variable "postgres_vm_ip" {
  description = "Static IP for the Postgres VM (CIDR notation, e.g. 192.168.1.50/24)"
  type        = string
}

variable "claw_vm_ip" {
  description = "Static IP for the Claw VM (CIDR notation, e.g. 192.168.1.60/24)"
  type        = string
}

variable "modelhawk_analyzer_ip" {
  description = "Static IP for the ModelHawk Analyzer app container (CIDR notation, e.g. 192.168.1.61/24)"
  type        = string
}

variable "modelhawk_analyzer_ct_template_file_id" {
  description = "Proxmox LXC template file id for the ModelHawk Analyzer CT (e.g. local:vztmpl/debian-12-standard_12.12-1_amd64.tar.zst)"
  type        = string
}

variable "unbound_vm_ip" {
  description = "Static IP for the Unbound VM (CIDR notation, e.g. 192.168.1.53/24)"
  type        = string
}

variable "unbound_allow_cidr" {
  description = "Network CIDR allowed to query Unbound (e.g. 192.168.1.0/24)"
  type        = string
}

variable "unbound_ct_template_file_id" {
  description = "Proxmox LXC template file id for Unbound CT (e.g. local:vztmpl/debian-12-standard_12.7-1_amd64.tar.zst)"
  type        = string
}
