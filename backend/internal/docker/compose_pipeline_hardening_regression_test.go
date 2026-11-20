package docker

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/forgelab/backend/internal/crypto"
	"github.com/forgelab/backend/internal/envparser"
	"github.com/forgelab/backend/internal/logging"
	"github.com/forgelab/backend/internal/models"
	"github.com/forgelab/backend/internal/services"
)

// TestRegression_Preflight_RequiredEnvVarMissing_FailsFast verifies that preflight
// immediately rejects a deployment plan when required environment variables are missing (${VAR:?error}).
func TestRegression_Preflight_RequiredEnvVarMissing_FailsFast(t *testing.T) {
	projID := uuid.New()
	svcID := uuid.New()

	project := &models.Project{
		ID:         projID,
		Name:       "pipeline-test",
		SourceType: models.SourceTypeLocalAgent,
	}

	encKey := "dGhpcy1pcy1hLWRldi1rZXktY2hhbmdlLWluLXByb2Q="
	encryptor, err := crypto.NewEncryptor(encKey)
	require.NoError(t, err)

	rawEntries := []services.EnvSnapshotEntry{
		{
			Key:      "MONGO_INITDB_ROOT_USERNAME",
			Value:    "${MONGO_ROOT_USERNAME:?MONGO_ROOT_USERNAME must be set}",
			Scope:    models.EnvScopeRuntime,
			IsSecret: false,
		},
	}
	snapshotPlaintext, err := json.Marshal(rawEntries)
	require.NoError(t, err)

	snapshotCiphertext, err := encryptor.Encrypt(snapshotPlaintext)
	require.NoError(t, err)

	sd := &models.ServiceDeployment{
		ID:             uuid.New(),
		ServiceID:      svcID,
		ServiceName:    "mongodb",
		Classification: models.ClassificationInfrastructure,
		BuildStrategy:  models.BuildStrategyImage,
		Image:          "mongo:7.0",
		EnvSnapshot:    snapshotCiphertext,
	}

	secretSvc := services.NewSecretService(nil, encryptor, nil)

	err = ValidateDeploymentPreflight(context.Background(), PreflightOptions{
		Project:       project,
		Deployments:   []*models.ServiceDeployment{sd},
		SecretService: secretSvc,
	})

	require.Error(t, err, "Preflight must fail when a required environment variable is missing")
	var valErr *PreflightValidationError
	require.ErrorAs(t, err, &valErr)
	assert.Equal(t, "mongodb", valErr.ServiceName)
	assert.Equal(t, "environment", valErr.Field)
	assert.Contains(t, valErr.Message, "MONGO_ROOT_USERNAME")
	assert.Contains(t, valErr.Message, "MONGO_ROOT_USERNAME must be set")
}

// TestRegression_Preflight_RequiredEnvVarPresent_Passes verifies that preflight succeeds
// when all required variables are set.
func TestRegression_Preflight_RequiredEnvVarPresent_Passes(t *testing.T) {
	projID := uuid.New()
	svcID := uuid.New()

	project := &models.Project{
		ID:         projID,
		Name:       "pipeline-test",
		SourceType: models.SourceTypeLocalAgent,
	}

	encKey := "dGhpcy1pcy1hLWRldi1rZXktY2hhbmdlLWluLXByb2Q="
	encryptor, err := crypto.NewEncryptor(encKey)
	require.NoError(t, err)

	rawEntries := []services.EnvSnapshotEntry{
		{
			Key:      "MONGO_ROOT_USERNAME",
			Value:    "test_admin",
			Scope:    models.EnvScopeRuntime,
			IsSecret: false,
		},
		{
			Key:      "MONGO_INITDB_ROOT_USERNAME",
			Value:    "${MONGO_ROOT_USERNAME:?MONGO_ROOT_USERNAME must be set}",
			Scope:    models.EnvScopeRuntime,
			IsSecret: false,
		},
	}
	snapshotPlaintext, err := json.Marshal(rawEntries)
	require.NoError(t, err)

	snapshotCiphertext, err := encryptor.Encrypt(snapshotPlaintext)
	require.NoError(t, err)

	sd := &models.ServiceDeployment{
		ID:             uuid.New(),
		ServiceID:      svcID,
		ServiceName:    "mongodb",
		Classification: models.ClassificationInfrastructure,
		BuildStrategy:  models.BuildStrategyImage,
		Image:          "mongo:7.0",
		EnvSnapshot:    snapshotCiphertext,
	}

	secretSvc := services.NewSecretService(nil, encryptor, nil)

	err = ValidateDeploymentPreflight(context.Background(), PreflightOptions{
		Project:       project,
		Deployments:   []*models.ServiceDeployment{sd},
		SecretService: secretSvc,
	})

	require.NoError(t, err, "Preflight must pass when required variables are satisfied")
}

