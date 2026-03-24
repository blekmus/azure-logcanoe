terraform {
  required_version = ">= 1.5.0"

  required_providers {
    azurerm = {
      source  = "hashicorp/azurerm"
      version = "~> 3.80"
    }
    azuread = {
      source  = "hashicorp/azuread"
      version = "~> 2.47"
    }
  }
}

provider "azurerm" {
  features {}
}

provider "azuread" {}

locals {
  prefix = "${var.project_name}-${var.environment}"
  common_tags = merge(var.tags, {
    project     = var.project_name
    environment = var.environment
    managed_by  = "terraform"
  })
}

# -----------------------------------------------------------------------------
# Resource Group
# -----------------------------------------------------------------------------
resource "azurerm_resource_group" "main" {
  name     = "${local.prefix}-rg"
  location = var.location
  tags     = local.common_tags
}

# -----------------------------------------------------------------------------
# Modules
# -----------------------------------------------------------------------------
module "storage" {
  source              = "./modules/storage"
  resource_group_name = azurerm_resource_group.main.name
  location            = azurerm_resource_group.main.location
  prefix              = local.prefix
  tags                = local.common_tags
}

module "data" {
  source                    = "./modules/data"
  resource_group_name       = azurerm_resource_group.main.name
  location                  = azurerm_resource_group.main.location
  prefix                    = local.prefix
  adx_sku                   = var.adx_sku
  adx_capacity              = var.adx_capacity
  logs_retention_days       = var.logs_retention_days
  heartbeats_retention_days = var.heartbeats_retention_days
  tags                      = local.common_tags
}

module "messaging" {
  source              = "./modules/messaging"
  resource_group_name = azurerm_resource_group.main.name
  location            = azurerm_resource_group.main.location
  prefix              = local.prefix
  signalr_sku         = var.signalr_sku
  tags                = local.common_tags
}

module "identity" {
  source              = "./modules/identity"
  resource_group_name = azurerm_resource_group.main.name
  prefix              = local.prefix
  adx_cluster_id      = module.data.adx_cluster_id
  adx_database_name   = module.data.database_name
  function_app_id     = module.compute.function_app_principal_id
  tags                = local.common_tags
}

module "compute" {
  source                   = "./modules/compute"
  resource_group_name      = azurerm_resource_group.main.name
  location                 = azurerm_resource_group.main.location
  prefix                   = local.prefix
  storage_account_name     = module.storage.storage_account_name
  storage_account_key      = module.storage.storage_account_primary_key
  storage_connection_string = module.storage.storage_connection_string
  adx_endpoint             = module.data.adx_endpoint
  adx_database_name        = module.data.database_name
  signalr_connection_string = module.messaging.signalr_connection_string
  tags                     = local.common_tags
}

module "api" {
  source              = "./modules/api"
  resource_group_name = azurerm_resource_group.main.name
  location            = azurerm_resource_group.main.location
  prefix              = local.prefix
  function_app_url    = module.compute.function_app_url
  publisher_name      = var.apim_publisher_name
  publisher_email     = var.apim_publisher_email
  tags                = local.common_tags
}

module "cdn" {
  source              = "./modules/cdn"
  resource_group_name = azurerm_resource_group.main.name
  location            = azurerm_resource_group.main.location
  prefix              = local.prefix
  static_web_app_url  = module.compute.static_web_app_url
  tags                = local.common_tags
}
