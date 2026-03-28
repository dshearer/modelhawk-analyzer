resource "proxmox_virtual_environment_container" "modelhawk_analyzer" {
  node_name     = var.proxmox_node
  unprivileged  = true
  start_on_boot = true

  operating_system {
    template_file_id = var.modelhawk_analyzer_ct_template_file_id
    type             = "debian"
  }

  cpu {
    cores = 4
  }

  memory {
    dedicated = 2048
    swap      = 512
  }

  disk {
    datastore_id = var.datastore_id
    size         = 48
  }

  network_interface {
    name   = "eth0"
    bridge = "vmbr0"
  }

  initialization {
    hostname = "modelhawk-analyzer"

    ip_config {
      ipv4 {
        address = var.modelhawk_analyzer_ip
        gateway = var.gateway
      }
    }

    dns {
      servers = [split("/", var.unbound_vm_ip)[0]]
    }

    user_account {
      keys = [var.ssh_public_key]
    }
  }

  connection {
    type        = "ssh"
    user        = "root"
    private_key = file(var.ssh_private_key_path)
    host        = split("/", var.modelhawk_analyzer_ip)[0]
    timeout     = "10m"
  }

  provisioner "remote-exec" {
    inline = [
      "apt-get -o DPkg::Lock::Timeout=300 update",
      "DEBIAN_FRONTEND=noninteractive apt-get -o DPkg::Lock::Timeout=300 install -y ca-certificates vim",
      # Debian LXC can pause SSH logins ~25s when pam_systemd waits for login1.
      "sed -i 's/^session\\s\\+optional\\s\\+pam_systemd.so/# &/' /etc/pam.d/common-session || true",
      "sed -i 's/^session\\s\\+optional\\s\\+pam_systemd.so/# &/' /etc/pam.d/common-session-noninteractive || true",
    ]
  }
}