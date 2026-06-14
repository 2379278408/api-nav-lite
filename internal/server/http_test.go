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

func TestConfigureSwaggerClearsBasePath(t *testing.T) {
	docs.SwaggerInfo.BasePath = "/api"
	configureSwagger()
	if docs.SwaggerInfo.BasePath != "" {
		t.Fatalf("SwaggerInfo.BasePath = %q, want empty string", docs.SwaggerInfo.BasePath)
	}
}
