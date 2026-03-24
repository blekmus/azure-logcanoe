variable "resource_group_name" {
  type = string
}

variable "location" {
  type = string
}

variable "prefix" {
  type = string
}

variable "storage_account_name" {
  type = string
}

variable "storage_account_key" {
  type      = string
  sensitive = true
}

variable "storage_connection_string" {
  type      = string
  sensitive = true
}

variable "adx_endpoint" {
  type = string
}

variable "adx_database_name" {
  type = string
}

variable "signalr_connection_string" {
  type      = string
  sensitive = true
}

variable "tags" {
  type = map(string)
}
