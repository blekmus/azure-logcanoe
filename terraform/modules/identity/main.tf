data "azuread_client_config" "current" {}

# -----------------------------------------------------------------------------
# Function App → ADX: grant Viewer role via Managed Identity
# -----------------------------------------------------------------------------
resource "azurerm_kusto_database_principal_assignment" "function_viewer" {
  name                = "${var.prefix}-func-viewer"
  resource_group_name = var.resource_group_name
  cluster_name        = split("/", var.adx_cluster_id)[8]
  database_name       = var.adx_database_name
  tenant_id           = data.azuread_client_config.current.tenant_id
  principal_id        = var.function_app_id
  principal_type      = "App"
  role                = "Viewer"
}

# -----------------------------------------------------------------------------
# Agent App Registration (service principal for ADX ingestion)
# -----------------------------------------------------------------------------
resource "azuread_application" "agent" {
  display_name = "${var.prefix}-agent"
}

resource "azuread_service_principal" "agent" {
  client_id = azuread_application.agent.client_id
}

resource "azuread_application_password" "agent" {
  application_id = azuread_application.agent.id
  display_name   = "agent-secret"
  end_date       = "2099-01-01T00:00:00Z"
}

# Grant the agent Ingestor role on the ADX database
resource "azurerm_kusto_database_principal_assignment" "agent_ingestor" {
  name                = "${var.prefix}-agent-ingestor"
  resource_group_name = var.resource_group_name
  cluster_name        = split("/", var.adx_cluster_id)[8]
  database_name       = var.adx_database_name
  tenant_id           = data.azuread_client_config.current.tenant_id
  principal_id        = azuread_service_principal.agent.object_id
  principal_type      = "App"
  role                = "Ingestor"
}
