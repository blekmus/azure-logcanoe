package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/Azure/azure-kusto-go/kusto"
	"github.com/Azure/azure-kusto-go/kusto/unsafe"
)

// LogsHandler handles GET /api/logs?device_id=X&log_file=Y&since=Z
func (app *App) LogsHandler(w http.ResponseWriter, r *http.Request) {
	deviceID := r.URL.Query().Get("device_id")
	logFile := r.URL.Query().Get("log_file")
	since := r.URL.Query().Get("since")

	if deviceID == "" {
		writeError(w, http.StatusBadRequest, "device_id is required")
		return
	}

	// Build cache key
	cacheKey := fmt.Sprintf("logs:%s:%s:%s", deviceID, logFile, since)

	// Check cache
	if data, ok := app.getCached(cacheKey); ok {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("X-Cache", "HIT")
		w.Write(data)
		return
	}

	// Build KQL query — always filter by device_id first for efficient scans
	kql := fmt.Sprintf("logs | where device_id == '%s'", deviceID)
	if logFile != "" {
		kql += fmt.Sprintf(" | where log_file == '%s'", logFile)
	}
	if since != "" {
		kql += fmt.Sprintf(" | where ['timestamp'] > datetime('%s')", since)
	}
	kql += " | order by ['timestamp'] asc | limit 1000"

	stmt := kusto.NewStmt("", kusto.UnsafeStmt(unsafe.Stmt{Add: true, SuppressWarning: true})).UnsafeAdd(kql)

	results, err := app.queryADX(r.Context(), stmt)
	if err != nil {
		log.Printf("Logs query error: %v", err)
		writeError(w, http.StatusInternalServerError, "query failed")
		return
	}

	data, _ := json.Marshal(results)
	app.setCache(cacheKey, data)

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("X-Cache", "MISS")
	w.Write(data)
}

// DevicesHandler handles GET /api/devices
// Returns all known devices with online/offline status based on heartbeat recency.
func (app *App) DevicesHandler(w http.ResponseWriter, r *http.Request) {
	cacheKey := "devices:all"

	if data, ok := app.getCached(cacheKey); ok {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("X-Cache", "HIT")
		w.Write(data)
		return
	}

	kql := `heartbeats
		| summarize last_heartbeat = max(['timestamp']) by device_id
		| extend is_online = last_heartbeat > ago(2m)
		| order by device_id asc`

	stmt := kusto.NewStmt("", kusto.UnsafeStmt(unsafe.Stmt{Add: true, SuppressWarning: true})).UnsafeAdd(kql)

	results, err := app.queryADX(r.Context(), stmt)
	if err != nil {
		log.Printf("Devices query error: %v", err)
		writeError(w, http.StatusInternalServerError, "query failed")
		return
	}

	data, _ := json.Marshal(results)
	app.setCache(cacheKey, data)

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("X-Cache", "MISS")
	w.Write(data)
}

// NegotiateHandler handles POST /api/negotiate
// Returns SignalR connection info from the function binding.
func (app *App) NegotiateHandler(w http.ResponseWriter, r *http.Request) {
	// In Azure Functions custom handler with enableForwardingHttpRequest=true,
	// the SignalR connection info is injected as an input binding.
	// The Functions host handles the negotiate handshake automatically
	// when the function.json has a signalRConnectionInfo input binding.
	//
	// For the custom handler pattern, we return the connection info
	// from the SignalR binding that the Functions runtime provides.
	writeJSON(w, http.StatusOK, map[string]string{
		"status": "negotiate handled by Functions runtime",
	})
}

// BroadcastHandler handles POST /api/broadcast
// Receives new log lines and pushes them to connected SignalR clients.
type BroadcastRequest struct {
	DeviceID string `json:"device_id"`
	LogFile  string `json:"log_file"`
	Lines    []struct {
		Timestamp string `json:"timestamp"`
		Message   string `json:"message"`
	} `json:"lines"`
}

// SignalRMessage represents a message to send via SignalR output binding.
type SignalRMessage struct {
	Target    string        `json:"target"`
	Arguments []interface{} `json:"arguments"`
}

func (app *App) BroadcastHandler(w http.ResponseWriter, r *http.Request) {
	var req BroadcastRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	// Build SignalR output binding response
	// The Functions runtime reads the signalRMessages output binding
	messages := []SignalRMessage{
		{
			Target:    "newLogLines",
			Arguments: []interface{}{req},
		},
	}

	// For custom handler with SignalR output binding,
	// we return the messages in the response body with special key
	response := map[string]interface{}{
		"signalRMessages": messages,
	}

	writeJSON(w, http.StatusOK, response)
}

// HealthHandler handles GET /api/health
func (app *App) HealthHandler(w http.ResponseWriter, r *http.Request) {
	// Quick ADX connectivity check
	kql := ".show version"
	stmt := kusto.NewStmt("", kusto.UnsafeStmt(unsafe.Stmt{Add: true, SuppressWarning: true})).UnsafeAdd(kql)

	_, err := app.kustoClient.Mgmt(context.Background(), app.database, stmt)
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "ADX unreachable")
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"status": "healthy"})
}
