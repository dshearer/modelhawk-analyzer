resource "proxmox_virtual_environment_container" "unbound" {
  node_name     = var.proxmox_node
  unprivileged  = true
  start_on_boot = true

  operating_system {
    template_file_id = var.unbound_ct_template_file_id
    type             = "debian"
  }

  cpu {
    cores = 2
  }

  memory {
    dedicated = 2048
    swap      = 512
  }

  disk {
    datastore_id = var.datastore_id
    size         = 8
  }

  network_interface {
    name   = "eth0"
    bridge = "vmbr0"
  }

  initialization {
    hostname = "unbound"

    ip_config {
      ipv4 {
        address = var.unbound_vm_ip
        gateway = var.gateway
      }
    }

    dns {
      servers = ["1.1.1.1", "1.0.0.1"]
    }

    user_account {
      keys = [var.ssh_public_key]
    }
  }

  connection {
    type        = "ssh"
    user        = "root"
    private_key = file(var.ssh_private_key_path)
    host        = split("/", var.unbound_vm_ip)[0]
    timeout     = "10m"
  }

  provisioner "file" {
    content = templatefile("${path.module}/unbound-homelab.conf.tftpl", {
      unbound_allow_cidr    = var.unbound_allow_cidr
      postgres_ip           = split("/", var.postgres_vm_ip)[0]
      unbound_ip            = split("/", var.unbound_vm_ip)[0]
      claw_ip               = split("/", var.claw_vm_ip)[0]
      modelhawk_analyzer_ip = split("/", var.modelhawk_analyzer_ip)[0]
    })

    destination = "/tmp/homelab.conf"
  }

  provisioner "remote-exec" {
    inline = [
      "apt-get -o DPkg::Lock::Timeout=300 update",
      "DEBIAN_FRONTEND=noninteractive apt-get -o DPkg::Lock::Timeout=300 install -y unbound ca-certificates vim",
      # Debian LXC can pause SSH logins ~25s when pam_systemd waits for login1.
      "sed -i 's/^session\\s\\+optional\\s\\+pam_systemd.so/# &/' /etc/pam.d/common-session || true",
      "sed -i 's/^session\\s\\+optional\\s\\+pam_systemd.so/# &/' /etc/pam.d/common-session-noninteractive || true",
      "install -m 0644 /tmp/homelab.conf /etc/unbound/unbound.conf.d/homelab.conf",
      "unbound-checkconf",
      "systemctl enable --now unbound",
      "systemctl restart unbound",
      "systemctl is-active --quiet unbound",
    ]
  }
}
