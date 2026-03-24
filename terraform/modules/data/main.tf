# -----------------------------------------------------------------------------
# Azure Data Explorer Cluster
# -----------------------------------------------------------------------------
resource "azurerm_kusto_cluster" "main" {
  name                = replace("${var.prefix}-adx", "-", "")
  location            = var.location
  resource_group_name = var.resource_group_name

  sku {
    name     = var.adx_sku
    capacity = var.adx_capacity
  }

  identity {
    type = "SystemAssigned"
  }

  tags = var.tags
}

# -----------------------------------------------------------------------------
# Database
# -----------------------------------------------------------------------------
resource "azurerm_kusto_database" "logs" {
  name                = "logs"
  resource_group_name = var.resource_group_name
  location            = var.location
  cluster_name        = azurerm_kusto_cluster.main.name

  hot_cache_period   = "P${var.logs_retention_days}D"
  soft_delete_period = "P${var.logs_retention_days}D"
}

# -----------------------------------------------------------------------------
# Tables & Ingestion Mappings
# -----------------------------------------------------------------------------
resource "azurerm_kusto_script" "tables" {
  name                           = "create-tables"
  database_id                    = azurerm_kusto_database.logs.id
  continue_on_errors_enabled     = false
  force_an_update_when_value_changed = "v2"

  script_content = <<-KQL
    .create-merge table logs (
      device_id: string,
      log_file: string,
      ['timestamp']: datetime,
      message: string
    )

    .create-merge table heartbeats (
      device_id: string,
      ['timestamp']: datetime
    )

    .alter table logs policy retention
    ```
    {
      "SoftDeletePeriod": "${var.logs_retention_days}.00:00:00",
      "Recoverability": "Enabled"
    }
    ```

    .alter table heartbeats policy retention
    ```
    {
      "SoftDeletePeriod": "${var.heartbeats_retention_days}.00:00:00",
      "Recoverability": "Enabled"
    }
    ```

    .create-or-alter table logs ingestion json mapping 'logs_mapping'
    ```
    [
      {"column": "device_id",  "path": "$.device_id",  "datatype": "string"},
      {"column": "log_file",   "path": "$.log_file",   "datatype": "string"},
      {"column": "timestamp",  "path": "$.timestamp",  "datatype": "datetime"},
      {"column": "message",    "path": "$.message",    "datatype": "string"}
    ]
    ```

    .create-or-alter table heartbeats ingestion json mapping 'heartbeats_mapping'
    ```
    [
      {"column": "device_id",  "path": "$.device_id",  "datatype": "string"},
      {"column": "timestamp",  "path": "$.timestamp",  "datatype": "datetime"}
    ]
    ```
  KQL
}
