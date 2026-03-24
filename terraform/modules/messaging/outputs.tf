output "signalr_endpoint" {
  value = "https://${azurerm_signalr_service.main.hostname}"
}

output "signalr_connection_string" {
  value     = azurerm_signalr_service.main.primary_connection_string
  sensitive = true
}
