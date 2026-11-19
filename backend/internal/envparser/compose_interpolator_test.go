package envparser

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUnescapeDoubleDollar(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"$$MONGO_INITDB_ROOT_USERNAME", "$MONGO_INITDB_ROOT_USERNAME"},
		{"mongosh -u \"$$USER\" -p \"$$PASS\"", "mongosh -u \"$USER\" -p \"$PASS\""},
		{"cost: $$100", "cost: $100"},
		{"no double dollar", "no double dollar"},
		{"$$$$", "$$"},
	}

	for _, tt := range tests {
		actual := UnescapeDoubleDollar(tt.input)
		assert.Equal(t, tt.expected, actual)
	}
}

func TestExpandComposeVariables_DoubleDollar(t *testing.T) {
	env := map[string]string{
		"USER": "admin",
	}
	lookup := func(k string) (string, bool) {
		v, ok := env[k]
		return v, ok
	}

	// $$USER must NOT expand USER! It must become $USER!
	res, err := ExpandComposeVariables("mongosh -u \"$$USER\"", lookup, true)
	require.NoError(t, err)
	assert.Equal(t, "mongosh -u \"$USER\"", res)

	// $${USER} must become ${USER}
	res, err = ExpandComposeVariables("$${USER}", lookup, true)
	require.NoError(t, err)
	assert.Equal(t, "${USER}", res)
}

func TestExpandComposeVariables_ComplexScenario(t *testing.T) {
	env := map[string]string{
		"MONGO_ROOT_USERNAME": "test_mongo_user",
		"MONGO_ROOT_PASSWORD": "test_mongo_password_2026",
		"MONGODB_NAME":        "test_app_db",
		"JWT_SECRET":          "test_mock_jwt_secret_token_1234567890abcdef",
		"FRONTEND_URL":        "http://localhost:3000,http://localhost:5173",
	}
	lookup := func(k string) (string, bool) {
		v, ok := env[k]
		return v, ok
	}

	// 1. Mongo env vars
	userExpr := "${MONGO_ROOT_USERNAME:?MONGO_ROOT_USERNAME must be set}"
	res, err := ExpandComposeVariables(userExpr, lookup, true)
	require.NoError(t, err)
	assert.Equal(t, "test_mongo_user", res)

	passExpr := "${MONGO_ROOT_PASSWORD:?MONGO_ROOT_PASSWORD must be set}"
	res, err = ExpandComposeVariables(passExpr, lookup, true)
	require.NoError(t, err)
	assert.Equal(t, "test_mongo_password_2026", res)

	dbExpr := "${MONGODB_NAME:-test_app_db}"
	res, err = ExpandComposeVariables(dbExpr, lookup, true)
	require.NoError(t, err)
	assert.Equal(t, "test_app_db", res)

	// 2. Healthcheck command with double dollar
	hcExpr := `mongosh --quiet -u "$$MONGO_INITDB_ROOT_USERNAME" -p "$$MONGO_INITDB_ROOT_PASSWORD" --authenticationDatabase admin --eval "db.adminCommand('ping').ok" | grep -q 1`
	res, err = ExpandComposeVariables(hcExpr, lookup, true)
	require.NoError(t, err)
	assert.Equal(t, `mongosh --quiet -u "$MONGO_INITDB_ROOT_USERNAME" -p "$MONGO_INITDB_ROOT_PASSWORD" --authenticationDatabase admin --eval "db.adminCommand('ping').ok" | grep -q 1`, res)

	// 3. Backend MONGODB_CONNECTION_STRING
	connStrExpr := "mongodb://${MONGO_ROOT_USERNAME:?MONGO_ROOT_USERNAME must be set}:${MONGO_ROOT_PASSWORD:?MONGO_ROOT_PASSWORD must be set}@mongodb:27017/${MONGODB_NAME:-test_app_db}?authSource=admin"
	res, err = ExpandComposeVariables(connStrExpr, lookup, true)
	require.NoError(t, err)
	assert.Equal(t, "mongodb://test_mongo_user:test_mongo_password_2026@mongodb:27017/test_app_db?authSource=admin", res)

	// 4. FRONTEND_URL with colons and parentheses in error message
	frontendExpr := "${FRONTEND_URL:?FRONTEND_URL must be set (e.g. http://localhost:3000 or https://chat.example.com)}"
	res, err = ExpandComposeVariables(frontendExpr, lookup, true)
	require.NoError(t, err)
	assert.Equal(t, "http://localhost:3000,http://localhost:5173", res)
}

