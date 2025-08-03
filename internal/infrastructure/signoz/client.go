package signoz

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path"
	"strconv"
	"strings"
	"time"

	"github.com/your-org/signoz-mcp-server/internal/domain"
	"github.com/your-org/signoz-mcp-server/internal/infrastructure/config"
	"golang.org/x/time/rate"
)

// Client implements the SignozRepository interface
type Client struct {
	httpClient  *http.Client
	baseURL     *url.URL
	apiKey      string
	rateLimiter *rate.Limiter
	config      *config.SignozConfig
}

// NewClient creates a new Signoz client
func NewClient(cfg *config.SignozConfig) (*Client, error) {
	if cfg == nil {
		return nil, fmt.Errorf("config is required")
	}

	baseURL, err := url.Parse(cfg.URL)
	if err != nil {
		return nil, fmt.Errorf("invalid Signoz URL: %w", err)
	}

	// Configure HTTP client with proper timeouts and connection pooling
	transport := &http.Transport{
		MaxIdleConns:        cfg.MaxConnections,
		MaxIdleConnsPerHost: cfg.MaxConnections / 4,
		IdleConnTimeout:     cfg.IdleTimeout,
		DisableKeepAlives:   false,
		TLSClientConfig: &tls.Config{
			InsecureSkipVerify: cfg.TLSSkipVerify,
		},
	}

	httpClient := &http.Client{
		Transport: transport,
		Timeout:   cfg.Timeout,
	}

	// Rate limiter: 100 requests per minute
	rateLimiter := rate.NewLimiter(rate.Every(600*time.Millisecond), 100)

	return &Client{
		httpClient:  httpClient,
		baseURL:     baseURL,
		apiKey:      cfg.APIKey,
		rateLimiter: rateLimiter,
		config:      cfg,
	}, nil
}