// TestRegression_ComposeDoubleDollarHealthcheckUnescaping verifies that compose healthcheck
// test commands with $$ are unescaped to $ so Docker shell PID expansion ($$) is avoided.
func TestRegression_ComposeDoubleDollarHealthcheckUnescaping(t *testing.T) {
	rawTest := []string{
		"CMD-SHELL",
		"mongosh --quiet -u \"$$MONGO_INITDB_ROOT_USERNAME\" -p \"$$MONGO_INITDB_ROOT_PASSWORD\" --eval \"db.adminCommand('ping')\"",
	}

	cleanTest := make([]string, len(rawTest))
	for i, tCmd := range rawTest {
		cleanTest[i] = envparser.UnescapeDoubleDollar(tCmd)
	}

	assert.Equal(t, "CMD-SHELL", cleanTest[0])
	assert.Contains(t, cleanTest[1], "-u \"$MONGO_INITDB_ROOT_USERNAME\"")
	assert.Contains(t, cleanTest[1], "-p \"$MONGO_INITDB_ROOT_PASSWORD\"")
	assert.NotContains(t, cleanTest[1], "$$MONGO_INITDB_ROOT_USERNAME", "double dollar must be unescaped to single dollar")
}

// TestRegression_InterServiceConnection_MongoDefaultPort verifies that inter-service connection
// resolution uses standard MongoDB port 27017 and authSource=admin even if internal_port defaulted to 8080.
func TestRegression_InterServiceConnection_MongoDefaultPort(t *testing.T) {
	eng := &Engine{}

	projID := uuid.New()
	mongoSvcID := uuid.New()
	backendSvcID := uuid.New()

	project := &models.Project{
		ID:   projID,
		Name: "chat-app",
	}

	mongoSvc := &models.Service{
		ID:             mongoSvcID,
		ProjectID:      projID,
		Name:           "mongodb",
		Classification: models.ClassificationInfrastructure,
		InternalPort:   8080, // Defaulted to 8080 erroneously during compose import without ports
	}

	backendSvc := &models.Service{
		ID:             backendSvcID,
		ProjectID:      projID,
		Name:           "backend",
		Classification: models.ClassificationApplication,
		InternalPort:   5000,
	}

	allServices := []*models.Service{mongoSvc, backendSvc}

	backendEnv := map[string]string{
		"MONGO_ROOT_USERNAME": "test_admin",
		"MONGO_ROOT_PASSWORD": "test_dev_password_2026",
		"MONGODB_NAME":        "chat_app",
	}

	redactor := logging.NewLogRedactor()
	injectedEnv := eng.resolveInterServiceConnectionEnv(
		context.Background(),
		project,
		backendSvc,
		allServices,
		backendEnv,
		redactor,
		false,
		false,
	)

	envMap := make(map[string]string)
	for _, kv := range injectedEnv {
		parts := strings.SplitN(kv, "=", 2)
		if len(parts) == 2 {
			envMap[parts[0]] = parts[1]
		}
	}

	assert.Contains(t, envMap, "MONGODB_URL")
	mongoURL := envMap["MONGODB_URL"]
	assert.Contains(t, mongoURL, ":27017", "MongoDB connection string must use port 27017, not 8080")
	assert.Contains(t, mongoURL, "mongodb://test_admin:test_dev_password_2026@")
	assert.Contains(t, mongoURL, "authSource=admin", "MongoDB connection string with credentials must include authSource=admin")
	assert.Contains(t, mongoURL, "/chat_app", "MongoDB connection string must include target database name")

	assert.Contains(t, envMap, "MONGODB_CONNECTION_STRING")
	assert.Equal(t, mongoURL, envMap["MONGODB_CONNECTION_STRING"])

	assert.Contains(t, envMap, "MONGODB_URI")
	assert.Equal(t, mongoURL, envMap["MONGODB_URI"])

	assert.Contains(t, envMap, "MONGO_URL")
	assert.Equal(t, mongoURL, envMap["MONGO_URL"])

	assert.Contains(t, envMap, "SPRING_DATA_MONGODB_URI")
	assert.Equal(t, mongoURL, envMap["SPRING_DATA_MONGODB_URI"])

	assert.Equal(t, "mongodb", envMap["MONGO_HOST"])
	assert.Equal(t, "27017", envMap["MONGO_PORT"])
	assert.Equal(t, "mongodb", envMap["MONGODB_HOST"])
	assert.Equal(t, "27017", envMap["MONGODB_PORT"])
}