func TestExpandComposeVariables_MissingRequiredErrors(t *testing.T) {
	lookup := func(k string) (string, bool) {
		return "", false
	}

	// Strict required should return an error
	expr := "${MISSING_VAR:?MISSING_VAR must be set}"
	_, err := ExpandComposeVariables(expr, lookup, true)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "MISSING_VAR must be set")

	// Non-strict mode should return empty string without failing
	res, err := ExpandComposeVariables(expr, lookup, false)
	require.NoError(t, err)
	assert.Equal(t, "", res)
}

func TestExpandComposeVariables_DefaultFallbacks(t *testing.T) {
	env := map[string]string{
		"EMPTY_VAR": "",
		"SET_VAR":   "actual_val",
	}
	lookup := func(k string) (string, bool) {
		v, ok := env[k]
		return v, ok
	}

	// :- (unset or empty uses default)
	res, err := ExpandComposeVariables("${UNSET_VAR:-fallback}", lookup, true)
	require.NoError(t, err)
	assert.Equal(t, "fallback", res)

	res, err = ExpandComposeVariables("${EMPTY_VAR:-fallback}", lookup, true)
	require.NoError(t, err)
	assert.Equal(t, "fallback", res)

	res, err = ExpandComposeVariables("${SET_VAR:-fallback}", lookup, true)
	require.NoError(t, err)
	assert.Equal(t, "actual_val", res)

	// - (only unset uses default, empty stays empty)
	res, err = ExpandComposeVariables("${UNSET_VAR-fallback}", lookup, true)
	require.NoError(t, err)
	assert.Equal(t, "fallback", res)

	res, err = ExpandComposeVariables("${EMPTY_VAR-fallback}", lookup, true)
	require.NoError(t, err)
	assert.Equal(t, "", res)

	res, err = ExpandComposeVariables("${SET_VAR-fallback}", lookup, true)
	require.NoError(t, err)
	assert.Equal(t, "actual_val", res)
}

func TestExpandComposeVariables_Replacements(t *testing.T) {
	env := map[string]string{
		"EMPTY_VAR": "",
		"SET_VAR":   "actual_val",
	}
	lookup := func(k string) (string, bool) {
		v, ok := env[k]
		return v, ok
	}

	// :+ (replacement if set and non-empty)
	res, err := ExpandComposeVariables("${SET_VAR:+replacement}", lookup, true)
	require.NoError(t, err)
	assert.Equal(t, "replacement", res)

	res, err = ExpandComposeVariables("${EMPTY_VAR:+replacement}", lookup, true)
	require.NoError(t, err)
	assert.Equal(t, "", res)

	res, err = ExpandComposeVariables("${UNSET_VAR:+replacement}", lookup, true)
	require.NoError(t, err)
	assert.Equal(t, "", res)
}

func TestResolveEnvMap(t *testing.T) {
	env := map[string]string{
		"DB_USER": "myuser",
		"DB_PASS": "mypass",
		"DB_NAME": "mydb",
		"DB_URL":  "postgres://${DB_USER}:${DB_PASS}@localhost:5432/${DB_NAME}",
		"HC_TEST": "pg_isready -u $$DB_USER",
	}

	resolved, err := ResolveEnvMap(env, true)
	require.NoError(t, err)

	assert.Equal(t, "postgres://myuser:mypass@localhost:5432/mydb", resolved["DB_URL"])
	assert.Equal(t, "pg_isready -u $DB_USER", resolved["HC_TEST"])
}

func TestLoadEnvHierarchy(t *testing.T) {
	tempRoot := t.TempDir()
	tempCompose := filepath.Join(tempRoot, "subdir")
	require.NoError(t, os.MkdirAll(tempCompose, 0755))

	// Root .env
	require.NoError(t, os.WriteFile(filepath.Join(tempRoot, ".env"), []byte("ROOT_VAR=root\nSHARED=root_shared\n"), 0644))

	// Compose dir .env overrides root
	require.NoError(t, os.WriteFile(filepath.Join(tempCompose, ".env"), []byte("COMPOSE_VAR=compose\nSHARED=compose_shared\n"), 0644))

	// Compose dir .env.local overrides .env
	require.NoError(t, os.WriteFile(filepath.Join(tempCompose, ".env.local"), []byte("SHARED=local_override\n"), 0644))

	hierarchy := LoadEnvHierarchy(tempRoot, tempCompose)
	assert.Equal(t, "root", hierarchy["ROOT_VAR"])
	assert.Equal(t, "compose", hierarchy["COMPOSE_VAR"])
	assert.Equal(t, "local_override", hierarchy["SHARED"])
}
