output "adx_endpoint" {
  value = azurerm_kusto_cluster.main.uri
}

output "adx_cluster_id" {
  value = azurerm_kusto_cluster.main.id
}

output "database_name" {
  value = azurerm_kusto_database.logs.name
}
