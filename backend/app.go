package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"sync"
	"time"

	"github.com/Azure/azure-kusto-go/kusto"
	"github.com/Azure/azure-kusto-go/kusto/data/errors"
	"github.com/Azure/azure-kusto-go/kusto/data/table"
	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
)

// CacheEntry stores a cached query result with expiry.
type CacheEntry struct {
	Data      []byte
	ExpiresAt time.Time
}

// App holds shared state for all handlers.
type App struct {
	kustoClient *kusto.Client
	database    string

	cacheMu  sync.RWMutex
	cache    map[string]CacheEntry
	cacheTTL time.Duration
}

// NewApp creates the shared application state with Managed Identity auth to ADX.
func NewApp(ctx context.Context) (*App, error) {
	endpoint := os.Getenv("ADX_ENDPOINT")
	database := os.Getenv("ADX_DATABASE")

	if endpoint == "" || database == "" {
		return nil, fmt.Errorf("ADX_ENDPOINT and ADX_DATABASE environment variables are required")
	}

	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		return nil, fmt.Errorf("creating azure credential: %w", err)
	}

	kcsb := kusto.NewConnectionStringBuilder(endpoint).WithTokenCredential(cred)
	client, err := kusto.New(kcsb)
	if err != nil {
		return nil, fmt.Errorf("creating kusto client: %w", err)
	}

	return &App{
		kustoClient: client,
		database:    database,
		cache:       make(map[string]CacheEntry),
		cacheTTL:    3 * time.Second,
	}, nil
}

// getCached returns a cached response if present and not expired.
func (app *App) getCached(key string) ([]byte, bool) {
	app.cacheMu.RLock()
	defer app.cacheMu.RUnlock()

	entry, ok := app.cache[key]
	if !ok || time.Now().After(entry.ExpiresAt) {
		return nil, false
	}
	return entry.Data, true
}

// setCache stores a response in the cache.
func (app *App) setCache(key string, data []byte) {
	app.cacheMu.Lock()
	defer app.cacheMu.Unlock()
	app.cache[key] = CacheEntry{
		Data:      data,
		ExpiresAt: time.Now().Add(app.cacheTTL),
	}
}

// queryADX executes a KQL query and returns rows as maps.
func (app *App) queryADX(ctx context.Context, query kusto.Statement) ([]map[string]interface{}, error) {
	iter, err := app.kustoClient.Query(ctx, app.database, query)
	if err != nil {
		return nil, fmt.Errorf("ADX query failed: %w", err)
	}
	defer iter.Stop()

	var results []map[string]interface{}

	err = iter.DoOnRowOrError(func(row *table.Row, tableErr *errors.Error) error {
		if tableErr != nil {
			return fmt.Errorf("row error: %v", tableErr)
		}
		record := make(map[string]interface{})
		for i, col := range row.ColumnNames() {
			record[col] = row.Values[i].String()
		}
		results = append(results, record)
		return nil
	})

	return results, err
}

func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("Error encoding JSON response: %v", err)
	}
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}
