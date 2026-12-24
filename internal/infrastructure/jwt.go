package infrastructure

import (
	"user_service/internal/api"

	"github.com/thaiduong1705/common_pkgs/jwt"
)

// CreateJwtGenerator creates the token signer from the private key path in cfg.
func CreateJwtGenerator(cfg *api.Config) (jwt.Generator, error) {
	return jwt.NewGenerator(cfg.PrivatePath)
}

// CreateJwtValidator creates the token verifier from the public key path in cfg.
func CreateJwtValidator(cfg *api.Config) (jwt.Validator, error) {
	return jwt.NewValidator(cfg.PublicPath)
}
