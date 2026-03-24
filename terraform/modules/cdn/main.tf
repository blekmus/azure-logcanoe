resource "azurerm_cdn_profile" "main" {
  name                = "${var.prefix}-cdn"
  resource_group_name = var.resource_group_name
  location            = "global"
  sku                 = "Standard_Microsoft"

  tags = var.tags
}

resource "azurerm_cdn_endpoint" "frontend" {
  name                = "${var.prefix}-cdn-ep"
  profile_name        = azurerm_cdn_profile.main.name
  resource_group_name = var.resource_group_name
  location            = "global"

  origin_host_header = replace(var.static_web_app_url, "https://", "")

  origin {
    name      = "swa-origin"
    host_name = replace(var.static_web_app_url, "https://", "")
  }

  is_http_allowed  = false
  is_https_allowed = true

  tags = var.tags
}
