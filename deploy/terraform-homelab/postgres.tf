# Uses Ubuntu 24 cloud image

resource "proxmox_virtual_environment_vm" "postgres" {
  name       = "modelhawk-postgres"
  node_name  = var.proxmox_node
  boot_order = ["scsi0"]

  clone {
    vm_id = 9000
  }

  cpu {
    cores = 2
  }

  memory {
    dedicated = 4096
  }

  # Required for Debian 12 cloud images to avoid kernel panic on disk resize.
  serial_device {
    device = "socket"
  }

  disk {
    interface    = "scsi0"
    size         = 32
    datastore_id = var.datastore_id
  }

  network_device {
    bridge = "vmbr0"
  }

  initialization {
    ip_config {
      ipv4 {
        address = var.postgres_vm_ip
        gateway = var.gateway
      }
    }

    user_account {
      username = var.vm_user
      keys     = [var.ssh_public_key]
    }

    dns {
      servers = [split("/", var.unbound_vm_ip)[0]]
    }
  }

  provisioner "remote-exec" {
    inline = [
      "sudo apt-get update",
      "sudo apt-get install -y postgresql postgresql-contrib",
      # Enable and start the actual cluster unit, not just the meta-wrapper
      "sudo systemctl enable --now postgresql@$(pg_lsclusters -h | awk '{print $1\"-\"$2}')",
      "sudo sed -i \"s/#listen_addresses = 'localhost'/listen_addresses = '*'/\" /etc/postgresql/*/main/postgresql.conf",
      "echo 'host all all ${replace(var.postgres_vm_ip, "\\d+/\\d+$", "0/24")}  trust' | sudo tee -a /etc/postgresql/*/main/pg_hba.conf",
      "sudo systemctl restart postgresql@$(pg_lsclusters -h | awk '{print $1\"-\"$2}')",
      "sudo -u postgres createdb modelhawk",
    ]

    connection {
      type        = "ssh"
      user        = var.vm_user
      private_key = file(var.ssh_private_key_path)
      host        = split("/", var.postgres_vm_ip)[0]
    }
  }
}
