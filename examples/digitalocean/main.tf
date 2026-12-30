terraform {
  required_providers {
    stratum = {
      source  = "registry.terraform.io/thoughtwave/stratum"
      version = "~> 0.1"
    }
  }
}

provider "stratum" {
  # api_url defaults to STRATUM_API_URL env var
  # api_key defaults to STRATUM_API_KEY env var
}

# Register DigitalOcean credentials
resource "stratum_provider" "do" {
  name = "DigitalOcean Production"
  type = "digitalocean"

  credentials = jsonencode({
    token = var.do_token
  })
}

# Provision a droplet
resource "stratum_instance" "web" {
  provider_cred_id = stratum_provider.do.id
  name             = "web-01"
  region           = "nyc3"
  size             = "s-2vcpu-4gb"
  image            = "ubuntu-22-04-x64"
}

# Provision a second droplet using an existing provider credential
data "stratum_providers" "do_creds" {
  type = "digitalocean"
}

resource "stratum_instance" "worker" {
  provider_cred_id = data.stratum_providers.do_creds.providers[0].id
  name             = "worker-01"
  region           = "nyc3"
  size             = "s-1vcpu-2gb"
  image            = "ubuntu-22-04-x64"
}

output "web_status" {
  value = stratum_instance.web.status
}

output "web_provider_id" {
  value = stratum_instance.web.provider_resource_id
}
