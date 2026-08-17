package router

import (
	"os"
	"testing"

	"github.com/manufacturing-base/backend-go/internal/config"
)

func TestIsDebugRoutesEnabled_Disabled(t *testing.T) {
	// Reset environment
	os.Unsetenv("ENABLE_DEBUG_ROUTES")
	os.Setenv("GIN_MODE", "release")

	defer func() {
		os.Unsetenv("ENABLE_DEBUG_ROUTES")
		os.Unsetenv("GIN_MODE")
	}()

	if isDebugRoutesEnabled() {
		t.Error("Debug routes should be disabled in release mode")
	}
}

func TestIsDebugRoutesEnabled_NoEnvVar(t *testing.T) {
	os.Unsetenv("ENABLE_DEBUG_ROUTES")
	os.Setenv("GIN_MODE", "debug")

	defer func() {
		os.Unsetenv("ENABLE_DEBUG_ROUTES")
		os.Unsetenv("GIN_MODE")
	}()

	if isDebugRoutesEnabled() {
		t.Error("Debug routes should be disabled without ENABLE_DEBUG_ROUTES=1")
	}
}

func TestIsDebugRoutesEnabled_Enabled(t *testing.T) {
	os.Setenv("ENABLE_DEBUG_ROUTES", "1")
	os.Setenv("GIN_MODE", "debug")

	defer func() {
		os.Unsetenv("ENABLE_DEBUG_ROUTES")
		os.Unsetenv("GIN_MODE")
	}()

	if !isDebugRoutesEnabled() {
		t.Error("Debug routes should be enabled with ENABLE_DEBUG_ROUTES=1 and GIN_MODE=debug")
	}
}

func TestIsDebugRoutesEnabled_DevelopmentMode(t *testing.T) {
	os.Setenv("ENABLE_DEBUG_ROUTES", "1")
	os.Setenv("GIN_MODE", "development")

	defer func() {
		os.Unsetenv("ENABLE_DEBUG_ROUTES")
		os.Unsetenv("GIN_MODE")
	}()

	if !isDebugRoutesEnabled() {
		t.Error("Debug routes should be enabled with ENABLE_DEBUG_ROUTES=1 and GIN_MODE=development")
	}
}

func TestIsDebugRoutesEnabled_TestMode(t *testing.T) {
	os.Setenv("ENABLE_DEBUG_ROUTES", "1")
	os.Setenv("GIN_MODE", "test")

	defer func() {
		os.Unsetenv("ENABLE_DEBUG_ROUTES")
		os.Unsetenv("GIN_MODE")
	}()

	if !isDebugRoutesEnabled() {
		t.Error("Debug routes should be enabled with ENABLE_DEBUG_ROUTES=1 and GIN_MODE=test")
	}
}

func TestIsDebugRoutesEnabled_CaseInsensitive(t *testing.T) {
	os.Setenv("ENABLE_DEBUG_ROUTES", "1")
	os.Setenv("GIN_MODE", "DEBUG")

	defer func() {
		os.Unsetenv("ENABLE_DEBUG_ROUTES")
		os.Unsetenv("GIN_MODE")
	}()

	if !isDebugRoutesEnabled() {
		t.Error("Debug routes should be enabled regardless of GIN_MODE case")
	}
}

func TestIsDebugRoutesEnabled_InvalidGinMode(t *testing.T) {
	os.Setenv("ENABLE_DEBUG_ROUTES", "1")
	os.Setenv("GIN_MODE", "invalid")

	defer func() {
		os.Unsetenv("ENABLE_DEBUG_ROUTES")
		os.Unsetenv("GIN_MODE")
	}()

	if isDebugRoutesEnabled() {
		t.Error("Debug routes should be disabled with invalid GIN_MODE")
	}
}

func TestShutdownHooks_Empty(t *testing.T) {
	shutdownHooks = nil
	Shutdown()
	// Should not panic
}

func TestShutdownHooks_WithHooks(t *testing.T) {
	called := false
	shutdownHooks = []func(){
		func() { called = true },
	}
	Shutdown()
	if !called {
		t.Error("Shutdown should call registered hooks")
	}
	if len(shutdownHooks) != 0 {
		t.Error("Shutdown should clear hooks")
	}
}

func TestShutdownHooks_MultipleHooks(t *testing.T) {
	callOrder := []int{}
	shutdownHooks = []func(){
		func() { callOrder = append(callOrder, 1) },
		func() { callOrder = append(callOrder, 2) },
		func() { callOrder = append(callOrder, 3) },
	}
	Shutdown()
	if len(callOrder) != 3 {
		t.Errorf("Expected 3 calls, got %d", len(callOrder))
	}
	if callOrder[0] != 1 || callOrder[1] != 2 || callOrder[2] != 3 {
		t.Error("Hooks should be called in order")
	}
}

func TestDeps_Struct(t *testing.T) {
	deps := Deps{}
	if deps.Config != (config.Config{}) {
		t.Error("Deps should initialize with zero values")
	}
}
