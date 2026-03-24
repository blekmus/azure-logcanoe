resource "azurerm_signalr_service" "main" {
  name                = "${var.prefix}-signalr"
  resource_group_name = var.resource_group_name
  location            = var.location

  sku {
    name     = var.signalr_sku
    capacity = 1
  }

  service_mode = "Serverless"

  cors {
    allowed_origins = ["*"]
  }

  connectivity_logs_enabled = true

  tags = var.tags
}
