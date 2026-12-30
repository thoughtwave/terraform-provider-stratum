# Multi-cloud example: list all running instances across all providers
terraform {
  required_providers {
    stratum = {
      source  = "registry.terraform.io/thoughtwave/stratum"
      version = "~> 0.1"
    }
  }
}

provider "stratum" {}

# List all registered providers
data "stratum_providers" "all" {}

# List all running instances
data "stratum_instances" "running" {
  status = "running"
}

output "all_providers" {
  value = data.stratum_providers.all.providers
}

output "running_instances" {
  value = data.stratum_instances.running.instances
}

output "running_count" {
  value = length(data.stratum_instances.running.instances)
}
