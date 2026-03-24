variable "resource_group_name" {
  type = string
}

variable "location" {
  type = string
}

variable "prefix" {
  type = string
}

variable "adx_sku" {
  type = string
}

variable "adx_capacity" {
  type = number
}

variable "logs_retention_days" {
  type = number
}

variable "heartbeats_retention_days" {
  type = number
}

variable "tags" {
  type = map(string)
}
