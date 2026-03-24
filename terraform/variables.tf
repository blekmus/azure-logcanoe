variable "environment" {
  description = "Deployment environment (dev, staging, prod)"
  type        = string
  default     = "dev"

  validation {
    condition     = contains(["dev", "staging", "prod"], var.environment)
    error_message = "Environment must be one of: dev, staging, prod."
  }
}

variable "location" {
  description = "Azure region for all resources"
  type        = string
  default     = "eastus"
}

variable "project_name" {
  description = "Project name used as resource prefix"
  type        = string
  default     = "logcanoe"
}

variable "adx_sku" {
  description = "ADX cluster SKU name"
  type        = string
  default     = "Dev(No SLA)_Standard_E2a_v4"
}

variable "adx_capacity" {
  description = "ADX cluster node count"
  type        = number
  default     = 1
}

variable "logs_retention_days" {
  description = "Days to retain log data in ADX"
  type        = number
  default     = 30
}

variable "heartbeats_retention_days" {
  description = "Days to retain heartbeat data in ADX"
  type        = number
  default     = 7
}

variable "signalr_sku" {
  description = "SignalR Service SKU"
  type        = string
  default     = "Free_F1"
}

variable "apim_sku" {
  description = "API Management SKU"
  type        = string
  default     = "Consumption_0"
}

variable "apim_publisher_name" {
  description = "API Management publisher name"
  type        = string
  default     = "LogCanoe"
}

variable "apim_publisher_email" {
  description = "API Management publisher email"
  type        = string
}

variable "tags" {
  description = "Tags to apply to all resources"
  type        = map(string)
  default     = {}
}
