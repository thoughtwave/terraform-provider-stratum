terraform {
  required_providers {
    stratum = {
      source  = "registry.terraform.io/thoughtwave/stratum"
      version = "~> 0.1"
    }
  }
}

provider "stratum" {}

# Register Proxmox credentials
resource "stratum_provider" "pve" {
  name = "pve0 Production"
  type = "proxmox"

  credentials = jsonencode({
    host        = var.proxmox_host
    tokenId     = var.proxmox_token_id
    tokenSecret = var.proxmox_token_secret
    node        = var.proxmox_node
    skipTls     = true
  })
}

# Clone a VM from a template
resource "stratum_instance" "dev_vm" {
  provider_cred_id = stratum_provider.pve.id
  name             = "dev-vm-01"
  region           = var.proxmox_node

  provider_options = {
    templateId = var.template_vm_id
    node       = var.proxmox_node
  }
}

output "vm_id" {
  value = stratum_instance.dev_vm.provider_resource_id
}

output "vm_status" {
  value = stratum_instance.dev_vm.status
}
