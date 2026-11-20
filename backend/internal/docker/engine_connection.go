package docker

import (
	"context"
	"fmt"
	"net"
	"net/url"
	"strings"

	"github.com/google/uuid"

	"github.com/forgelab/backend/internal/logging"
	"github.com/forgelab/backend/internal/models"
)

// resolveInterServiceConnectionEnv computes the standard connection environment variables
// (e.g. DB_URL, REDIS_URL, BACKEND_INTERNAL_URL, NEXT_PUBLIC_API_URL) for consumer services
// communicating with peer infrastructure and application services.
func (e *Engine) resolveInterServiceConnectionEnv(
	execCtx context.Context,
	project *models.Project,
	service *models.Service,
	allProjectServices []*models.Service,
	runtimeEnvMap map[string]string,
	redactor *logging.LogRedactor,
	hasExplicitDatabaseURL bool,
	hasExplicitRedisURL bool,
) []string {
	var svcEnv []string

	netConfigMap := ExtractNetworkConfigMap(project.DeploymentPlan)
	sNets := service.Networks

	// Identify all database, cache, and backend services that share an effective network with this service
	var dbServices []*models.Service
	var redisServices []*models.Service
	var reachableBackendServices []*models.Service
	for _, p := range allProjectServices {
		if p.ID == service.ID {
			continue
		}
		if !DoServicesShareNetwork(project.ID, sNets, p.Networks, netConfigMap) {
			continue
		}
		pNameLower := strings.ToLower(p.Name)
		pImageLower := strings.ToLower(p.Image)
		isDB := strings.Contains(pNameLower, "postgres") || strings.Contains(pImageLower, "postgres") ||
			strings.Contains(pNameLower, "mysql") || strings.Contains(pNameLower, "mariadb") || strings.Contains(pImageLower, "mysql") ||
			strings.Contains(pNameLower, "mongo") || strings.Contains(pImageLower, "mongo") ||
			pNameLower == "db" || pNameLower == "database"
		if isDB {
			dbServices = append(dbServices, p)
		}
		isCache := strings.Contains(pNameLower, "redis") || strings.Contains(pImageLower, "redis") ||
			pNameLower == "cache" || pNameLower == "queue" || pNameLower == "valkey"
		if isCache {
			redisServices = append(redisServices, p)
		}
		if p.Role == models.RoleBackend {
			reachableBackendServices = append(reachableBackendServices, p)
		}
	}
	isSingleDB := len(dbServices) == 1
	isSingleRedis := len(redisServices) == 1
	isSingleBackend := len(reachableBackendServices) == 1

	for _, peer := range allProjectServices {
		if peer.ID == service.ID {
			continue
		}
		// Invariant: Do not generate misleading connection variables if services do not share an effective network!
		if !DoServicesShareNetwork(project.ID, sNets, peer.Networks, netConfigMap) {
			continue
		}

		peerNameLower := strings.ToLower(peer.Name)
		peerImageLower := strings.ToLower(peer.Image)
		isPostgres := strings.Contains(peerNameLower, "postgres") || strings.Contains(peerImageLower, "postgres")
		isRedis := strings.Contains(peerNameLower, "redis") || strings.Contains(peerImageLower, "redis") || strings.Contains(peerNameLower, "valkey") || strings.Contains(peerImageLower, "valkey")
		isMySQL := strings.Contains(peerNameLower, "mysql") || strings.Contains(peerNameLower, "mariadb") || strings.Contains(peerImageLower, "mysql") || strings.Contains(peerImageLower, "mariadb")
		isMongo := strings.Contains(peerNameLower, "mongo") || strings.Contains(peerImageLower, "mongo")

		// Query target peer service's own configuration and secrets (not the consumer's environment!)
		var peerEnvMap map[string]string
		if sl := e.getSecretLookup(); sl != nil {
			if m, _, err := sl.GetDecryptedEnvMap(execCtx, project.ID, &peer.ID, models.EnvScopeRuntime); err == nil && len(m) > 0 {
				peerEnvMap = m
			}
		}
		if peerEnvMap == nil {
			peerEnvMap = make(map[string]string)
		}

		// Authoritatively resolve peer's internal port (checking PORT in peer's environment/secrets)
		peerIntPort := models.ResolveEffectivePort(peer.Name, peer.Image, peer.InternalPort, peerEnvMap)

		upperName := strings.ToUpper(strings.ReplaceAll(peer.Name, "-", "_"))
		svcEnv = append(svcEnv, fmt.Sprintf("%s_HOST=%s", upperName, peer.Name))
		svcEnv = append(svcEnv, fmt.Sprintf("%s_PORT=%d", upperName, peerIntPort))

		lookupVal := func(keys ...string) string {
			for _, k := range keys {
				if v, ok := peerEnvMap[k]; ok && v != "" && v != "[REDACTED]" {
					return v
				}
				if v, ok := runtimeEnvMap[k]; ok && v != "" && v != "[REDACTED]" {
					return v
				}
			}
			return ""
		}

		if isRedis {
			redisPass := lookupVal("REDIS_PASSWORD")
			redisUser := lookupVal("REDIS_USER")
			redisURLObj := &url.URL{
				Scheme: "redis",
				Host:   fmt.Sprintf("%s:%d", peer.Name, peerIntPort),
				Path:   "/0",
			}
			if redisPass != "" {
				if redisUser != "" {
					redisURLObj.User = url.UserPassword(redisUser, redisPass)
				} else {
					redisURLObj.User = url.UserPassword("", redisPass)
				}
				redactor.AddSecret(redisPass)
			}
			redisURL := redisURLObj.String()
			redactor.AddSecret(redisURL)

			svcEnv = append(svcEnv, fmt.Sprintf("%s_URL=%s", upperName, redisURL))
			if _, ok := runtimeEnvMap["REDIS_HOST"]; !ok {
				svcEnv = append(svcEnv, fmt.Sprintf("REDIS_HOST=%s", peer.Name))
			}
			if _, ok := runtimeEnvMap["REDIS_PORT"]; !ok {
				svcEnv = append(svcEnv, fmt.Sprintf("REDIS_PORT=%d", peerIntPort))
			}
			// Unambiguous selection: only set generic REDIS_URL if there is exactly 1 redis service and not explicitly overridden
			if !hasExplicitRedisURL && isSingleRedis {
				svcEnv = append(svcEnv, fmt.Sprintf("REDIS_URL=%s", redisURL))
				hasExplicitRedisURL = true
			}
		} else if isPostgres {
			pgUser := "forgelab"
			pgPass := "forgelab_dev_password"
			pgDB := "forgelab"
			if u := lookupVal("POSTGRES_USER", "PGUSER"); u != "" {
				pgUser = u
			}
			if p := lookupVal("POSTGRES_PASSWORD", "PGPASSWORD"); p != "" {
				pgPass = p
			}
			if d := lookupVal("POSTGRES_DB", "PGDATABASE"); d != "" {
				pgDB = d
			}
			// Use standard library url.UserPassword to guarantee RFC-compliant percent encoding of credentials
			dbURLObj := &url.URL{
				Scheme:   "postgres",
				User:     url.UserPassword(pgUser, pgPass),
				Host:     fmt.Sprintf("%s:%d", peer.Name, peerIntPort),
				Path:     "/" + pgDB,
				RawQuery: "sslmode=disable",
			}
			dbURL := dbURLObj.String()
			redactor.AddSecret(pgPass)
			redactor.AddSecret(dbURL)

			svcEnv = append(svcEnv, fmt.Sprintf("%s_URL=%s", upperName, dbURL))
			if upperName == "POSTGRES" {
				svcEnv = append(svcEnv, fmt.Sprintf("POSTGRESQL_URL=%s", dbURL))
			}
			// Unambiguous selection: only set generic DATABASE_URL if there is exactly 1 database and not explicitly overridden
			if !hasExplicitDatabaseURL && isSingleDB {
				svcEnv = append(svcEnv, fmt.Sprintf("DATABASE_URL=%s", dbURL))
				hasExplicitDatabaseURL = true
			}
			if _, ok := runtimeEnvMap["POSTGRES_URL"]; !ok {
				svcEnv = append(svcEnv, fmt.Sprintf("POSTGRES_URL=%s", dbURL))
			}
			if _, ok := runtimeEnvMap["PGHOST"]; !ok {
				svcEnv = append(svcEnv, fmt.Sprintf("PGHOST=%s", peer.Name))
			}
			if _, ok := runtimeEnvMap["PGPORT"]; !ok {
				svcEnv = append(svcEnv, fmt.Sprintf("PGPORT=%d", peerIntPort))
			}
			if _, ok := runtimeEnvMap["PGUSER"]; !ok {
				svcEnv = append(svcEnv, fmt.Sprintf("PGUSER=%s", pgUser))
			}
			if _, ok := runtimeEnvMap["PGDATABASE"]; !ok {
				svcEnv = append(svcEnv, fmt.Sprintf("PGDATABASE=%s", pgDB))
			}
		} else if isMySQL {
			myUser := "root"
			myPass := "root"
			myDB := "forgelab"
			if u := lookupVal("MYSQL_USER", "MYSQL_ROOT_USER"); u != "" {
				myUser = u
			}
			if p := lookupVal("MYSQL_PASSWORD", "MYSQL_ROOT_PASSWORD"); p != "" {
				myPass = p
			}
			if d := lookupVal("MYSQL_DATABASE"); d != "" {
				myDB = d
			}
			dbURLObj := &url.URL{
				Scheme: "mysql",
				User:   url.UserPassword(myUser, myPass),
				Host:   fmt.Sprintf("%s:%d", peer.Name, peerIntPort),
				Path:   "/" + myDB,
			}
			dbURL := dbURLObj.String()
			redactor.AddSecret(myPass)
			redactor.AddSecret(dbURL)
			svcEnv = append(svcEnv, fmt.Sprintf("%s_URL=%s", upperName, dbURL))
			if !hasExplicitDatabaseURL && isSingleDB {
				svcEnv = append(svcEnv, fmt.Sprintf("DATABASE_URL=%s", dbURL))
				hasExplicitDatabaseURL = true
			}
			if _, ok := runtimeEnvMap["MYSQL_HOST"]; !ok {
				svcEnv = append(svcEnv, fmt.Sprintf("MYSQL_HOST=%s", peer.Name))
			}
			if _, ok := runtimeEnvMap["MYSQL_PORT"]; !ok {
				svcEnv = append(svcEnv, fmt.Sprintf("MYSQL_PORT=%d", peerIntPort))
			}
		} else if isMongo {
			mUser := lookupVal("MONGO_INITDB_ROOT_USERNAME", "MONGO_ROOT_USERNAME", "MONGODB_USER", "MONGODB_USERNAME")
			mPass := lookupVal("MONGO_INITDB_ROOT_PASSWORD", "MONGO_ROOT_PASSWORD", "MONGODB_PASSWORD")
			mDB := lookupVal("MONGO_INITDB_DATABASE", "MONGODB_NAME", "MONGO_DATABASE", "MONGODB_DATABASE")
			dbURLObj := &url.URL{
				Scheme: "mongodb",
				Host:   fmt.Sprintf("%s:%d", peer.Name, peerIntPort),
			}
			if mDB != "" {
				dbURLObj.Path = "/" + mDB
			}
			if mPass != "" {
				if mUser != "" {
					dbURLObj.User = url.UserPassword(mUser, mPass)
					dbURLObj.RawQuery = "authSource=admin"
				} else {
					dbURLObj.User = url.UserPassword("", mPass)
				}
				redactor.AddSecret(mPass)
			}
			dbURL := dbURLObj.String()
			redactor.AddSecret(dbURL)
			svcEnv = append(svcEnv, fmt.Sprintf("%s_URL=%s", upperName, dbURL))
			svcEnv = append(svcEnv, fmt.Sprintf("%s_CONNECTION_STRING=%s", upperName, dbURL))
			svcEnv = append(svcEnv, fmt.Sprintf("%s_URI=%s", upperName, dbURL))

			if upperName == "MONGODB" {
				svcEnv = append(svcEnv, fmt.Sprintf("MONGO_URL=%s", dbURL))
				svcEnv = append(svcEnv, fmt.Sprintf("MONGO_URI=%s", dbURL))
				svcEnv = append(svcEnv, fmt.Sprintf("MONGO_HOST=%s", peer.Name))
				svcEnv = append(svcEnv, fmt.Sprintf("MONGO_PORT=%d", peerIntPort))
			} else if upperName == "MONGO" {
				svcEnv = append(svcEnv, fmt.Sprintf("MONGODB_URL=%s", dbURL))
				svcEnv = append(svcEnv, fmt.Sprintf("MONGODB_URI=%s", dbURL))
				svcEnv = append(svcEnv, fmt.Sprintf("MONGODB_CONNECTION_STRING=%s", dbURL))
				svcEnv = append(svcEnv, fmt.Sprintf("MONGODB_HOST=%s", peer.Name))
				svcEnv = append(svcEnv, fmt.Sprintf("MONGODB_PORT=%d", peerIntPort))
			}

			if !hasExplicitDatabaseURL && isSingleDB {
				svcEnv = append(svcEnv, fmt.Sprintf("DATABASE_URL=%s", dbURL))
				hasExplicitDatabaseURL = true
			}
			if _, ok := runtimeEnvMap["MONGODB_CONNECTION_STRING"]; !ok {
				svcEnv = append(svcEnv, fmt.Sprintf("MONGODB_CONNECTION_STRING=%s", dbURL))
			}
			if _, ok := runtimeEnvMap["MONGODB_URI"]; !ok {
				svcEnv = append(svcEnv, fmt.Sprintf("MONGODB_URI=%s", dbURL))
			}
			if _, ok := runtimeEnvMap["MONGO_URL"]; !ok {
				svcEnv = append(svcEnv, fmt.Sprintf("MONGO_URL=%s", dbURL))
			}
			if _, ok := runtimeEnvMap["SPRING_DATA_MONGODB_URI"]; !ok {
				svcEnv = append(svcEnv, fmt.Sprintf("SPRING_DATA_MONGODB_URI=%s", dbURL))
			}
		} else {
			svcEnv = append(svcEnv, fmt.Sprintf("%s_URL=http://%s:%d", upperName, peer.Name, peerIntPort))
		}

		if peer.Role == models.RoleBackend {
			// Always provide service-specific backend URLs and endpoints
			svcEnv = append(svcEnv, fmt.Sprintf("%s_URL=http://%s:%d", upperName, peer.Name, peerIntPort))
			svcEnv = append(svcEnv, fmt.Sprintf("%s_INTERNAL_URL=http://%s:%d", upperName, peer.Name, peerIntPort))

			// Unambiguous selection: only set generic BACKEND_INTERNAL_URL, BACKEND_URL, and API_URL when exactly 1 reachable backend exists
			if isSingleBackend {
				svcEnv = append(svcEnv, fmt.Sprintf("BACKEND_INTERNAL_URL=http://%s:%d", peer.Name, peerIntPort))
				if service.Role == models.RoleFrontend {
					browserURL := "/api"
					if peer.CustomDomain != nil && *peer.CustomDomain != "" {
						browserURL = fmt.Sprintf("https://%s", *peer.CustomDomain)
					} else if peer.PreviewURL != nil && *peer.PreviewURL != "" && (service.PreviewURL == nil || *service.PreviewURL != *peer.PreviewURL) {
						browserURL = *peer.PreviewURL
					}

					if _, ok := runtimeEnvMap["NEXT_PUBLIC_API_URL"]; !ok {
						svcEnv = append(svcEnv, fmt.Sprintf("NEXT_PUBLIC_API_URL=%s", browserURL))
					}
					if _, ok := runtimeEnvMap["VITE_API_URL"]; !ok {
						svcEnv = append(svcEnv, fmt.Sprintf("VITE_API_URL=%s", browserURL))
					}
					if _, ok := runtimeEnvMap["API_URL"]; !ok {
						svcEnv = append(svcEnv, fmt.Sprintf("API_URL=%s", browserURL))
					}
					// Provide container-to-container backend URL for server-side rendering (SSR)
					if _, ok := runtimeEnvMap["BACKEND_URL"]; !ok {
						svcEnv = append(svcEnv, fmt.Sprintf("BACKEND_URL=http://%s:%d", peer.Name, peerIntPort))
					}
				} else {
					svcEnv = append(svcEnv, fmt.Sprintf("BACKEND_URL=http://%s:%d", peer.Name, peerIntPort))
					svcEnv = append(svcEnv, fmt.Sprintf("API_URL=http://%s:%d", peer.Name, peerIntPort))
				}
			}
		}
	}

	return svcEnv
}

