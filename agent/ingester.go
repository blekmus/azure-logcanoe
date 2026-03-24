package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"sync"
	"time"

	"github.com/Azure/azure-kusto-go/kusto"
	"github.com/Azure/azure-kusto-go/kusto/ingest"
)

// LogRecord represents a single log line for ADX ingestion.
type LogRecord struct {
	DeviceID  string    `json:"device_id"`
	LogFile   string    `json:"log_file"`
	Timestamp time.Time `json:"timestamp"`
	Message   string    `json:"message"`
}

// HeartbeatRecord represents a heartbeat entry for ADX.
type HeartbeatRecord struct {
	DeviceID  string    `json:"device_id"`
	Timestamp time.Time `json:"timestamp"`
}

// Ingester handles batched log ingestion to Azure Data Explorer.
type Ingester struct {
	logsIngestor       *ingest.Ingestion
	heartbeatsIngestor *ingest.Ingestion
	retryQueue         [][]byte
	retryMu            sync.Mutex
	maxRetryDelay      time.Duration
}

// NewIngester creates an ADX ingester using app credentials.
func NewIngester(endpoint, database, clientID, clientSecret, tenantID string) (*Ingester, error) {
	kcsb := kusto.NewConnectionStringBuilder(endpoint).
		WithAadAppKey(clientID, clientSecret, tenantID)

	client, err := kusto.New(kcsb)
	if err != nil {
		return nil, fmt.Errorf("creating kusto client: %w", err)
	}

	logsIngestor, err := ingest.New(client, database, "logs")
	if err != nil {
		return nil, fmt.Errorf("creating logs ingestor: %w", err)
	}

	heartbeatsIngestor, err := ingest.New(client, database, "heartbeats")
	if err != nil {
		return nil, fmt.Errorf("creating heartbeats ingestor: %w", err)
	}

	return &Ingester{
		logsIngestor:       logsIngestor,
		heartbeatsIngestor: heartbeatsIngestor,
		maxRetryDelay:      5 * time.Minute,
	}, nil
}

// IngestLogs sends a batch of log records to ADX via queued ingestion.
// On failure, queues locally for retry.
func (ing *Ingester) IngestLogs(ctx context.Context, records []LogRecord) error {
	data, err := marshalRecords(records)
	if err != nil {
		return err
	}

	if err := ing.ingestData(ctx, ing.logsIngestor, data, "logs_mapping"); err != nil {
		log.Printf("ADX ingest failed, queuing for retry: %v", err)
		ing.retryMu.Lock()
		ing.retryQueue = append(ing.retryQueue, data)
		ing.retryMu.Unlock()
		return err
	}

	return nil
}

// IngestHeartbeat sends a single heartbeat record to ADX.
func (ing *Ingester) IngestHeartbeat(ctx context.Context, deviceID string) error {
	record := HeartbeatRecord{
		DeviceID:  deviceID,
		Timestamp: time.Now().UTC(),
	}

	data, err := json.Marshal(record)
	if err != nil {
		return fmt.Errorf("marshaling heartbeat: %w", err)
	}

	return ing.ingestData(ctx, ing.heartbeatsIngestor, data, "heartbeats_mapping")
}

// RetryPending attempts to re-ingest any queued failed batches with exponential backoff.
func (ing *Ingester) RetryPending(ctx context.Context) {
	ing.retryMu.Lock()
	queue := ing.retryQueue
	ing.retryQueue = nil
	ing.retryMu.Unlock()

	if len(queue) == 0 {
		return
	}

	log.Printf("Retrying %d queued batches", len(queue))
	var failed [][]byte

	for i, data := range queue {
		delay := time.Duration(math.Min(
			float64(time.Second)*math.Pow(2, float64(i)),
			float64(ing.maxRetryDelay),
		))

		select {
		case <-ctx.Done():
			failed = append(failed, queue[i:]...)
		case <-time.After(delay):
		}

		if err := ing.ingestData(ctx, ing.logsIngestor, data, "logs_mapping"); err != nil {
			log.Printf("Retry failed for batch %d: %v", i, err)
			failed = append(failed, data)
		} else {
			log.Printf("Retry succeeded for batch %d", i)
		}
	}

	if len(failed) > 0 {
		ing.retryMu.Lock()
		ing.retryQueue = append(failed, ing.retryQueue...)
		ing.retryMu.Unlock()
	}
}

func (ing *Ingester) ingestData(ctx context.Context, ingestor *ingest.Ingestion, data []byte, mappingName string) error {
	reader := bytes.NewReader(data)
	_, err := ingestor.FromReader(ctx, reader, ingest.IngestionMappingRef(mappingName, ingest.JSON))
	return err
}

func marshalRecords(records []LogRecord) ([]byte, error) {
	var buf bytes.Buffer
	for _, r := range records {
		data, err := json.Marshal(r)
		if err != nil {
			return nil, fmt.Errorf("marshaling record: %w", err)
		}
		buf.Write(data)
		buf.WriteByte('\n')
	}
	return buf.Bytes(), nil
}
