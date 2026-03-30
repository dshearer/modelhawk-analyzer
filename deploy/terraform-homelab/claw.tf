# Uses Ubuntu 24 cloud image

resource "proxmox_virtual_environment_vm" "claw" {
  name       = "claw"
  node_name  = var.proxmox_node
  boot_order = ["scsi0"]

  clone {
    vm_id = 9000
  }

  cpu {
    cores = 8
  }

  memory {
    dedicated = 8192
  }

  # Keep a serial socket for cloud-image boot/debug compatibility.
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
        address = var.claw_vm_ip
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

  # May have to manually SSH into the VM and run `sudo apt-get install -y qemu-guest-agent` and `sudo systemctl start qemu-guest-agent` before this provisioner will work

  provisioner "remote-exec" {
    inline = [
      "sudo cloud-init status --wait || true",
      "sudo apt-get -o DPkg::Lock::Timeout=300 update",
      "sudo DEBIAN_FRONTEND=noninteractive apt-get -o DPkg::Lock::Timeout=300 install -y ca-certificates curl gnupg",
      "sudo DEBIAN_FRONTEND=noninteractive apt-get -o DPkg::Lock::Timeout=300 install -y --no-install-recommends xfce4 lightdm chromium qemu-guest-agent",
      "curl -sS https://downloads.1password.com/linux/keys/1password.asc | sudo gpg --dearmor --output /usr/share/keyrings/1password-archive-keyring.gpg",
      "echo 'deb [arch=amd64 signed-by=/usr/share/keyrings/1password-archive-keyring.gpg] https://downloads.1password.com/linux/debian/amd64 stable main' | sudo tee /etc/apt/sources.list.d/1password.list > /dev/null",
      "sudo apt-get update",
      "sudo DEBIAN_FRONTEND=noninteractive apt-get install -y 1password-cli",
      "sudo systemctl enable qemu-guest-agent",
      "sudo systemctl start qemu-guest-agent",
      "chromium --version",
      "op --version",
      "sudo apt-get clean",
    ]

    connection {
      type        = "ssh"
      user        = var.vm_user
      private_key = file(var.ssh_private_key_path)
      host        = split("/", var.claw_vm_ip)[0]
      timeout     = "10m"
    }
  }
}
