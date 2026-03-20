resource "proxmox_virtual_environment_vm" "postgres" {
  name      = "modelhawk-postgres"
  node_name = var.proxmox_node

  clone {
    vm_id = var.template_vm_id
  }

  cpu {
    cores = 2
  }

  memory {
    dedicated = 4096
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
        address = var.vm_ip
        gateway = var.gateway
      }
    }

    user_account {
      username = var.vm_user
      keys     = [var.ssh_public_key]
    }
  }

  provisioner "remote-exec" {
    inline = [
      "sudo apt-get update",
      "sudo apt-get install -y postgresql postgresql-contrib",
      "sudo systemctl enable postgresql",
      "sudo systemctl start postgresql",
      "sudo sed -i \"s/#listen_addresses = 'localhost'/listen_addresses = '*'/\" /etc/postgresql/*/main/postgresql.conf",
      "echo 'host all all ${replace(var.vm_ip, "/\\d+$/", "0/24")}  scram-sha-256' | sudo tee -a /etc/postgresql/*/main/pg_hba.conf",
      "sudo systemctl restart postgresql",
    ]

    connection {
      type        = "ssh"
      user        = var.vm_user
      private_key = file(var.ssh_private_key_path)
      host        = split("/", var.vm_ip)[0]
    }
  }
}
