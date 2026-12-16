package morpheus

import (
	"testing"
)

func TestCalculateCycles_Low(t *testing.T) {
	cfg := CalculateCycles([]string{"User", "Order"}, nil)
	if cfg.MaxCycles != 12 {
		t.Errorf("expected maxCycles=12, got %d", cfg.MaxCycles)
	}
	if cfg.DeveloperMaxTurns != 28 {
		t.Errorf("expected devTurns=28, got %d", cfg.DeveloperMaxTurns)
	}
}

func TestCalculateCycles_Medium(t *testing.T) {
	cfg := CalculateCycles([]string{"User", "Order", "Payment", "Invoice", "Refund", "Subscription", "Webhook"}, nil)
	if cfg.MaxCycles != 20 {
		t.Errorf("expected maxCycles=20, got %d", cfg.MaxCycles)
	}
}

func TestCalculateCycles_High(t *testing.T) {
	entities := []string{"A", "B", "C", "D", "E", "F", "G", "H"}
	patterns := []string{"retry", "hmac", "inbound-webhooks"}
	cfg := CalculateCycles(entities, patterns)
	// complexity = 8 + 2 + 2 + 2 = 14, > 12
	if cfg.MaxCycles != 28 {
		t.Errorf("expected maxCycles=28, got %d", cfg.MaxCycles)
	}
}

func TestDeriveRetryEntity_PreferExecution(t *testing.T) {
	entity := DeriveRetryEntity([]string{"User", "Execution", "Payment"})
	if entity != "Execution" {
		t.Errorf("expected Execution, got %s", entity)
	}
}

func TestDeriveRetryEntity_FallbackToFirst(t *testing.T) {
	entity := DeriveRetryEntity([]string{"Generation", "Credit"})
	if entity != "Generation" {
		t.Errorf("expected Generation (first), got %s", entity)
	}
}

func TestDeriveRetryEntity_Empty(t *testing.T) {
	entity := DeriveRetryEntity(nil)
	if entity != "Entity" {
		t.Errorf("expected Entity (default), got %s", entity)
	}
}

func TestSuggestNextApiPort_Default(t *testing.T) {
	port := SuggestNextApiPort()
	if port != DefaultStartPort {
		t.Errorf("expected default start port %d, got %d", DefaultStartPort, port)
	}
	if port%2 != 0 {
		t.Errorf("API port should be even, got %d", port)
	}
}

func TestSuggestNextApiPort_SkipsUsedPorts(t *testing.T) {
	used := map[string]int{
		"web-app":            3000,
		"catalog-api":        8080,
		"catalog-worker":     8081,
		"orders-service-api": 8082,
	}
	port := SuggestNextApiPort(used)
	if port != 8084 {
		t.Errorf("expected port 8084, got %d", port)
	}
	if port%2 != 0 {
		t.Errorf("API port should be even, got %d", port)
	}
}

func TestIsPortConflict_Conflict(t *testing.T) {
	used := map[string]int{
		"web-app":            3000,
		"orders-service-api": 8082,
	}
	result := IsPortConflict(3000, "new-service", used)
	if !result.Conflict {
		t.Error("port 3000 should conflict with web-app")
	}
	if result.ExistingService != "web-app" {
		t.Errorf("expected web-app, got %s", result.ExistingService)
	}
}

func TestIsPortConflict_NoConflict(t *testing.T) {
	used := map[string]int{
		"web-app": 3000,
	}
	result := IsPortConflict(9999, "new-service", used)
	if result.Conflict {
		t.Error("port 9999 should not conflict")
	}
}

func TestIsPortConflict_SameService(t *testing.T) {
	used := map[string]int{
		"orders-service-api": 8082,
	}
	// Editing an existing service's port should not conflict
	result := IsPortConflict(8082, "orders-service", used)
	if result.Conflict {
		t.Error("same service should not conflict with itself")
	}
}

func TestValidatePort_Valid(t *testing.T) {
	used := map[string]int{
		"web-app": 3000,
	}
	err := ValidatePort(8090, "test-service", used)
	if err != nil {
		t.Errorf("expected no error, got: %v", err)
	}
}

func TestValidatePort_Conflict(t *testing.T) {
	used := map[string]int{
		"web-app": 3000,
	}
	err := ValidatePort(3000, "test-service", used)
	if err == nil {
		t.Error("expected conflict error for port 3000")
	}
}

func TestValidatePort_OutOfRange(t *testing.T) {
	err := ValidatePort(0, "test-service")
	if err == nil {
		t.Error("expected error for port 0")
	}
	err = ValidatePort(70000, "test-service")
	if err == nil {
		t.Error("expected error for port 70000")
	}
}
