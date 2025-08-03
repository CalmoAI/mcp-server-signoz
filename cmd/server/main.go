package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/your-org/signoz-mcp-server/internal/application/service"
	"github.com/your-org/signoz-mcp-server/internal/domain"
	"github.com/your-org/signoz-mcp-server/internal/infrastructure/config"
	"github.com/your-org/signoz-mcp-server/internal/infrastructure/signoz"
	"github.com/your-org/signoz-mcp-server/pkg/mcp/server"
	"github.com/your-org/signoz-mcp-server/pkg/mcp/transport"
)

func main() {
	// Load configuration
	configRepo := config.NewRepository()
	if err := configRepo.Load(); err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Initialize dependencies
	deps, err := initializeDependencies(configRepo)
	if err != nil {
		log.Fatalf("Failed to initialize dependencies: %v", err)
	}
	defer deps.cleanup()

	// Create MCP service
	mcpService := service.NewMCPService(
		deps.signozClient,
		deps.logger,
		deps.tracer,
		deps.metrics,
		deps.cache,
	)

	// Create MCP server
	mcpServer := server.NewServer(
		deps.transport,
		mcpService,
		deps.logger,
		deps.tracer,
		deps.metrics,
	)

	// Set up graceful shutdown
	_, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Handle shutdown signals
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		<-sigChan
		deps.logger.Info("received shutdown signal")
		cancel()

		if err := mcpServer.Shutdown(); err != nil {
			deps.logger.Error("error shutting down MCP server",
				domain.Field{Key: "error", Value: err.Error()})
		}
	}()

	deps.logger.Info("starting Signoz MCP server",
		domain.Field{Key: "version", Value: "1.0.0"},
		domain.Field{Key: "signoz_url", Value: configRepo.GetSignozURL()},
	)

	// Run the server
	if err := mcpServer.Run(); err != nil && err != context.Canceled {
		deps.logger.Error("MCP server error",
			domain.Field{Key: "error", Value: err.Error()})
		os.Exit(1)
	}

	deps.logger.Info("Signoz MCP server stopped")
}

// dependencies holds all initialized dependencies
type dependencies struct {
	configRepo   *config.Repository
	signozClient *signoz.Client
	logger       SimpleLogger
	tracer       NoOpTracer
	metrics      NoOpMetrics
	cache        NoOpCache
	transport    *transport.StdioTransport
}

func (d *dependencies) cleanup() {
	if d.transport != nil {
		d.transport.Close()
	}
}

func (d *dependencies) createField(key string, value interface{}) SimpleField {
	return SimpleField{Key: key, Value: value}
}

// initializeDependencies initializes all application dependencies
func initializeDependencies(configRepo *config.Repository) (*dependencies, error) {
	deps := &dependencies{
		configRepo: configRepo,
	}

	// Initialize logger
	deps.logger = NewSimpleLogger(configRepo.GetLogConfig().Level)

	// Initialize tracer (no-op for now)
	deps.tracer = NoOpTracer{}

	// Initialize metrics (no-op for now)
	deps.metrics = NoOpMetrics{}

	// Initialize cache (no-op for now)
	deps.cache = NoOpCache{}

	// Initialize Signoz client
	signozClient, err := signoz.NewClient(configRepo.GetSignozConfig())
	if err != nil {
		return nil, fmt.Errorf("failed to create Signoz client: %w", err)
	}
	deps.signozClient = signozClient

	// Initialize transport
	deps.transport = transport.NewStdioTransport()

	return deps, nil
}

// Simple implementations for the interfaces to get the server running

// SimpleLogger implements a basic logger
type SimpleLogger struct {
	level string
}

// SimpleField represents a log field
type SimpleField struct {
	Key   string
	Value interface{}
}

func NewSimpleLogger(level string) SimpleLogger {
	return SimpleLogger{level: strings.ToLower(level)}
}

func (l SimpleLogger) shouldLog(level string) bool {
	levels := map[string]int{
		"debug": 0,
		"info":  1,
		"warn":  2,
		"error": 3,
		"fatal": 4,
	}

	currentLevel := levels[l.level]
	targetLevel := levels[level]

	return targetLevel >= currentLevel
}

