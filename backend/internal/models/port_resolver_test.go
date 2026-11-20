package models

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestResolveEffectivePort(t *testing.T) {
	// 1. Explicit PORT in env overrides default 8080
	port := ResolveEffectivePort("backend", "node:20-alpine", 8080, map[string]string{
		"PORT": "4000",
	})
	assert.Equal(t, 4000, port, "PORT=4000 in env should override default 8080")

	// 2. Explicit PORT overrides custom declared port
	port = ResolveEffectivePort("web", "nginx:alpine", 3000, map[string]string{
		"PORT": "5000",
	})
	assert.Equal(t, 5000, port, "PORT=5000 in env should override declared 3000")

	// 3. Custom declared port is preserved when no PORT in env
	port = ResolveEffectivePort("web", "node:20-alpine", 3000)
	assert.Equal(t, 3000, port, "custom declared port 3000 should be preserved when no PORT in env")

	// 4. Infrastructure service defaults (Postgres -> 5432) when declaredPort is 8080 or 0
	port = ResolveEffectivePort("postgres", "postgres:16-alpine", 8080)
	assert.Equal(t, 5432, port, "Postgres should default to 5432 when declaredPort is 8080")

	port = ResolveEffectivePort("db", "postgres:16-alpine", 0)
	assert.Equal(t, 5432, port, "Postgres should default to 5432 when declaredPort is 0")

	// 5. Infrastructure service defaults (Redis -> 6379)
	port = ResolveEffectivePort("cache", "redis:7-alpine", 8080)
	assert.Equal(t, 6379, port, "Redis should default to 6379 when declaredPort is 8080")

	// 6. Infrastructure service with explicit DB-specific port override in env
	port = ResolveEffectivePort("postgres", "postgres:16-alpine", 8080, map[string]string{
		"PGPORT": "5433",
	})
	assert.Equal(t, 5433, port, "Explicit PGPORT=5433 should override default 5432")

	// 6b. Infrastructure service with generic application PORT in env (e.g. from shared root .env)
	// MUST NOT override database standard port!
	port = ResolveEffectivePort("mongodb", "mongo:7.0", 8080, map[string]string{
		"PORT": "8080",
	})
	assert.Equal(t, 27017, port, "Generic application PORT=8080 in shared env must NOT override Mongo default 27017")

	port = ResolveEffectivePort("postgres", "postgres:16-alpine", 8080, map[string]string{
		"PORT": "8080",
	})
	assert.Equal(t, 5432, port, "Generic application PORT=8080 in shared env must NOT override Postgres default 5432")

	port = ResolveEffectivePort("redis", "redis:7-alpine", 8080, map[string]string{
		"PORT": "8080",
	})
	assert.Equal(t, 6379, port, "Generic application PORT=8080 in shared env must NOT override Redis default 6379")

	port = ResolveEffectivePort("mysql", "mysql:8.0", 8080, map[string]string{
		"PORT": "8080",
	})
	assert.Equal(t, 3306, port, "Generic application PORT=8080 in shared env must NOT override MySQL default 3306")

	// 6c. Infrastructure service with declared non-8080 port in compose
	port = ResolveEffectivePort("mongodb", "mongo:7.0", 27018, map[string]string{
		"PORT": "8080",
	})
	assert.Equal(t, 27018, port, "Declared custom port 27018 must be preserved despite PORT=8080 in env")

	// 7. Generic application with 8080 and no env
	port = ResolveEffectivePort("api", "golang:1.22", 8080)
	assert.Equal(t, 8080, port, "Generic service should return 8080")

	// 8. DeclaredPort <= 0 and no env
	port = ResolveEffectivePort("api", "golang:1.22", 0)
	assert.Equal(t, 8080, port, "Generic service with 0 port should fallback to 8080")

	// 9. Multiple env maps precedence (earlier map takes precedence)
	port = ResolveEffectivePort("api", "node:20", 8080,
		map[string]string{"PORT": "4001"},
		map[string]string{"PORT": "4002"},
	)
	assert.Equal(t, 4001, port, "Earlier env map should take precedence")

	// 10. Frontend service with declared port 80 (e.g. Nginx reverse proxy) and PORT=8080 in shared env
	// MUST preserve declared port 80!
	port = ResolveEffectivePort("frontend", "forgelab-app-7975c59f-frontend", 80, map[string]string{
		"PORT": "8080",
	})
	assert.Equal(t, 80, port, "Frontend with declared port 80 must NOT be overridden by shared PORT=8080")

	// 11. Application service with custom declared port (e.g. 3000) and PORT=8080 in shared env
	// MUST preserve declared port 3000!
	port = ResolveEffectivePort("web", "my-custom-image:latest", 3000, map[string]string{
		"PORT": "8080",
	})
	assert.Equal(t, 3000, port, "Application with declared port 3000 must NOT be overridden by shared PORT=8080")
}
