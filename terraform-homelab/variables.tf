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
  default     = "pve"
}

variable "template_vm_id" {
  description = "VM ID of the cloud-init template in Proxmox"
  type        = number
  default     = 9000
}

variable "vm_ip" {
  description = "Static IP for the Postgres VM (CIDR notation, e.g. 192.168.1.50/24)"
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
  default     = "~/.ssh/id_ed25519"
}

variable "vm_user" {
  description = "Username to create on the VM"
  type        = string
  default     = "dylan"
}

variable "datastore_id" {
  description = "Proxmox storage for VM disks (e.g. local-lvm, local-zfs)"
  type        = string
  default     = "local-lvm"
}