func isLocalhostString(h string) bool {
	h = strings.ToLower(strings.TrimSpace(h))
	if strings.Contains(h, ":") {
		if sh, _, err := net.SplitHostPort(h); err == nil {
			h = sh
		}
	}
	return h == "localhost" || h == "127.0.0.1" || h == "0.0.0.0" || h == "::1" || h == "host.docker.internal"
}

// healLocalhostEnvironment inspects consumer service's runtime environment variables and rewrites any
// loopback/localhost references pointing to peer services to the peer's actual container DNS hostname and port.
// This prevents connection refused failures when deploying projects with local-dev configurations.
func (e *Engine) healLocalhostEnvironment(
	execCtx context.Context,
	project *models.Project,
	service *models.Service,
	allProjectServices []*models.Service,
	runtimeEnvMap map[string]string,
	redactor *logging.LogRedactor,
	logFn func(string),
) {
	if len(runtimeEnvMap) == 0 {
		return
	}

	var mongoPeers []*models.Service
	var postgresPeers []*models.Service
	var mysqlPeers []*models.Service
	var redisPeers []*models.Service
	var backendPeers []*models.Service

	netConfigMap := ExtractNetworkConfigMap(project.DeploymentPlan)
	sNets := service.Networks

	for _, p := range allProjectServices {
		if p.ID == service.ID {
			continue
		}
		// Invariant: Do not auto-heal localhost to unreachable peers on isolated networks
		if !DoServicesShareNetwork(project.ID, sNets, p.Networks, netConfigMap) {
			continue
		}
		pNameLower := strings.ToLower(p.Name)
		pImageLower := strings.ToLower(p.Image)

		if strings.Contains(pNameLower, "mongo") || strings.Contains(pImageLower, "mongo") {
			mongoPeers = append(mongoPeers, p)
		} else if strings.Contains(pNameLower, "postgres") || strings.Contains(pImageLower, "postgres") {
			postgresPeers = append(postgresPeers, p)
		} else if strings.Contains(pNameLower, "mysql") || strings.Contains(pNameLower, "mariadb") || strings.Contains(pImageLower, "mysql") || strings.Contains(pImageLower, "mariadb") {
			mysqlPeers = append(mysqlPeers, p)
		} else if strings.Contains(pNameLower, "redis") || strings.Contains(pImageLower, "redis") || strings.Contains(pNameLower, "valkey") || strings.Contains(pImageLower, "valkey") {
			redisPeers = append(redisPeers, p)
		}
		if p.Role == models.RoleBackend {
			backendPeers = append(backendPeers, p)
		}
	}

	peerEnvCache := make(map[uuid.UUID]map[string]string)
	getPeerEnv := func(p *models.Service) map[string]string {
		if env, ok := peerEnvCache[p.ID]; ok {
			return env
		}
		m := make(map[string]string)
		if sl := e.getSecretLookup(); sl != nil {
			if decrypted, _, err := sl.GetDecryptedEnvMap(execCtx, project.ID, &p.ID, models.EnvScopeRuntime); err == nil && len(decrypted) > 0 {
				m = decrypted
			}
		}
		peerEnvCache[p.ID] = m
		return m
	}

	getPeerPort := func(p *models.Service, defaultPort int) int {
		pEnv := getPeerEnv(p)
		effPort := models.ResolveEffectivePort(p.Name, p.Image, p.InternalPort, pEnv)
		if effPort > 0 && effPort != 8080 {
			return effPort
		}
		if defaultPort > 0 {
			return defaultPort
		}
		return effPort
	}

	for k, v := range runtimeEnvMap {
		trimmedV := strings.TrimSpace(v)
		if trimmedV == "" || trimmedV == "[REDACTED]" {
			continue
		}

		// 1. URL auto-healing
		if strings.Contains(trimmedV, "://") {
			u, err := url.Parse(trimmedV)
			if err == nil && isLocalhostString(u.Hostname()) {
				scheme := strings.ToLower(u.Scheme)
				switch {
				case (scheme == "mongodb" || scheme == "mongodb+srv") && len(mongoPeers) > 0:
					mp := mongoPeers[0]
					mpPort := getPeerPort(mp, 27017)
					mpEnv := getPeerEnv(mp)
					mUser := mpEnv["MONGO_INITDB_ROOT_USERNAME"]
					if mUser == "" {
						mUser = mpEnv["MONGO_ROOT_USERNAME"]
					}
					if mUser == "" {
						mUser = mpEnv["MONGODB_USER"]
					}
					if mUser == "" {
						mUser = mpEnv["MONGODB_USERNAME"]
					}
					mPass := mpEnv["MONGO_INITDB_ROOT_PASSWORD"]
					if mPass == "" {
						mPass = mpEnv["MONGO_ROOT_PASSWORD"]
					}
					if mPass == "" {
						mPass = mpEnv["MONGODB_PASSWORD"]
					}
					mDB := mpEnv["MONGO_INITDB_DATABASE"]
					if mDB == "" {
						mDB = mpEnv["MONGODB_NAME"]
					}
					if mDB == "" {
						mDB = mpEnv["MONGO_DATABASE"]
					}
					if mDB == "" {
						mDB = mpEnv["MONGODB_DATABASE"]
					}

					u.Host = fmt.Sprintf("%s:%d", mp.Name, mpPort)
					if u.User == nil && mPass != "" {
						if mUser != "" {
							u.User = url.UserPassword(mUser, mPass)
						} else {
							u.User = url.UserPassword("", mPass)
						}
					}
					if mPass != "" && !strings.Contains(u.RawQuery, "authSource") {
						if u.RawQuery != "" {
							u.RawQuery += "&authSource=admin"
						} else {
							u.RawQuery = "authSource=admin"
						}
					}
					if (u.Path == "" || u.Path == "/") && mDB != "" {
						u.Path = "/" + mDB
					}
					newVal := u.String()
					runtimeEnvMap[k] = newVal
					if redactor != nil {
						redactor.AddSecret(newVal)
						if mPass != "" {
							redactor.AddSecret(mPass)
						}
					}
					if logFn != nil {
						logFn(fmt.Sprintf("Auto-healed %s: updated localhost to container '%s'", k, mp.Name))
					}

				case (scheme == "postgres" || scheme == "postgresql") && len(postgresPeers) > 0:
					pp := postgresPeers[0]
					ppPort := getPeerPort(pp, 5432)
					ppEnv := getPeerEnv(pp)
					pgUser := ppEnv["POSTGRES_USER"]
					if pgUser == "" {
						pgUser = ppEnv["PGUSER"]
					}
					if pgUser == "" {
						pgUser = "forgelab"
					}
					pgPass := ppEnv["POSTGRES_PASSWORD"]
					if pgPass == "" {
						pgPass = ppEnv["PGPASSWORD"]
					}
					if pgPass == "" {
						pgPass = "forgelab_dev_password"
					}
					pgDB := ppEnv["POSTGRES_DB"]
					if pgDB == "" {
						pgDB = ppEnv["PGDATABASE"]
					}
					if pgDB == "" {
						pgDB = "forgelab"
					}

					u.Host = fmt.Sprintf("%s:%d", pp.Name, ppPort)
					if u.User == nil && pgPass != "" {
						u.User = url.UserPassword(pgUser, pgPass)
					}
					if (u.Path == "" || u.Path == "/") && pgDB != "" {
						u.Path = "/" + pgDB
					}
					newVal := u.String()
					runtimeEnvMap[k] = newVal
					if redactor != nil {
						redactor.AddSecret(newVal)
						if pgPass != "" {
							redactor.AddSecret(pgPass)
						}
					}
					if logFn != nil {
						logFn(fmt.Sprintf("Auto-healed %s: updated localhost to container '%s'", k, pp.Name))
					}

				case (scheme == "mysql" || scheme == "mariadb") && len(mysqlPeers) > 0:
					myP := mysqlPeers[0]
					myPort := getPeerPort(myP, 3306)
					myEnv := getPeerEnv(myP)
					myUser := myEnv["MYSQL_USER"]
					if myUser == "" {
						myUser = myEnv["MYSQL_ROOT_USER"]
					}
					if myUser == "" {
						myUser = "root"
					}
					myPass := myEnv["MYSQL_PASSWORD"]
					if myPass == "" {
						myPass = myEnv["MYSQL_ROOT_PASSWORD"]
					}
					if myPass == "" {
						myPass = "root"
					}
					myDB := myEnv["MYSQL_DATABASE"]
					if myDB == "" {
						myDB = "forgelab"
					}

					u.Host = fmt.Sprintf("%s:%d", myP.Name, myPort)
					if u.User == nil && myPass != "" {
						u.User = url.UserPassword(myUser, myPass)
					}
					if (u.Path == "" || u.Path == "/") && myDB != "" {
						u.Path = "/" + myDB
					}
					newVal := u.String()
					runtimeEnvMap[k] = newVal
					if redactor != nil {
						redactor.AddSecret(newVal)
						if myPass != "" {
							redactor.AddSecret(myPass)
						}
					}
					if logFn != nil {
						logFn(fmt.Sprintf("Auto-healed %s: updated localhost to container '%s'", k, myP.Name))
					}

				case (scheme == "redis" || scheme == "rediss") && len(redisPeers) > 0:
					rp := redisPeers[0]
					rpPort := getPeerPort(rp, 6379)
					rpEnv := getPeerEnv(rp)
					redisPass := rpEnv["REDIS_PASSWORD"]
					u.Host = fmt.Sprintf("%s:%d", rp.Name, rpPort)
					if u.User == nil && redisPass != "" {
						u.User = url.UserPassword("", redisPass)
					}
					newVal := u.String()
					runtimeEnvMap[k] = newVal
					if redactor != nil {
						redactor.AddSecret(newVal)
					}
					if logFn != nil {
						logFn(fmt.Sprintf("Auto-healed %s: updated localhost to container '%s'", k, rp.Name))
					}

				case (scheme == "http" || scheme == "https") && len(backendPeers) > 0:
					if k == "BACKEND_URL" || k == "BACKEND_INTERNAL_URL" || k == "API_INTERNAL_URL" {
						bp := backendPeers[0]
						bpPort := getPeerPort(bp, 8080)
						u.Host = fmt.Sprintf("%s:%d", bp.Name, bpPort)
						newVal := u.String()
						runtimeEnvMap[k] = newVal
						if logFn != nil {
							logFn(fmt.Sprintf("Auto-healed %s: updated localhost to container '%s'", k, bp.Name))
						}
					} else if service.Role == models.RoleFrontend && (k == "NEXT_PUBLIC_API_URL" || k == "VITE_API_URL" || k == "REACT_APP_API_URL" || k == "NUXT_PUBLIC_API_URL" || k == "PUBLIC_API_URL") {
						// Client-side browser variables targeting localhost break when accessed from remote devices.
						// Rewrite them to same-origin relative path (e.g. "/api") to ensure universal reachability.
						targetPath := "/api"
						if u.Path != "" && u.Path != "/" {
							targetPath = u.Path
						}
						runtimeEnvMap[k] = targetPath
						if logFn != nil {
							logFn(fmt.Sprintf("Auto-healed %s: updated localhost reference to same-origin '%s' for remote reachability", k, targetPath))
						}
					}
				}
			}
			continue
		}

		// 2. Hostname variable auto-healing
		if isLocalhostString(trimmedV) {
			upperK := strings.ToUpper(k)
			switch {
			case (upperK == "MONGO_HOST" || upperK == "MONGODB_HOST") && len(mongoPeers) > 0:
				runtimeEnvMap[k] = mongoPeers[0].Name
				if logFn != nil {
					logFn(fmt.Sprintf("Auto-healed %s: updated localhost to container '%s'", k, mongoPeers[0].Name))
				}
			case (upperK == "PGHOST" || upperK == "POSTGRES_HOST") && len(postgresPeers) > 0:
				runtimeEnvMap[k] = postgresPeers[0].Name
				if logFn != nil {
					logFn(fmt.Sprintf("Auto-healed %s: updated localhost to container '%s'", k, postgresPeers[0].Name))
				}
			case upperK == "MYSQL_HOST" && len(mysqlPeers) > 0:
				runtimeEnvMap[k] = mysqlPeers[0].Name
				if logFn != nil {
					logFn(fmt.Sprintf("Auto-healed %s: updated localhost to container '%s'", k, mysqlPeers[0].Name))
				}
			case upperK == "REDIS_HOST" && len(redisPeers) > 0:
				runtimeEnvMap[k] = redisPeers[0].Name
				if logFn != nil {
					logFn(fmt.Sprintf("Auto-healed %s: updated localhost to container '%s'", k, redisPeers[0].Name))
				}
			case upperK == "DB_HOST" || upperK == "DATABASE_HOST":
				if len(mongoPeers) == 1 && len(postgresPeers) == 0 && len(mysqlPeers) == 0 {
					runtimeEnvMap[k] = mongoPeers[0].Name
					if logFn != nil {
						logFn(fmt.Sprintf("Auto-healed %s: updated localhost to container '%s'", k, mongoPeers[0].Name))
					}
				} else if len(postgresPeers) == 1 && len(mongoPeers) == 0 && len(mysqlPeers) == 0 {
					runtimeEnvMap[k] = postgresPeers[0].Name
					if logFn != nil {
						logFn(fmt.Sprintf("Auto-healed %s: updated localhost to container '%s'", k, postgresPeers[0].Name))
					}
				} else if len(mysqlPeers) == 1 && len(mongoPeers) == 0 && len(postgresPeers) == 0 {
					runtimeEnvMap[k] = mysqlPeers[0].Name
					if logFn != nil {
						logFn(fmt.Sprintf("Auto-healed %s: updated localhost to container '%s'", k, mysqlPeers[0].Name))
					}
				}
			}
		}
	}
}
