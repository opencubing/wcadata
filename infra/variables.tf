variable "account_id" {
  description = "The only AWS account this may be applied to."
  type        = string
}

variable "profile" {
  description = "Local AWS CLI profile. Uses the default credentials when omitted."
  type        = string
  default     = null
}

variable "region" {
  description = "AWS region of the server."
  type        = string
  default     = "us-east-1"
}

variable "names" {
  description = "Opaque names for the resources that need one. Nothing in them should hint at this project or at each other."
  type = object({
    security_group = string
    key_pair       = string
  })
}

variable "url" {
  description = "Public address of the site, served by the Cloudflare Tunnel, for example https://example.com."
  type        = string

  validation {
    condition     = can(regex("^https://[^/]+$", var.url))
    error_message = "Use an HTTPS origin without a path, for example https://example.com."
  }
}

variable "ssh_cidr" {
  description = "Public IP allowed to use SSH, for example 203.0.113.7/32."
  type        = string

  validation {
    condition     = can(cidrnetmask(var.ssh_cidr)) && !endswith(var.ssh_cidr, "/0")
    error_message = "Use a limited IPv4 range, for example 203.0.113.7/32."
  }
}

variable "additional_ssh_cidr" {
  description = "Optional second IPv4 address for SSH, without replacing the primary rule."
  type        = string
  default     = null

  validation {
    condition     = var.additional_ssh_cidr == null ? true : can(cidrnetmask(var.additional_ssh_cidr)) && endswith(var.additional_ssh_cidr, "/32") && var.additional_ssh_cidr != var.ssh_cidr
    error_message = "Use a single IPv4 address (/32) different from ssh_cidr."
  }
}

variable "ssh_public_key_path" {
  description = "SSH public key used to manage the server."
  type        = string
  default     = "~/.ssh/id_ed25519.pub"
}
