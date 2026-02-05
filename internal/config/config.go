package config

import (
	"strings"
	"unicode"
)

// Backend framework identifier (template folder name).
const (
	BackendGin   = "gin"
	BackendFiber = "fiber"
	BackendEcho  = "echo"
)

// Database identifier.
const (
	DBNone     = ""
	DBPostgres = "postgres"
	DBMySQL    = "mysql"
	DBMongoDB  = "mongodb"
)

// Auth identifier.
const (
	AuthNone  = ""
	AuthGoogle = "google"
)

// Config holds user choices for the generated project.
type Config struct {
	ProjectName     string
	ModulePath      string
	Backend         string // gin | fiber | echo
	Database        string // "" | postgres | mysql | mongodb
	Auth            string // "" | google
	UseRefreshToken bool   // when auth=google: issue refresh token and add /auth/refresh (default false)
	IncludeCRUD     bool
	IncludeFrontend bool
	// Env holds env vars collected interactively (DATABASE_URL, GOOGLE_CLIENT_ID, etc.). Written to backend/.env.
	Env map[string]string
}

// ValidBackends returns the list of supported backend frameworks.
func ValidBackends() []string {
	return []string{BackendGin, BackendFiber, BackendEcho}
}

// ValidDatabases returns the list of supported database options (including none).
func ValidDatabases() []string {
	return []string{DBNone, DBPostgres, DBMySQL, DBMongoDB}
}

// ValidAuths returns the list of supported auth options (including none).
func ValidAuths() []string {
	return []string{AuthNone, AuthGoogle}
}

// IsValidBackend reports whether b is a supported backend.
func IsValidBackend(b string) bool {
	for _, v := range ValidBackends() {
		if b == v {
			return true
		}
	}
	return false
}

// IsValidDatabase reports whether d is a supported database.
func IsValidDatabase(d string) bool {
	if d == "" {
		return true
	}
	for _, v := range []string{DBPostgres, DBMySQL, DBMongoDB} {
		if d == v {
			return true
		}
	}
	return false
}

// IsValidAuth reports whether a is a supported auth.
func IsValidAuth(a string) bool {
	if a == "" {
		return true
	}
	return a == AuthGoogle
}

// HasDatabase returns true if a database was selected.
func (c *Config) HasDatabase() bool { return c.Database != "" }

// HasAuth returns true if auth was selected.
func (c *Config) HasAuth() bool { return c.Auth != "" }

// SanitizeProjectName returns a name safe for directories and Go module paths.
func SanitizeProjectName(name string) string {
	var b strings.Builder
	for _, r := range strings.TrimSpace(name) {
		if unicode.IsLetter(r) || unicode.IsNumber(r) || r == '-' || r == '_' {
			b.WriteRune(r)
		} else if r == ' ' || r == '.' {
			b.WriteRune('-')
		}
	}
	s := b.String()
	if s == "" {
		return "my-app"
	}
	return strings.ToLower(s)
}
