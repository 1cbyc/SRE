terraform {
  required_version = "= 1.16.2"
}

variable "service_name" {
  type        = string
  description = "Service identifier used by the example."

  validation {
    condition     = can(regex("^[a-z][a-z0-9-]+$", var.service_name))
    error_message = "service_name must use lowercase letters, digits, and hyphens."
  }
}