// TestRegression_InterServiceConnection_MongoWithSharedPortInEnv verifies that when a project has
// PORT=8080 in shared/project-level environment (e.g. from a monorepo root .env file), the MongoDB
// peer port and connection strings are NOT corrupted to 8080 and strictly preserve MongoDB port 27017.
func TestRegression_InterServiceConnection_MongoWithSharedPortInEnv(t *testing.T) {
	projID := uuid.New()
	mongoSvcID := uuid.New()
	backendSvcID := uuid.New()

	mockSL := &mockSecretLookup{
		envMaps: map[uuid.UUID]map[string]string{
			mongoSvcID: {
				"PORT":                "8080",
				"MONGO_ROOT_USERNAME": "kasina_admin",
				"MONGO_ROOT_PASSWORD": "kasina_dev_password_2026",
				"MONGODB_NAME":        "chat_app",
			},
		},
	}
	eng := &Engine{}
	eng.SetSecretLookup(mockSL)

	project := &models.Project{
		ID:   projID,
		Name: "kasina",
	}

	mongoSvc := &models.Service{
		ID:             mongoSvcID,
		ProjectID:      projID,
		Name:           "mongodb",
		Image:          "mongo:7.0",
		Classification: models.ClassificationInfrastructure,
		InternalPort:   8080, // Defaulted to 8080 during compose import without explicit ports
	}

	backendSvc := &models.Service{
		ID:             backendSvcID,
		ProjectID:      projID,
		Name:           "backend",
		Classification: models.ClassificationApplication,
		InternalPort:   8080,
	}

	allServices := []*models.Service{mongoSvc, backendSvc}

	backendEnv := map[string]string{
		"PORT":                "8080",
		"MONGO_ROOT_USERNAME": "kasina_admin",
		"MONGO_ROOT_PASSWORD": "kasina_dev_password_2026",
		"MONGODB_NAME":        "chat_app",
	}

	redactor := logging.NewLogRedactor()
	injectedEnv := eng.resolveInterServiceConnectionEnv(
		context.Background(),
		project,
		backendSvc,
		allServices,
		backendEnv,
		redactor,
		false,
		false,
	)

	envMap := make(map[string]string)
	for _, kv := range injectedEnv {
		parts := strings.SplitN(kv, "=", 2)
		if len(parts) == 2 {
			envMap[parts[0]] = parts[1]
		}
	}

	assert.Contains(t, envMap, "MONGODB_URL")
	mongoURL := envMap["MONGODB_URL"]
	assert.Contains(t, mongoURL, ":27017", "MongoDB connection string must use port 27017 even if PORT=8080 is in environment")
	assert.NotContains(t, mongoURL, ":8080", "MongoDB connection string must NEVER use application port 8080")
	assert.Contains(t, mongoURL, "mongodb://kasina_admin:kasina_dev_password_2026@")
	assert.Contains(t, mongoURL, "authSource=admin")
	assert.Contains(t, mongoURL, "/chat_app")

	assert.Equal(t, mongoURL, envMap["MONGODB_CONNECTION_STRING"])
	assert.Equal(t, mongoURL, envMap["MONGODB_URI"])
	assert.Equal(t, mongoURL, envMap["MONGO_URL"])
	assert.Equal(t, mongoURL, envMap["SPRING_DATA_MONGODB_URI"])

	assert.Equal(t, "mongodb", envMap["MONGO_HOST"])
	assert.Equal(t, "27017", envMap["MONGO_PORT"])
	assert.Equal(t, "mongodb", envMap["MONGODB_HOST"])
	assert.Equal(t, "27017", envMap["MONGODB_PORT"])
}

