module github.com/your-org/signoz-mcp-server

go 1.22

require (
	github.com/gorilla/websocket v1.5.1
	github.com/sirupsen/logrus v1.9.3
	github.com/spf13/cobra v1.8.0
	github.com/spf13/viper v1.18.2
	go.opentelemetry.io/otel v1.21.0
	go.opentelemetry.io/otel/exporters/jaeger v1.17.0
	go.opentelemetry.io/otel/exporters/otlp/otlptrace v1.21.0
	go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp v1.21.0
	go.opentelemetry.io/otel/sdk v1.21.0
	go.opentelemetry.io/otel/trace v1.21.0
	go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp v0.46.1
	github.com/stretchr/testify v1.8.4
	github.com/google/uuid v1.4.0
	golang.org/x/sync v0.5.0
	golang.org/x/time v0.5.0
)