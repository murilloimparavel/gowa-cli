package auth

import (
	"encoding/base64"

	"github.com/murilloimparavel/gowa-cli/internal/config"
)

// Auth provides authentication helpers based on stored config credentials.
type Auth struct {
	cfg *config.Config
}

// New creates an Auth instance backed by the given config.
func New(cfg *config.Config) *Auth {
	return &Auth{cfg: cfg}
}

// IsAuthenticated returns true when both username and password are configured.
func (a *Auth) IsAuthenticated() bool {
	return a.cfg.Username() != "" && a.cfg.Password() != ""
}

// BasicAuthHeader returns the HTTP Basic Auth header value
// ("Basic <base64(username:password)>").
func (a *Auth) BasicAuthHeader() string {
	creds := a.cfg.Username() + ":" + a.cfg.Password()
	return "Basic " + base64.StdEncoding.EncodeToString([]byte(creds))
}
