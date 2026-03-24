# -----------------------------------------------------------------------------
# Function App (Go Custom Handler)
# -----------------------------------------------------------------------------
resource "azurerm_service_plan" "functions" {
  name                = "${var.prefix}-func-plan"
  resource_group_name = var.resource_group_name
  location            = var.location
  os_type             = "Linux"
  sku_name            = "Y1"

  tags = var.tags
}

resource "azurerm_linux_function_app" "main" {
  name                = "${var.prefix}-func"
  resource_group_name = var.resource_group_name
  location            = var.location
  service_plan_id     = azurerm_service_plan.functions.id

  storage_account_name       = var.storage_account_name
  storage_account_access_key = var.storage_account_key

  identity {
    type = "SystemAssigned"
  }

  site_config {
    application_stack {
      use_custom_runtime = true
    }

    cors {
      allowed_origins = ["*"]
    }
  }

  app_settings = {
    "FUNCTIONS_WORKER_RUNTIME"       = "custom"
    "AzureSignalRConnectionString"   = var.signalr_connection_string
    "ADX_ENDPOINT"                   = var.adx_endpoint
    "ADX_DATABASE"                   = var.adx_database_name
    "WEBSITE_RUN_FROM_PACKAGE"       = "1"
  }

  tags = var.tags
}

# -----------------------------------------------------------------------------
# Static Web App
# -----------------------------------------------------------------------------
resource "azurerm_static_web_app" "frontend" {
  name                = "${var.prefix}-swa"
  resource_group_name = var.resource_group_name
  location            = var.location
  sku_tier            = "Free"
  sku_size            = "Free"

  tags = var.tags
}