// TestRegression_RuntimeEnvMap_ResolvesAndUnescapesVariables verifies that ResolveEnvMap
// correctly interpolates variables and unescapes double dollar signs.
func TestRegression_RuntimeEnvMap_ResolvesAndUnescapesVariables(t *testing.T) {
	inputEnv := map[string]string{
		"MONGO_ROOT_USERNAME":        "admin_user",
		"MONGO_ROOT_PASSWORD":        "secret_pw",
		"MONGO_INITDB_ROOT_USERNAME": "${MONGO_ROOT_USERNAME:?must be set}",
		"MONGO_INITDB_ROOT_PASSWORD": "${MONGO_ROOT_PASSWORD}",
		"ESCAPED_SHELL_VAR":          "$$PATH",
		"DEFAULT_PORT":               "${UNSET_PORT:-3000}",
	}

	resolved, err := envparser.ResolveEnvMap(inputEnv, true)
	require.NoError(t, err)

	assert.Equal(t, "admin_user", resolved["MONGO_INITDB_ROOT_USERNAME"])
	assert.Equal(t, "secret_pw", resolved["MONGO_INITDB_ROOT_PASSWORD"])
	assert.Equal(t, "$PATH", resolved["ESCAPED_SHELL_VAR"])
	assert.Equal(t, "3000", resolved["DEFAULT_PORT"])
}

// TestRegression_LocalhostAutoHealing_RewritesDatabaseURLsAndHosts verifies that healLocalhostEnvironment
// auto-heals loopback/localhost URLs and hosts to peer container names while leaving remote/cloud URLs untouched.
func TestRegression_LocalhostAutoHealing_RewritesDatabaseURLsAndHosts(t *testing.T) {
	projID := uuid.New()
	mongoSvcID := uuid.New()
	postgresSvcID := uuid.New()
	redisSvcID := uuid.New()
	backendSvcID := uuid.New()

	project := &models.Project{
		ID:         projID,
		Name:       "sample-project",
		SourceType: models.SourceTypeLocalAgent,
	}

	mongoSvc := &models.Service{
		ID:             mongoSvcID,
		ProjectID:      projID,
		Name:           "mongodb",
		Classification: models.ClassificationInfrastructure,
		Image:          "mongo:7.0",
		InternalPort:   27017,
	}
	postgresSvc := &models.Service{
		ID:             postgresSvcID,
		ProjectID:      projID,
		Name:           "postgres",
		Classification: models.ClassificationInfrastructure,
		Image:          "postgres:16-alpine",
		InternalPort:   5432,
	}
	redisSvc := &models.Service{
		ID:             redisSvcID,
		ProjectID:      projID,
		Name:           "redis",
		Classification: models.ClassificationInfrastructure,
		Image:          "redis:7-alpine",
		InternalPort:   6379,
	}
	backendSvc := &models.Service{
		ID:             backendSvcID,
		ProjectID:      projID,
		Name:           "backend",
		Classification: models.ClassificationApplication,
		InternalPort:   8080,
	}

	allServices := []*models.Service{mongoSvc, postgresSvc, redisSvc, backendSvc}

	encKey := "dGhpcy1pcy1hLWRldi1rZXktY2hhbmdlLWluLXByb2Q="
	encryptor, err := crypto.NewEncryptor(encKey)
	require.NoError(t, err)

	mongoEntries := []services.EnvSnapshotEntry{
		{Key: "MONGO_INITDB_ROOT_USERNAME", Value: "test_admin", Scope: models.EnvScopeRuntime},
		{Key: "MONGO_INITDB_ROOT_PASSWORD", Value: "test_secret_pw", Scope: models.EnvScopeRuntime},
		{Key: "MONGO_INITDB_DATABASE", Value: "chat_app", Scope: models.EnvScopeRuntime},
	}
	mongoPlaintext, _ := json.Marshal(mongoEntries)
	mongoCipher, _ := encryptor.Encrypt(mongoPlaintext)

	_ = mongoCipher // used via secretService mock if DB present
	secretSvc := services.NewSecretService(nil, encryptor, nil)

	eng := &Engine{
		secretService: secretSvc,
	}

	backendEnv := map[string]string{
		"MONGODB_CONNECTION_STRING": "mongodb://localhost:27017/chat_app",
		"DATABASE_URL":              "postgres://forgelab:forgelab_dev_password@localhost:5432/chat_app",
		"REDIS_URL":                 "redis://127.0.0.1:6379/0",
		"PGHOST":                    "localhost",
		"MONGO_HOST":                "127.0.0.1",
		"REDIS_HOST":                "localhost",
		"EXTERNAL_ATLAS_URL":        "mongodb+srv://clouduser:cloudpass@cluster0.abcde.mongodb.net/prod?retryWrites=true",
	}

	redactor := logging.NewLogRedactor()
	eng.healLocalhostEnvironment(
		context.Background(),
		project,
		backendSvc,
		allServices,
		backendEnv,
		redactor,
		nil,
	)

	// MongoDB URL healed to container hostname
	assert.Contains(t, backendEnv["MONGODB_CONNECTION_STRING"], "mongodb://")
	assert.Contains(t, backendEnv["MONGODB_CONNECTION_STRING"], "mongodb:27017")
	assert.NotContains(t, backendEnv["MONGODB_CONNECTION_STRING"], "localhost")

	// PostgreSQL URL healed to container hostname
	assert.Contains(t, backendEnv["DATABASE_URL"], "postgres:5432")
	assert.NotContains(t, backendEnv["DATABASE_URL"], "localhost")

	// Redis URL healed to container hostname
	assert.Equal(t, "redis://redis:6379/0", backendEnv["REDIS_URL"])

	// Host variables healed
	assert.Equal(t, "postgres", backendEnv["PGHOST"])
	assert.Equal(t, "mongodb", backendEnv["MONGO_HOST"])
	assert.Equal(t, "redis", backendEnv["REDIS_HOST"])

	// External remote database must NOT be touched
	assert.Equal(t, "mongodb+srv://clouduser:cloudpass@cluster0.abcde.mongodb.net/prod?retryWrites=true", backendEnv["EXTERNAL_ATLAS_URL"])
}

