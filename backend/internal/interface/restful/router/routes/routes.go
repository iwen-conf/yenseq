// Package routes centralizes REST route registration.
package routes

import (
	"cloudpsi-backend/internal/domain/repositories"
	"cloudpsi-backend/internal/interface/restful/controllers"
	"github.com/gin-gonic/gin"
)

// Config describes the dependencies needed to register API routes.
type Config struct {
	Engine              *gin.Engine
	Prefixes            []string
	Controllers         *controllers.Controllers
	PublicMiddlewares   []gin.HandlerFunc
	AuthOnlyMiddlewares []gin.HandlerFunc
	AuthzMiddlewares    []gin.HandlerFunc
	UploadMiddlewares   []gin.HandlerFunc
	Querier             repositories.Querier
}

// RegisterAll registers all routes grouped by API version prefix.
func RegisterAll(cfg *Config) {
	prefixes := cfg.Prefixes
	if len(prefixes) == 0 {
		prefixes = []string{"/api/v1"}
	}
	for _, prefix := range prefixes {
		registerVersionRoutes(cfg.Engine.Group(prefix), cfg)
	}
}

func registerVersionRoutes(api *gin.RouterGroup, cfg *Config) {
	public := api.Group("")
	if len(cfg.PublicMiddlewares) > 0 {
		public.Use(cfg.PublicMiddlewares...)
	}
	registerPublicRoutes(public, cfg.Controllers)

	authOnly := api.Group("")
	if len(cfg.AuthOnlyMiddlewares) > 0 {
		authOnly.Use(cfg.AuthOnlyMiddlewares...)
	}
	registerAuthOnlyRoutes(authOnly, cfg.Controllers)

	authorized := api.Group("")
	if len(cfg.AuthzMiddlewares) > 0 {
		authorized.Use(cfg.AuthzMiddlewares...)
	}
	registerAuthorizedRoutes(authorized, cfg.Controllers, cfg.Querier, cfg.UploadMiddlewares)
}
