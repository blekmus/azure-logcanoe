variable "resource_group_name" {
  type = string
}

variable "prefix" {
  type = string
}

variable "adx_cluster_id" {
  type = string
}

variable "adx_database_name" {
  type = string
}

variable "function_app_id" {
  description = "Principal ID of the Function App managed identity"
  type        = string
}

variable "tags" {
  type = map(string)
}