// TestConnection implements SignozRepository interface
func (c *Client) TestConnection(ctx context.Context) (*domain.ConnectionStatus, error) {
	start := time.Now()
	
	// Try to get version info
	req, err := c.newRequest(ctx, "GET", "/api/v1/version", nil)
	if err != nil {
		return &domain.ConnectionStatus{
			Connected:   false,
			URL:         c.baseURL.String(),
			LastChecked: time.Now(),
			Error:       fmt.Sprintf("failed to create request: %v", err),
		}, nil
	}

	resp, err := c.doRequestWithRetry(ctx, req)
	if err != nil {
		return &domain.ConnectionStatus{
			Connected:   false,
			URL:         c.baseURL.String(),
			LastChecked: time.Now(),
			Error:       fmt.Sprintf("connection failed: %v", err),
		}, nil
	}
	defer resp.Body.Close()

	latency := time.Since(start)

	var versionInfo struct {
		Version string `json:"version"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&versionInfo); err != nil {
		// Connection works but can't parse version
		return &domain.ConnectionStatus{
			Connected:   true,
			URL:         c.baseURL.String(),
			LastChecked: time.Now(),
			Latency:     latency,
		}, nil
	}

	return &domain.ConnectionStatus{
		Connected:   true,
		URL:         c.baseURL.String(),
		Version:     versionInfo.Version,
		LastChecked: time.Now(),
		Latency:     latency,
	}, nil
}

// GetDashboards implements SignozRepository interface
func (c *Client) GetDashboards(ctx context.Context) ([]domain.Dashboard, error) {
	req, err := c.newRequest(ctx, "GET", "/api/v1/dashboards", nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := c.doRequestWithRetry(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("failed to get dashboards: %w", err)
	}
	defer resp.Body.Close()

	var response struct {
		Data []struct {
			ID          string    `json:"id"`
			Title       string    `json:"title"`
			Description string    `json:"description"`
			Tags        []string  `json:"tags"`
			CreatedAt   time.Time `json:"created_at"`
			UpdatedAt   time.Time `json:"updated_at"`
			CreatedBy   string    `json:"created_by"`
		} `json:"data"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	dashboards := make([]domain.Dashboard, len(response.Data))
	for i, d := range response.Data {
		dashboards[i] = domain.Dashboard{
			ID:          d.ID,
			Name:        d.Title,
			Description: d.Description,
			Tags:        d.Tags,
			CreatedAt:   d.CreatedAt,
			UpdatedAt:   d.UpdatedAt,
			CreatedBy:   d.CreatedBy,
		}
	}

	return dashboards, nil
}

// GetDashboardDetails implements SignozRepository interface
func (c *Client) GetDashboardDetails(ctx context.Context, dashboardID string) (*domain.Dashboard, error) {
	endpoint := fmt.Sprintf("/api/v1/dashboards/%s", url.PathEscape(dashboardID))
	req, err := c.newRequest(ctx, "GET", endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := c.doRequestWithRetry(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("failed to get dashboard details: %w", err)
	}
	defer resp.Body.Close()

	var response struct {
		Data struct {
			ID          string    `json:"id"`
			Title       string    `json:"title"`
			Description string    `json:"description"`
			Tags        []string  `json:"tags"`
			CreatedAt   time.Time `json:"created_at"`
			UpdatedAt   time.Time `json:"updated_at"`
			CreatedBy   string    `json:"created_by"`
			Panels      []struct {
				ID          string                 `json:"id"`
				Title       string                 `json:"title"`
				Type        string                 `json:"type"`
				Description string                 `json:"description"`
				Query       string                 `json:"query"`
				Options     map[string]interface{} `json:"options"`
				GridPos     struct {
					X int `json:"x"`
					Y int `json:"y"`
					W int `json:"w"`
					H int `json:"h"`
				} `json:"gridPos"`
			} `json:"panels"`
		} `json:"data"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	d := response.Data
	dashboard := &domain.Dashboard{
		ID:          d.ID,
		Name:        d.Title,
		Description: d.Description,
		Tags:        d.Tags,
		CreatedAt:   d.CreatedAt,
		UpdatedAt:   d.UpdatedAt,
		CreatedBy:   d.CreatedBy,
	}

	// Convert panels
	dashboard.Panels = make([]domain.Panel, len(d.Panels))
	for i, p := range d.Panels {
		dashboard.Panels[i] = domain.Panel{
			ID:          p.ID,
			Title:       p.Title,
			Type:        p.Type,
			Description: p.Description,
			Query:       p.Query,
			Options:     p.Options,
			Position: domain.PanelPosition{
				X:      p.GridPos.X,
				Y:      p.GridPos.Y,
				Width:  p.GridPos.W,
				Height: p.GridPos.H,
			},
		}
	}

	return dashboard, nil
}

// GetDashboardData implements SignozRepository interface
func (c *Client) GetDashboardData(ctx context.Context, dashboardName string, timeRange domain.TimeRange) (*domain.DashboardData, error) {
	// First, find the dashboard by name
	dashboards, err := c.GetDashboards(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get dashboards: %w", err)
	}

	var dashboardID string
	for _, d := range dashboards {
		if d.Name == dashboardName {
			dashboardID = d.ID
			break
		}
	}

	if dashboardID == "" {
		return nil, fmt.Errorf("dashboard not found: %s", dashboardName)
	}

	// Get dashboard details to get panel information
	dashboard, err := c.GetDashboardDetails(ctx, dashboardID)
	if err != nil {
		return nil, fmt.Errorf("failed to get dashboard details: %w", err)
	}

	// Fetch data for each panel
	panelData := make([]domain.PanelData, len(dashboard.Panels))
	for i, panel := range dashboard.Panels {
		data, err := c.getPanelData(ctx, panel, timeRange)
		if err != nil {
			panelData[i] = domain.PanelData{
				PanelID: panel.ID,
				Status:  "error",
				Error:   err.Error(),
			}
		} else {
			panelData[i] = domain.PanelData{
				PanelID: panel.ID,
				Data:    data,
				Status:  "success",
			}
		}
	}

	return &domain.DashboardData{
		DashboardID: dashboardID,
		Panels:      panelData,
		TimeRange:   timeRange,
		Timestamp:   time.Now(),
	}, nil
}

// GetServices implements SignozRepository interface
func (c *Client) GetServices(ctx context.Context, timeRange *domain.TimeRange) ([]domain.Service, error) {
	params := url.Values{}
	if timeRange != nil {
		params.Set("start", strconv.FormatInt(timeRange.Start.Unix(), 10))
		params.Set("end", strconv.FormatInt(timeRange.End.Unix(), 10))
	}

	endpoint := "/api/v1/services"
	if len(params) > 0 {
		endpoint += "?" + params.Encode()
	}

	req, err := c.newRequest(ctx, "GET", endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := c.doRequestWithRetry(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("failed to get services: %w", err)
	}
	defer resp.Body.Close()

	var response struct {
		Data []struct {
			ServiceName string            `json:"serviceName"`
			Environment string            `json:"environment"`
			Tags        map[string]string `json:"tags"`
			Operations  []string          `json:"operations"`
			CallRate    float64           `json:"callRate"`
			ErrorRate   float64           `json:"errorRate"`
			P99Latency  float64           `json:"p99Latency"`
			AvgLatency  float64           `json:"avgLatency"`
			LastSeen    time.Time         `json:"lastSeen"`
		} `json:"data"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	services := make([]domain.Service, len(response.Data))
	for i, s := range response.Data {
		services[i] = domain.Service{
			ServiceName: s.ServiceName,
			Environment: s.Environment,
			Tags:        s.Tags,
			Operations:  s.Operations,
			CallRate:    s.CallRate,
			ErrorRate:   s.ErrorRate,
			P99Latency:  s.P99Latency,
			AvgLatency:  s.AvgLatency,
			LastSeen:    s.LastSeen,
		}
	}

	return services, nil
}

// GetAPMMetrics implements SignozRepository interface
func (c *Client) GetAPMMetrics(ctx context.Context, serviceName string, timeRange domain.TimeRange) (*domain.APMMetrics, error) {
	requestBody := map[string]interface{}{
		"serviceName": serviceName,
		"start":       timeRange.Start.Unix(),
		"end":         timeRange.End.Unix(),
		"metrics":     []string{"request_rate", "error_rate", "latency", "apdex"},
	}

	req, err := c.newRequest(ctx, "POST", "/api/v1/metrics/apm", requestBody)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := c.doRequestWithRetry(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("failed to get APM metrics: %w", err)
	}
	defer resp.Body.Close()

	var response struct {
		Data struct {
			Metrics map[string]struct {
				Name        string `json:"name"`
				Unit        string `json:"unit"`
				Description string `json:"description"`
				Data        []struct {
					Timestamp int64   `json:"timestamp"`
					Value     float64 `json:"value"`
				} `json:"data"`
			} `json:"metrics"`
		} `json:"data"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	metrics := make(map[string]domain.Metric)
	for key, m := range response.Data.Metrics {
		dataPoints := make([]domain.DataPoint, len(m.Data))
		for i, dp := range m.Data {
			dataPoints[i] = domain.DataPoint{
				Timestamp: time.Unix(dp.Timestamp, 0),
				Value:     dp.Value,
			}
		}

		metrics[key] = domain.Metric{
			Name:        m.Name,
			Unit:        m.Unit,
			Description: m.Description,
			DataPoints:  dataPoints,
		}
	}

	return &domain.APMMetrics{
		ServiceName: serviceName,
		TimeRange:   timeRange,
		Metrics:     metrics,
	}, nil
}

// ExecuteClickHouseQuery implements SignozRepository interface
func (c *Client) ExecuteClickHouseQuery(ctx context.Context, query domain.ClickHouseQuery) (*domain.QueryResult, error) {
	requestBody := map[string]interface{}{
		"sql":    query.SQL,
		"start":  query.TimeRange.Start.Unix(),
		"end":    query.TimeRange.End.Unix(),
		"params": query.Params,
	}

	req, err := c.newRequest(ctx, "POST", "/api/v1/query/clickhouse", requestBody)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := c.doRequestWithRetry(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("failed to execute ClickHouse query: %w", err)
	}
	defer resp.Body.Close()

	var response struct {
		Data struct {
			Columns []struct {
				Name string `json:"name"`
				Type string `json:"type"`
			} `json:"columns"`
			Rows       [][]interface{} `json:"rows"`
			Statistics struct {
				ReadRows     int64 `json:"read_rows"`
				ReadBytes    int64 `json:"read_bytes"`
				WrittenRows  int64 `json:"written_rows"`
				WrittenBytes int64 `json:"written_bytes"`
			} `json:"statistics"`
			ExecutionTime int64  `json:"execution_time_ms"`
			QueryID       string `json:"query_id"`
		} `json:"data"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	d := response.Data
	columns := make([]domain.ColumnInfo, len(d.Columns))
	for i, col := range d.Columns {
		columns[i] = domain.ColumnInfo{
			Name: col.Name,
			Type: col.Type,
		}
	}

	return &domain.QueryResult{
		Columns: columns,
		Rows:    d.Rows,
		Meta: domain.QueryMeta{
			QueryID:       d.QueryID,
			ExecutionTime: time.Duration(d.ExecutionTime) * time.Millisecond,
			RowsAffected:  int64(len(d.Rows)),
			Statistics: domain.QueryStats{
				ReadRows:     d.Statistics.ReadRows,
				ReadBytes:    d.Statistics.ReadBytes,
				WrittenRows:  d.Statistics.WrittenRows,
				WrittenBytes: d.Statistics.WrittenBytes,
			},
		},
	}, nil
}

// ExecuteBuilderQuery implements SignozRepository interface
func (c *Client) ExecuteBuilderQuery(ctx context.Context, query domain.BuilderQuery) (*domain.QueryResult, error) {
	requestBody := map[string]interface{}{
		"queryType":   query.QueryType,
		"metricName":  query.MetricName,
		"aggregation": query.Aggregation,
		"filters":     query.Filters,
		"groupBy":     query.GroupBy,
		"start":       query.TimeRange.Start.Unix(),
		"end":         query.TimeRange.End.Unix(),
		"step":        int(query.Step.Seconds()),
		"options":     query.Options,
	}

	req, err := c.newRequest(ctx, "POST", "/api/v1/query/builder", requestBody)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := c.doRequestWithRetry(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("failed to execute builder query: %w", err)
	}
	defer resp.Body.Close()

	var response struct {
		Data struct {
			Columns []struct {
				Name string `json:"name"`
				Type string `json:"type"`
			} `json:"columns"`
			Rows          [][]interface{} `json:"rows"`
			ExecutionTime int64           `json:"execution_time_ms"`
			QueryID       string          `json:"query_id"`
		} `json:"data"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	d := response.Data
	columns := make([]domain.ColumnInfo, len(d.Columns))
	for i, col := range d.Columns {
		columns[i] = domain.ColumnInfo{
			Name: col.Name,
			Type: col.Type,
		}
	}

	return &domain.QueryResult{
		Columns: columns,
		Rows:    d.Rows,
		Meta: domain.QueryMeta{
			QueryID:       d.QueryID,
			ExecutionTime: time.Duration(d.ExecutionTime) * time.Millisecond,
			RowsAffected:  int64(len(d.Rows)),
		},
	}, nil
}

// GetTracesOrLogs implements SignozRepository interface
func (c *Client) GetTracesOrLogs(ctx context.Context, dataType string, timeRange domain.TimeRange, serviceName string, limit int) ([]domain.TraceLog, error) {
	requestBody := map[string]interface{}{
		"dataType":    dataType,
		"start":       timeRange.Start.Unix(),
		"end":         timeRange.End.Unix(),
		"serviceName": serviceName,
		"limit":       limit,
	}

	endpoint := "/api/v1/traces"
	if dataType == "logs" {
		endpoint = "/api/v1/logs"
	}

	req, err := c.newRequest(ctx, "POST", endpoint, requestBody)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := c.doRequestWithRetry(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("failed to get %s: %w", dataType, err)
	}
	defer resp.Body.Close()

	var response struct {
		Data []struct {
			ID         string                 `json:"id"`
			Timestamp  int64                  `json:"timestamp"`
			Service    string                 `json:"service"`
			Operation  string                 `json:"operation,omitempty"`
			Duration   int64                  `json:"duration,omitempty"`
			Status     string                 `json:"status"`
			Message    string                 `json:"message,omitempty"`
			Attributes map[string]interface{} `json:"attributes"`
			SpanID     string                 `json:"spanId,omitempty"`
			TraceID    string                 `json:"traceId,omitempty"`
			ParentID   string                 `json:"parentId,omitempty"`
		} `json:"data"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	result := make([]domain.TraceLog, len(response.Data))
	for i, item := range response.Data {
		result[i] = domain.TraceLog{
			Type:       dataType,
			ID:         item.ID,
			Timestamp:  time.Unix(item.Timestamp/1000, (item.Timestamp%1000)*1000000),
			Service:    item.Service,
			Operation:  item.Operation,
			Duration:   time.Duration(item.Duration) * time.Nanosecond,
			Status:     item.Status,
			Message:    item.Message,
			Attributes: item.Attributes,
			SpanID:     item.SpanID,
			TraceID:    item.TraceID,
			ParentID:   item.ParentID,
		}
	}

	return result, nil
}

// newRequest creates a new HTTP request with proper headers and authentication
func (c *Client) newRequest(ctx context.Context, method, endpoint string, body interface{}) (*http.Request, error) {
	u := *c.baseURL
	u.Path = path.Join(u.Path, endpoint)

	var buf io.Reader
	if body != nil {
		jsonBody, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal request body: %w", err)
		}
		buf = bytes.NewBuffer(jsonBody)
	}

	req, err := http.NewRequestWithContext(ctx, method, u.String(), buf)
	if err != nil {
		return nil, fmt.Errorf("failed to create HTTP request: %w", err)
	}

	// Set headers
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "signoz-mcp-server/1.0.0")

	// Set authentication header if API key is provided
	if c.apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+c.apiKey)
	}

	return req, nil
}

// doRequestWithRetry executes an HTTP request with retry logic
func (c *Client) doRequestWithRetry(ctx context.Context, req *http.Request) (*http.Response, error) {
	// Rate limiting
	if err := c.rateLimiter.Wait(ctx); err != nil {
		return nil, fmt.Errorf("rate limiter error: %w", err)
	}

	var lastErr error
	retryDelay := c.config.RetryDelay

	for attempt := 0; attempt <= c.config.RetryAttempts; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(retryDelay):
				// Exponential backoff with jitter
				retryDelay = min(retryDelay*2, c.config.MaxRetryDelay)
			}
		}

		resp, err := c.httpClient.Do(req)
		if err != nil {
			lastErr = err
			if !isRetryableError(err) {
				break
			}
			continue
		}

		// Check for HTTP errors
		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			return resp, nil
		}

		// Read error response
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()

		lastErr = fmt.Errorf("HTTP %d: %s", resp.StatusCode, string(body))

		// Don't retry client errors (4xx), except 429 (Too Many Requests)
		if resp.StatusCode >= 400 && resp.StatusCode < 500 && resp.StatusCode != 429 {
			break
		}
	}

	return nil, fmt.Errorf("request failed after %d attempts: %w", c.config.RetryAttempts+1, lastErr)
}

