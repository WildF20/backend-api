package routes

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSetupRouter(t *testing.T) {
	router := SetupRouter()
	routes := router.Routes()

	expectedRoutes := map[string]string{
		"/api/register":  "POST",
		"/api/login":     "POST",
		"/api/users":     "GET", // also POST
		"/api/users/:id": "GET", // also PUT, DELETE
	}

	// Helper map to track found routes
	foundRoutes := make(map[string]map[string]bool)

	for _, route := range routes {
		if _, exists := foundRoutes[route.Path]; !exists {
			foundRoutes[route.Path] = make(map[string]bool)
		}
		foundRoutes[route.Path][route.Method] = true
	}

	// Verify all expected routes
	for path, method := range expectedRoutes {
		if methods, ok := foundRoutes[path]; ok {
			assert.True(t, methods[method], "Route %s %s not found", path, method)
		} else {
			assert.Fail(t, "Route not found", "Route %s not found", path)
		}
	}

}
