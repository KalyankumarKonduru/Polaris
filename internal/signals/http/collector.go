package http

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	v1alpha1 "github.com/kalyankumarkonduru/polaris/api/v1alpha1"
	"github.com/kalyankumarkonduru/polaris/internal/signals"
)

// Collector polls HTTP endpoints for metric values.
type Collector struct {
	client *http.Client
}

// New creates an HTTP signal collector.
func New() *Collector {
	return &Collector{
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

var _ signals.SignalCollector = (*Collector)(nil)

func (c *Collector) Type() v1alpha1.SignalType {
	return v1alpha1.SignalTypeHTTP
}

func (c *Collector) Collect(ctx context.Context, config v1alpha1.SignalConfig) (float64, error) {
	if config.URL == "" {
		return 0, fmt.Errorf("http signal requires a url")
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, config.URL, nil)
	if err != nil {
		return 0, fmt.Errorf("creating http request: %w", err)
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return 0, fmt.Errorf("executing http request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("http signal returned status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return 0, fmt.Errorf("reading http response: %w", err)
	}

	if config.JSONPath == "" {
		// Try to parse the body as a plain number.
		val, err := strconv.ParseFloat(strings.TrimSpace(string(body)), 64)
		if err != nil {
			return 0, fmt.Errorf("parsing http response as float: %w", err)
		}
		return val, nil
	}

	return extractJSONPath(body, config.JSONPath)
}

// extractJSONPath performs a simple JSONPath extraction for dot-notation paths
// like "$.currentLoad" or "$.data.value".
func extractJSONPath(data []byte, path string) (float64, error) {
	// Strip leading "$." if present.
	path = strings.TrimPrefix(path, "$.")
	parts := strings.Split(path, ".")

	var current interface{}
	if err := json.Unmarshal(data, &current); err != nil {
		return 0, fmt.Errorf("parsing json response: %w", err)
	}

	for _, part := range parts {
		m, ok := current.(map[string]interface{})
		if !ok {
			return 0, fmt.Errorf("expected object at path segment %q, got %T", part, current)
		}
		current, ok = m[part]
		if !ok {
			return 0, fmt.Errorf("key %q not found in json response", part)
		}
	}

	switch v := current.(type) {
	case float64:
		return v, nil
	case json.Number:
		return v.Float64()
	case string:
		return strconv.ParseFloat(v, 64)
	default:
		return 0, fmt.Errorf("json value at path is not numeric: %T", current)
	}
}
