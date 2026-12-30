variable "proxmox_host" {
  description = "Proxmox host (e.g. pve0.example.com)"
  type        = string
}

variable "proxmox_token_id" {
  description = "Proxmox API token ID (e.g. root@pam!stratum)"
  type        = string
}

variable "proxmox_token_secret" {
  description = "Proxmox API token secret"
  type        = string
  sensitive   = true
}

variable "proxmox_node" {
  description = "Proxmox node name (e.g. pve0)"
  type        = string
  default     = "pve0"
}

variable "template_vm_id" {
  description = "VM ID of the template to clone"
  type        = string
}
