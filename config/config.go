// Package config centralizes openresourcebuild's runtime configuration.
// Values are sourced from environment variables once at process startup,
// following twelve-factor conventions: no config files, no flags, so the
// same binary behaves identically in any environment that sets the right
// variables.
package config

import (
	"cmp"
	"os"
)

var (
	// PAMService is the PAM service name openresourcebuild authenticates
	// users against; it must correspond to a file under /etc/pam.d/ (see
	// internal/pkg/pam's package doc). Overridable via
	// OPENRESOURCEBUILD_PAM_SERVICE.
	PAMService = cmp.Or(os.Getenv("OPENRESOURCEBUILD_PAM_SERVICE"), "openresourcebuild")

	// CookieSecret is a base64-encoded 32-byte key used to encrypt session
	// cookies (see encryptcookie.GenerateKey). Overridable via
	// OPENRESOURCEBUILD_COOKIE_SECRET. If empty, the server falls back to
	// an ephemeral key generated at startup — see server.cookieSecret's
	// doc comment for what that costs (sessions do not survive a restart).
	CookieSecret = os.Getenv("OPENRESOURCEBUILD_COOKIE_SECRET")

	// ListenAddr is the address openresourcebuild's HTTP server binds to.
	// Overridable via OPENRESOURCEBUILD_LISTEN_ADDR. Accepts either a bare
	// port ("8080") or a full host:port pair (see server.normalizeAddr).
	ListenAddr = cmp.Or(os.Getenv("OPENRESOURCEBUILD_LISTEN_ADDR"), ":8080") // change to 127.0.0.1:8080
)
