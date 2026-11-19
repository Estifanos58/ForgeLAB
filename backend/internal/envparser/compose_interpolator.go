package envparser

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode"
)

// LoadEnvHierarchy loads environment variables from standard .env file locations
// respecting precedence: composeDir > repoRoot, and .env.local > .env.
// Host environment variables are used as a fallback if not present in .env files.
func LoadEnvHierarchy(repoRoot, composeDir string) map[string]string {
	result := make(map[string]string)

	// 1. Host environment as lowest-priority baseline
	for _, env := range os.Environ() {
		parts := strings.SplitN(env, "=", 2)
		if len(parts) == 2 {
			result[parts[0]] = parts[1]
		}
	}

	// Helper to load file if exists
	loadFile := func(p string) {
		if fi, err := os.Stat(p); err == nil && !fi.IsDir() {
			if vars, err := ParseFile(p); err == nil {
				for k, v := range vars {
					result[k] = v
				}
			}
		}
	}

	// 2. repoRoot .env then .env.local
	if repoRoot != "" {
		loadFile(filepath.Join(repoRoot, ".env"))
		loadFile(filepath.Join(repoRoot, ".env.local"))
	}

	// 3. composeDir .env then .env.local (if different from repoRoot)
	if composeDir != "" && composeDir != repoRoot {
		loadFile(filepath.Join(composeDir, ".env"))
		loadFile(filepath.Join(composeDir, ".env.local"))
	}

	return result
}

// UnescapeDoubleDollar converts "$$" to "$" in accordance with Compose specification.
func UnescapeDoubleDollar(s string) string {
	return strings.ReplaceAll(s, "$$", "$")
}

// isVarStartChar checks if a rune can start an environment variable name.
func isVarStartChar(r rune) bool {
	return r == '_' || unicode.IsLetter(r)
}

// isVarChar checks if a rune can be part of an environment variable name.
func isVarChar(r rune) bool {
	return r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r)
}

// ExpandComposeVariables expands environment variable references in Compose content
// according to the Compose specification:
// - $$ -> literal $
// - $VAR or ${VAR} -> value of VAR, or empty if unset
// - ${VAR:-default} -> value of VAR if set and non-empty, else default
// - ${VAR-default}  -> value of VAR if set, else default
// - ${VAR:?error}   -> value of VAR if set and non-empty, else error (if strictRequired)
// - ${VAR?error}    -> value of VAR if set, else error (if strictRequired)
// - ${VAR:+replacement} -> replacement if VAR set and non-empty, else empty
// - ${VAR+replacement}  -> replacement if VAR set, else empty
func ExpandComposeVariables(content string, envLookup func(key string) (string, bool), strictRequired bool) (string, error) {
	if envLookup == nil {
		envLookup = os.LookupEnv
	}

	var sb strings.Builder
	sb.Grow(len(content))

	i := 0
	n := len(content)

	for i < n {
		if content[i] != '$' {
			sb.WriteByte(content[i])
			i++
			continue
		}

		// content[i] == '$'
		if i+1 >= n {
			// Trailing single '$'
			sb.WriteByte('$')
			i++
			break
		}

		// Check for escaped '$$'
		if content[i+1] == '$' {
			sb.WriteByte('$')
			i += 2
			continue
		}

		// Check for '${...}'
		if content[i+1] == '{' {
			closingIdx := strings.IndexByte(content[i+2:], '}')
			if closingIdx == -1 {
				// No closing brace, leave as literal
				sb.WriteString(content[i : i+2])
				i += 2
				continue
			}
			closingIdx += i + 2
			expr := content[i+2 : closingIdx]

			expanded, err := evaluateComposeExpression(expr, envLookup, strictRequired)
			if err != nil {
				return "", err
			}
			sb.WriteString(expanded)
			i = closingIdx + 1
			continue
		}

		// Check for '$VAR' (without braces)
		if isVarStartChar(rune(content[i+1])) {
			j := i + 1
			for j < n && isVarChar(rune(content[j])) {
				j++
			}
			varName := content[i+1 : j]
			val, _ := envLookup(varName)
			sb.WriteString(val)
			i = j
			continue
		}

		// '$' followed by non-var char (e.g. '$1' or '$ ')
		sb.WriteByte('$')
		i++
	}

	return sb.String(), nil
}