// TestRegression_HierarchicalEnvResolution_ServiceOverridesRootWithoutCollision verifies that
// ResolveHierarchicalImportEntries avoids cross-service collision, correctly interpolating
// service-specific compose variables with root .env variables without being clobbered.
func TestRegression_HierarchicalEnvResolution_ServiceOverridesRootWithoutCollision(t *testing.T) {
	backendSvcID := uuid.New()

	entries := []services.ImportEnvVarEntry{
		// 1. Service Compose declaration (imported first from compose.yaml)
		{
			ServiceID: &backendSvcID,
			Key:       "MONGODB_CONNECTION_STRING",
			Value:     "mongodb://${MONGO_ROOT_USERNAME}:${MONGO_ROOT_PASSWORD}@mongodb:27017/${MONGODB_NAME:-chat_app}?authSource=admin",
			Scope:     models.EnvScopeRuntime,
		},
		{
			ServiceID: &backendSvcID,
			Key:       "SPRING_PROFILES_ACTIVE",
			Value:     "prod",
			Scope:     models.EnvScopeRuntime,
		},
		// 2. Root .env declarations (containing local-dev defaults)
		{
			ServiceID: nil,
			Key:       "MONGO_ROOT_USERNAME",
			Value:     "test_admin",
			Scope:     models.EnvScopeRuntime,
		},
		{
			ServiceID: nil,
			Key:       "MONGO_ROOT_PASSWORD",
			Value:     "test_password_123",
			Scope:     models.EnvScopeRuntime,
		},
		{
			ServiceID: nil,
			Key:       "MONGODB_NAME",
			Value:     "chat_app",
			Scope:     models.EnvScopeRuntime,
		},
		{
			ServiceID: nil,
			Key:       "MONGODB_CONNECTION_STRING",
			Value:     "mongodb://localhost:27017/chat_app",
			Scope:     models.EnvScopeRuntime,
		},
		{
			ServiceID: nil,
			Key:       "ESCAPED_SHELL_VAR",
			Value:     "$$PORT",
			Scope:     models.EnvScopeRuntime,
		},
	}

	resolved := services.ResolveHierarchicalImportEntries(entries)
	require.Len(t, resolved, len(entries))

	resMap := make(map[string]string)
	for _, e := range resolved {
		svcTag := "root"
		if e.ServiceID != nil {
			svcTag = "backend"
		}
		resMap[svcTag+":"+e.Key] = e.Value
	}

	// Service-level MONGODB_CONNECTION_STRING must interpolate root credentials and point to mongodb:27017!
	assert.Equal(t, "mongodb://test_admin:test_password_123@mongodb:27017/chat_app?authSource=admin", resMap["backend:MONGODB_CONNECTION_STRING"])
	assert.Equal(t, "prod", resMap["backend:SPRING_PROFILES_ACTIVE"])

	// Root-level MONGODB_CONNECTION_STRING is preserved as root without corrupting service level
	assert.Equal(t, "mongodb://localhost:27017/chat_app", resMap["root:MONGODB_CONNECTION_STRING"])
	assert.Equal(t, "test_admin", resMap["root:MONGO_ROOT_USERNAME"])
	assert.Equal(t, "$PORT", resMap["root:ESCAPED_SHELL_VAR"])
}
