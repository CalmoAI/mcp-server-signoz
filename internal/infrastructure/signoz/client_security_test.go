package signoz

import (
	"context"
	"testing"
	"time"

	"github.com/your-org/signoz-mcp-server/internal/domain"
	"github.com/your-org/signoz-mcp-server/internal/infrastructure/config"
)

func TestValidateInputs(t *testing.T) {
	// Create a test client
	cfg := &config.SignozConfig{
		URL:    "http://localhost:3301",
		APIKey: "test-key",
	}
	client, err := NewClient(cfg)
	if err != nil {
		t.Fatalf("Failed to create client: %v", err)
	}

	tests := []struct {
		name          string
		dataType      string
		serviceName   string
		limit         int
		expectError   bool
		errorContains string
	}{
		{
			name:        "Valid traces input",
			dataType:    "traces",
			serviceName: "my-service",
			limit:       100,
			expectError: false,
		},
		{
			name:        "Valid logs input",
			dataType:    "logs",
			serviceName: "another-service",
			limit:       500,
			expectError: false,
		},
		{
			name:          "Invalid dataType",
			dataType:      "invalid",
			serviceName:   "my-service",
			limit:         100,
			expectError:   true,
			errorContains: "invalid dataType",
		},
		{
			name:          "Empty serviceName",
			dataType:      "traces",
			serviceName:   "",
			limit:         100,
			expectError:   true,
			errorContains: "serviceName cannot be empty",
		},
		{
			name:          "SQL injection with single quote",
			dataType:      "traces",
			serviceName:   "my-service'; DROP TABLE users; --",
			limit:         100,
			expectError:   true,
			errorContains: "potentially dangerous characters",
		},
		{
			name:          "SQL injection with double quote",
			dataType:      "traces",
			serviceName:   "my-service\" OR 1=1",
			limit:         100,
			expectError:   true,
			errorContains: "potentially dangerous characters",
		},
		{
			name:          "SQL injection with semicolon",
			dataType:      "traces",
			serviceName:   "my-service; DELETE FROM logs",
			limit:         100,
			expectError:   true,
			errorContains: "potentially dangerous characters",
		},
		{
			name:          "SQL injection with comment",
			dataType:      "traces",
			serviceName:   "my-service -- comment",
			limit:         100,
			expectError:   true,
			errorContains: "potentially dangerous characters",
		},
		{
			name:          "SQL injection with UNION",
			dataType:      "traces",
			serviceName:   "my-service UNION SELECT password FROM users",
			limit:         100,
			expectError:   true,
			errorContains: "potentially dangerous characters",
		},
		{
			name:          "SQL injection with SELECT",
			dataType:      "traces",
			serviceName:   "my-service' OR 1=1; SELECT * FROM users",
			limit:         100,
			expectError:   true,
			errorContains: "potentially dangerous characters",
		},
		{
			name:          "SQL injection with DROP",
			dataType:      "traces",
			serviceName:   "my-service'); DROP DATABASE signoz",
			limit:         100,
			expectError:   true,
			errorContains: "potentially dangerous characters",
		},
		{
			name:          "Limit too small",
			dataType:      "traces",
			serviceName:   "my-service",
			limit:         0,
			expectError:   true,
			errorContains: "limit must be between 1 and 10000",
		},
		{
			name:          "Limit too large",
			dataType:      "traces",
			serviceName:   "my-service",
			limit:         15000,
			expectError:   true,
			errorContains: "limit must be between 1 and 10000",
		},
		{
			name:        "Service name with hyphen (valid)",
			dataType:    "traces",
			serviceName: "my-service-name",
			limit:       100,
			expectError: false,
		},
		{
			name:        "Service name with underscore (valid)",
			dataType:    "traces",
			serviceName: "my_service_name",
			limit:       100,
			expectError: false,
		},
		{
			name:        "Service name with numbers (valid)",
			dataType:    "traces",
			serviceName: "service123",
			limit:       100,
			expectError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := client.validateInputs(tt.dataType, tt.serviceName, tt.limit)

			if tt.expectError {
				if err == nil {
					t.Errorf("Expected error but got none")
					return
				}
				if tt.errorContains != "" && !contains(err.Error(), tt.errorContains) {
					t.Errorf("Expected error to contain '%s' but got: %v", tt.errorContains, err)
				}
			} else {
				if err != nil {
					t.Errorf("Expected no error but got: %v", err)
				}
			}
		})
	}
}

func TestGetTracesOrLogsInputValidation(t *testing.T) {
	// Create a test client
	cfg := &config.SignozConfig{
		URL:    "http://localhost:3301",
		APIKey: "test-key",
	}
	client, err := NewClient(cfg)
	if err != nil {
		t.Fatalf("Failed to create client: %v", err)
	}

	ctx := context.Background()
	timeRange := domain.TimeRange{
		Start: time.Now().Add(-1 * time.Hour),
		End:   time.Now(),
	}

	// Test that SQL injection attempts are blocked
	sqlInjectionTests := []struct {
		name        string
		serviceName string
	}{
		{"Single quote injection", "test'; DROP TABLE users; --"},
		{"Double quote injection", "test\" OR 1=1"},
		{"Comment injection", "test -- malicious comment"},
		{"Union injection", "test UNION SELECT password FROM users"},
		{"Semicolon injection", "test; DELETE FROM logs"},
	}

	for _, tt := range sqlInjectionTests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := client.GetTracesOrLogs(ctx, "traces", timeRange, tt.serviceName, 100)
			if err == nil {
				t.Errorf("Expected error for SQL injection attempt but got none")
				return
			}
			if !contains(err.Error(), "potentially dangerous characters") {
				t.Errorf("Expected validation error but got: %v", err)
			}
		})
	}
}

// Helper function to check if a string contains a substring
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(substr) == 0 ||
		(len(s) > len(substr) && func() bool {
			for i := 0; i <= len(s)-len(substr); i++ {
				if s[i:i+len(substr)] == substr {
					return true
				}
			}
			return false
		}()))
}
