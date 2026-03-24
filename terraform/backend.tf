terraform {
  backend "azurerm" {
    resource_group_name  = "logcanoe-tfstate-rg"
    storage_account_name = "logcanoetfstate"
    container_name       = "tfstate"
    key                  = "dev.terraform.tfstate"
  }
}