// evaluateComposeExpression evaluates the contents inside `${...}`
func evaluateComposeExpression(expr string, lookup func(string) (string, bool), strictRequired bool) (string, error) {
	if len(expr) == 0 {
		return "${}", nil
	}

	if !isVarStartChar(rune(expr[0])) {
		return "${" + expr + "}", nil
	}

	j := 0
	for j < len(expr) && isVarChar(rune(expr[j])) {
		j++
	}

	varName := expr[:j]
	remainder := expr[j:]

	if remainder == "" {
		val, _ := lookup(varName)
		return val, nil
	}

	// Operator matching:
	// :- (use default if unset or empty)
	if strings.HasPrefix(remainder, ":-") {
		defaultVal := remainder[2:]
		val, ok := lookup(varName)
		if !ok || val == "" {
			return defaultVal, nil
		}
		return val, nil
	}

	// - (use default if unset)
	if strings.HasPrefix(remainder, "-") {
		defaultVal := remainder[1:]
		val, ok := lookup(varName)
		if !ok {
			return defaultVal, nil
		}
		return val, nil
	}

	// :? (error if unset or empty)
	if strings.HasPrefix(remainder, ":?") {
		errMsg := remainder[2:]
		val, ok := lookup(varName)
		if !ok || val == "" {
			if strictRequired {
				if errMsg == "" {
					errMsg = fmt.Sprintf("environment variable '%s' is required and cannot be empty", varName)
				}
				return "", fmt.Errorf("required environment variable '%s' is not set: %s", varName, errMsg)
			}
			return "", nil
		}
		return val, nil
	}

	// ? (error if unset)
	if strings.HasPrefix(remainder, "?") {
		errMsg := remainder[1:]
		val, ok := lookup(varName)
		if !ok {
			if strictRequired {
				if errMsg == "" {
					errMsg = fmt.Sprintf("environment variable '%s' is required", varName)
				}
				return "", fmt.Errorf("required environment variable '%s' is not set: %s", varName, errMsg)
			}
			return "", nil
		}
		return val, nil
	}

	// :+ (replacement if set and non-empty)
	if strings.HasPrefix(remainder, ":+") {
		repl := remainder[2:]
		val, ok := lookup(varName)
		if ok && val != "" {
			return repl, nil
		}
		return "", nil
	}

	// + (replacement if set)
	if strings.HasPrefix(remainder, "+") {
		repl := remainder[1:]
		_, ok := lookup(varName)
		if ok {
			return repl, nil
		}
		return "", nil
	}

	// Unknown operator, leave as-is
	return "${" + expr + "}", nil
}

// FindRequiredVariables inspects compose content and returns all variables
// defined with :? or ? along with their error messages.
func FindRequiredVariables(content string) map[string]string {
	req := make(map[string]string)
	i := 0
	n := len(content)

	for i < n {
		if content[i] != '$' || i+1 >= n {
			i++
			continue
		}
		if content[i+1] == '$' {
			i += 2
			continue
		}
		if content[i+1] == '{' {
			closingIdx := strings.IndexByte(content[i+2:], '}')
			if closingIdx == -1 {
				i += 2
				continue
			}
			closingIdx += i + 2
			expr := content[i+2 : closingIdx]
			if len(expr) > 0 && isVarStartChar(rune(expr[0])) {
				j := 0
				for j < len(expr) && isVarChar(rune(expr[j])) {
					j++
				}
				varName := expr[:j]
				remainder := expr[j:]
				if strings.HasPrefix(remainder, ":?") {
					msg := remainder[2:]
					if msg == "" {
						msg = fmt.Sprintf("%s must be set", varName)
					}
					req[varName] = msg
				} else if strings.HasPrefix(remainder, "?") {
					msg := remainder[1:]
					if msg == "" {
						msg = fmt.Sprintf("%s must be set", varName)
					}
					req[varName] = msg
				}
			}
			i = closingIdx + 1
			continue
		}
		i++
	}

	return req
}

// ResolveEnvMap resolves variable references (e.g. ${OTHER_VAR}) within an environment map.
// It performs up to 5 passes to resolve chained references (e.g. A->B->C).
// Also unescapes double dollar signs ("$$" -> "$") without double-expanding escaped tokens.
func ResolveEnvMap(envMap map[string]string, strictRequired bool) (map[string]string, error) {
	if len(envMap) == 0 {
		return envMap, nil
	}

	result := make(map[string]string, len(envMap))
	for k, v := range envMap {
		result[k] = v
	}

	const escDollarSentinel = "\x00ESC_DOLLAR\x00"

	// Protect "$$" from multi-pass expansion
	for k, v := range result {
		if strings.Contains(v, "$$") {
			result[k] = strings.ReplaceAll(v, "$$", escDollarSentinel)
		}
	}

	// Perform resolution passes
	for pass := 0; pass < 5; pass++ {
		hasChanges := false
		lookup := func(k string) (string, bool) {
			if v, ok := result[k]; ok {
				return v, true
			}
			return os.LookupEnv(k)
		}

		for k, v := range result {
			if strings.Contains(v, "$") {
				expanded, err := ExpandComposeVariables(v, lookup, strictRequired)
				if err != nil {
					return nil, fmt.Errorf("variable '%s': %w", k, err)
				}
				if expanded != v {
					result[k] = expanded
					hasChanges = true
				}
			}
		}

		if !hasChanges {
			break
		}
	}

	// Final pass: restore sentinel to single "$" and unescape any remaining "$$"
	for k, v := range result {
		if strings.Contains(v, escDollarSentinel) {
			result[k] = strings.ReplaceAll(v, escDollarSentinel, "$")
		}
		if strings.Contains(v, "$$") {
			result[k] = UnescapeDoubleDollar(result[k])
		}
	}

	return result, nil
}
