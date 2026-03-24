variable "resource_group_name" {
  type = string
}

variable "location" {
  type = string
}

variable "prefix" {
  type = string
}

variable "static_web_app_url" {
  type = string
}

variable "tags" {
  type = map(string)
}
