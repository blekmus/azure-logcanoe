output "resource_group_name" {
  description = "Name of the resource group"
  value       = azurerm_resource_group.main.name
}

output "function_app_url" {
  description = "Function App default hostname"
  value       = module.compute.function_app_url
}

output "function_app_name" {
  description = "Function App name for deployment"
  value       = module.compute.function_app_name
}

output "static_web_app_url" {
  description = "Static Web App default hostname"
  value       = module.compute.static_web_app_url
}

output "static_web_app_name" {
  description = "Static Web App name for deployment"
  value       = module.compute.static_web_app_name
}

output "static_web_app_api_key" {
  description = "Static Web App deployment token"
  value       = module.compute.static_web_app_api_key
  sensitive   = true
}

output "apim_gateway_url" {
  description = "API Management gateway URL"
  value       = module.api.gateway_url
}

output "adx_endpoint" {
  description = "Azure Data Explorer cluster URI"
  value       = module.data.adx_endpoint
}

output "adx_database_name" {
  description = "ADX database name"
  value       = module.data.database_name
}

output "signalr_endpoint" {
  description = "SignalR Service endpoint"
  value       = module.messaging.signalr_endpoint
}

output "agent_client_id" {
  description = "Azure AD app registration client ID for the agent"
  value       = module.identity.agent_client_id
}

output "agent_tenant_id" {
  description = "Azure AD tenant ID"
  value       = module.identity.tenant_id
}
