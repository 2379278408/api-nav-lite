package server

import (
	"testing"

	"api-nav/docs"
)

func TestSwaggerDocURL(t *testing.T) {
	if got := swaggerDocURL(); got != "/swagger/doc.json" {
		t.Fatalf("swaggerDocURL() = %q, want %q", got, "/swagger/doc.json")
	}
}

func TestConfigureSwaggerSetsAPIBasePath(t *testing.T) {
	docs.SwaggerInfo.BasePath = ""
	configureSwagger()
	if docs.SwaggerInfo.BasePath != "/api" {
		t.Fatalf("SwaggerInfo.BasePath = %q, want %q", docs.SwaggerInfo.BasePath, "/api")
	}
}
