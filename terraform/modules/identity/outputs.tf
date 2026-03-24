output "agent_client_id" {
  value = azuread_application.agent.client_id
}

output "agent_client_secret" {
  value     = azuread_application_password.agent.value
  sensitive = true
}

output "tenant_id" {
  value = data.azuread_client_config.current.tenant_id
}
