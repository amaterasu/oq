package main

import (
	"testing"

	v3 "github.com/pb33f/libopenapi/datamodel/high/v3"
)

func TestTransformerRegistry(t *testing.T) {
	registry := NewTransformerRegistry()

	// Test initial state
	if registry.Count() != 3 {
		t.Errorf("Expected 3 transformers, got %d", registry.Count())
	}

	// Test current transformer
	current := registry.Current()
	if current.Name() != "curl" {
		t.Errorf("Expected initial transformer to be 'curl', got '%s'", current.Name())
	}

	// Test cycling forward
	registry.Next()
	current = registry.Current()
	if current.Name() != "HTTPie" {
		t.Errorf("Expected second transformer to be 'HTTPie', got '%s'", current.Name())
	}

	// Test third transformer
	registry.Next()
	current = registry.Current()
	if current.Name() != "VS Code REST Client" {
		t.Errorf("Expected third transformer to be 'VS Code REST Client', got '%s'", current.Name())
	}

	// Test wrapping around
	registry.Next()
	current = registry.Current()
	if current.Name() != "curl" {
		t.Errorf("Expected to wrap back to 'curl', got '%s'", current.Name())
	}

	// Test previous
	registry.Previous()
	current = registry.Current()
	if current.Name() != "VS Code REST Client" {
		t.Errorf("Expected previous from curl to be 'VS Code REST Client', got '%s'", current.Name())
	}
}

func TestCurlTransformer(t *testing.T) {
	transformer := &CurlTransformer{}

	if transformer.Name() != "curl" {
		t.Errorf("Expected name 'curl', got '%s'", transformer.Name())
	}

	// Create a simple test endpoint
	ep := endpoint{
		path:   "/api/users",
		method: "GET",
		op:     &v3.Operation{},
	}

	doc := &v3.Document{
		Servers: []*v3.Server{
			{URL: "https://api.example.com"},
		},
	}

	output := transformer.Transform(ep, doc)

	// Basic checks
	if output == "" {
		t.Error("Expected non-empty output")
	}

	// Check for expected content
	expectedParts := []string{
		"curl -X GET",
		"https://api.example.com/api/users",
	}

	for _, part := range expectedParts {
		if !contains(output, part) {
			t.Errorf("Expected output to contain '%s', got: %s", part, output)
		}
	}
}

func TestHTTPieTransformer(t *testing.T) {
	transformer := &HTTPieTransformer{}

	if transformer.Name() != "HTTPie" {
		t.Errorf("Expected name 'HTTPie', got '%s'", transformer.Name())
	}

	// Create a simple test endpoint
	ep := endpoint{
		path:   "/api/users",
		method: "POST",
		op:     &v3.Operation{},
	}

	doc := &v3.Document{
		Servers: []*v3.Server{
			{URL: "https://api.example.com"},
		},
	}

	output := transformer.Transform(ep, doc)

	// Basic checks
	if output == "" {
		t.Error("Expected non-empty output")
	}

	// Check for expected content
	expectedParts := []string{
		"http POST",
		"https://api.example.com/api/users",
	}

	for _, part := range expectedParts {
		if !contains(output, part) {
			t.Errorf("Expected output to contain '%s', got: %s", part, output)
		}
	}
}

func TestVSCodeRestClientTransformer(t *testing.T) {
	transformer := &VSCodeRestClientTransformer{}

	if transformer.Name() != "VS Code REST Client" {
		t.Errorf("Expected name 'VS Code REST Client', got '%s'", transformer.Name())
	}

	// Create a simple test endpoint
	ep := endpoint{
		path:   "/api/users",
		method: "GET",
		op: &v3.Operation{
			Summary: "Get all users",
		},
	}

	doc := &v3.Document{
		Servers: []*v3.Server{
			{URL: "https://api.example.com"},
		},
	}

	output := transformer.Transform(ep, doc)

	// Basic checks
	if output == "" {
		t.Error("Expected non-empty output")
	}

	// Check for expected content in VS Code REST Client format
	expectedParts := []string{
		"###",
		"GET https://api.example.com/api/users",
	}

	for _, part := range expectedParts {
		if !contains(output, part) {
			t.Errorf("Expected output to contain '%s', got: %s", part, output)
		}
	}
}

// Helper function
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(substr) == 0 ||
		(len(s) > 0 && (s[:len(substr)] == substr || contains(s[1:], substr))))
}