// getPanelData fetches data for a specific panel
func (c *Client) getPanelData(ctx context.Context, panel domain.Panel, timeRange domain.TimeRange) (map[string]interface{}, error) {
	// This is a simplified implementation
	// In a real implementation, you would parse the panel query and execute it appropriately
	requestBody := map[string]interface{}{
		"query": panel.Query,
		"start": timeRange.Start.Unix(),
		"end":   timeRange.End.Unix(),
	}

	req, err := c.newRequest(ctx, "POST", "/api/v1/query/panel", requestBody)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := c.doRequestWithRetry(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("failed to get panel data: %w", err)
	}
	defer resp.Body.Close()

	var result map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode panel data: %w", err)
	}

	return result, nil
}

// isRetryableError determines if an error is retryable
func isRetryableError(err error) bool {
	if err == nil {
		return false
	}

	// Check for network errors, timeouts, etc.
	errStr := strings.ToLower(err.Error())
	retryableErrors := []string{
		"connection refused",
		"connection reset",
		"timeout",
		"temporary failure",
		"network unreachable",
		"no such host",
	}

	for _, retryableErr := range retryableErrors {
		if strings.Contains(errStr, retryableErr) {
			return true
		}
	}

	return false
}

// min returns the minimum of two time.Duration values
func min(a, b time.Duration) time.Duration {
	if a < b {
		return a
	}
	return b
}

// Ensure Client implements SignozRepository interface
var _ domain.SignozRepository = (*Client)(nil)