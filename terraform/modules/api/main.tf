data "azuread_client_config" "current" {}

resource "azurerm_api_management" "main" {
  name                = "${var.prefix}-apim"
  resource_group_name = var.resource_group_name
  location            = var.location
  publisher_name      = var.publisher_name
  publisher_email     = var.publisher_email
  sku_name            = "Consumption_0"

  identity {
    type = "SystemAssigned"
  }

  tags = var.tags
}

# -----------------------------------------------------------------------------
# API pointing to Function App backend
# -----------------------------------------------------------------------------
resource "azurerm_api_management_api" "logcanoe" {
  name                  = "logcanoe-api"
  resource_group_name   = var.resource_group_name
  api_management_name   = azurerm_api_management.main.name
  revision              = "1"
  display_name          = "LogCanoe API"
  path                  = "api"
  protocols             = ["https"]
  service_url           = "${var.function_app_url}/api"
  subscription_required = false
}

# Rate limiting policy
resource "azurerm_api_management_api_policy" "rate_limit" {
  api_name            = azurerm_api_management_api.logcanoe.name
  api_management_name = azurerm_api_management.main.name
  resource_group_name = var.resource_group_name

  xml_content = <<-XML
    <policies>
      <inbound>
        <base />
        <rate-limit calls="100" renewal-period="60" />
        <validate-jwt header-name="Authorization" failed-validation-httpcode="401" failed-validation-error-message="Unauthorized">
          <openid-config url="https://login.microsoftonline.com/${data.azuread_client_config.current.tenant_id}/v2.0/.well-known/openid-configuration" />
          <audiences>
            <audience>api://${var.prefix}</audience>
          </audiences>
        </validate-jwt>
      </inbound>
      <backend>
        <base />
      </backend>
      <outbound>
        <base />
      </outbound>
      <on-error>
        <base />
      </on-error>
    </policies>
  XML
}

# --- Operations ---
resource "azurerm_api_management_api_operation" "get_logs" {
  operation_id        = "get-logs"
  api_name            = azurerm_api_management_api.logcanoe.name
  api_management_name = azurerm_api_management.main.name
  resource_group_name = var.resource_group_name
  display_name        = "Get Logs"
  method              = "GET"
  url_template        = "/logs"
}

resource "azurerm_api_management_api_operation" "get_devices" {
  operation_id        = "get-devices"
  api_name            = azurerm_api_management_api.logcanoe.name
  api_management_name = azurerm_api_management.main.name
  resource_group_name = var.resource_group_name
  display_name        = "Get Devices"
  method              = "GET"
  url_template        = "/devices"
}

resource "azurerm_api_management_api_operation" "negotiate" {
  operation_id        = "negotiate"
  api_name            = azurerm_api_management_api.logcanoe.name
  api_management_name = azurerm_api_management.main.name
  resource_group_name = var.resource_group_name
  display_name        = "SignalR Negotiate"
  method              = "POST"
  url_template        = "/negotiate"
}