func (l SimpleLogger) log(level string, msg string, fields ...SimpleField) {
	if !l.shouldLog(level) {
		return
	}

	timestamp := time.Now().Format(time.RFC3339)
	fmt.Printf("[%s] %s: %s", timestamp, strings.ToUpper(level), msg)

	for _, field := range fields {
		fmt.Printf(" %s=%v", field.Key, field.Value)
	}
	fmt.Println()
}

func (l SimpleLogger) Debug(msg string, fields ...domain.Field) {
	simpleFields := make([]SimpleField, len(fields))
	for i, f := range fields {
		simpleFields[i] = SimpleField{Key: f.Key, Value: f.Value}
	}
	l.log("debug", msg, simpleFields...)
}

func (l SimpleLogger) Info(msg string, fields ...domain.Field) {
	simpleFields := make([]SimpleField, len(fields))
	for i, f := range fields {
		simpleFields[i] = SimpleField{Key: f.Key, Value: f.Value}
	}
	l.log("info", msg, simpleFields...)
}

func (l SimpleLogger) Warn(msg string, fields ...domain.Field) {
	simpleFields := make([]SimpleField, len(fields))
	for i, f := range fields {
		simpleFields[i] = SimpleField{Key: f.Key, Value: f.Value}
	}
	l.log("warn", msg, simpleFields...)
}

func (l SimpleLogger) Error(msg string, fields ...domain.Field) {
	simpleFields := make([]SimpleField, len(fields))
	for i, f := range fields {
		simpleFields[i] = SimpleField{Key: f.Key, Value: f.Value}
	}
	l.log("error", msg, simpleFields...)
}

func (l SimpleLogger) Fatal(msg string, fields ...domain.Field) {
	simpleFields := make([]SimpleField, len(fields))
	for i, f := range fields {
		simpleFields[i] = SimpleField{Key: f.Key, Value: f.Value}
	}
	l.log("fatal", msg, simpleFields...)
	os.Exit(1)
}

func (l SimpleLogger) With(fields ...domain.Field) domain.Logger {
	return l // For simplicity, return self
}

// NoOpTracer implements a no-op tracer
type NoOpTracer struct{}

func (NoOpTracer) StartSpan(ctx context.Context, name string, opts ...domain.SpanOption) (context.Context, domain.Span) {
	return ctx, NoOpSpan{}
}

// NoOpSpan implements a no-op span
type NoOpSpan struct{}

func (NoOpSpan) SetAttribute(key string, value interface{})           {}
func (NoOpSpan) SetStatus(code domain.StatusCode, description string) {}
func (NoOpSpan) RecordError(err error, opts ...domain.EventOption)    {}
func (NoOpSpan) End()                                                 {}

// NoOpMetrics implements a no-op metrics
type NoOpMetrics struct{}

func (NoOpMetrics) Counter(name string) domain.Counter {
	return NoOpCounter{}
}

func (NoOpMetrics) Histogram(name string) domain.Histogram {
	return NoOpHistogram{}
}

func (NoOpMetrics) Gauge(name string) domain.Gauge {
	return NoOpGauge{}
}

// NoOpCounter implements a no-op counter
type NoOpCounter struct{}

func (NoOpCounter) Add(ctx context.Context, value int64, attributes ...domain.Attribute) {}

// NoOpHistogram implements a no-op histogram
type NoOpHistogram struct{}

func (NoOpHistogram) Record(ctx context.Context, value float64, attributes ...domain.Attribute) {}

// NoOpGauge implements a no-op gauge
type NoOpGauge struct{}

func (NoOpGauge) Set(ctx context.Context, value float64, attributes ...domain.Attribute) {}

// NoOpCache implements a no-op cache
type NoOpCache struct{}

func (NoOpCache) Get(ctx context.Context, key string) (interface{}, error) {
	return nil, fmt.Errorf("cache miss")
}

func (NoOpCache) Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
	return nil
}

func (NoOpCache) Delete(ctx context.Context, key string) error {
	return nil
}

func (NoOpCache) Clear(ctx context.Context) error {
	return nil
}
