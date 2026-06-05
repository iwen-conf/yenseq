package router

import (
	"net/http"

	authdomain "cloudpsi-backend/internal/domain/auth"
	"cloudpsi-backend/internal/domain/repositories"
	"cloudpsi-backend/internal/infrastructure/support/security"
	"cloudpsi-backend/internal/interface/restful/controllers"
	"cloudpsi-backend/internal/interface/restful/middlewares"
	"cloudpsi-backend/internal/interface/restful/router/routes"
	"github.com/gin-gonic/gin"
)

type Manager struct {
	server         *http.Server
	ctrl           *controllers.Controllers
	jwtService     *security.JWTService
	userRepo       repositories.User
	querier        repositories.Querier
	scopeResolver  authdomain.ScopeResolver
	authz          authdomain.Contract
	uploadMaxBytes int64
}

func NewManager(server *http.Server, ctrl *controllers.Controllers, jwtService *security.JWTService, userRepo repositories.User, querier repositories.Querier, scopeResolver authdomain.ScopeResolver, authz authdomain.Contract, uploadMaxBytes int64) *Manager {
	if server == nil {
		server = &http.Server{}
	}
	return &Manager{
		server:         server,
		ctrl:           ctrl,
		jwtService:     jwtService,
		userRepo:       userRepo,
		querier:        querier,
		scopeResolver:  scopeResolver,
		authz:          authz,
		uploadMaxBytes: uploadMaxBytes,
	}
}

func (rm *Manager) Setup() *http.Server {
	gin.SetMode(gin.ReleaseMode)
	engine := gin.New()
	engine.RedirectTrailingSlash = false
	engine.Use(gin.Recovery())
	engine.Use(middlewares.CORS())
	engine.Use(middlewares.RequestID())

	authOnlyMiddlewares, authzMiddlewares := rm.buildSeparateAuthMiddlewares()
	routes.RegisterAll(&routes.Config{
		Engine:              engine,
		Prefixes:            []string{"/v1", "/api/v1"},
		Controllers:         rm.ctrl,
		PublicMiddlewares:   []gin.HandlerFunc{middlewares.OptionalAuth(rm.authContext())},
		AuthOnlyMiddlewares: authOnlyMiddlewares,
		AuthzMiddlewares:    authzMiddlewares,
		UploadMiddlewares:   []gin.HandlerFunc{middlewares.UploadBodyLimit(rm.uploadMaxBytes)},
		Querier:             rm.querier,
	})

	engine.GET("/health", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"status": "ok"}) })
	engine.GET("/ping", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"message": "pong"}) })

	rm.server.Handler = engine
	return rm.server
}

func (rm *Manager) buildSeparateAuthMiddlewares() ([]gin.HandlerFunc, []gin.HandlerFunc) {
	authOnly := []gin.HandlerFunc{
		middlewares.Auth(rm.authContext()),
		middlewares.LoadCurrentUser(rm.userRepo),
	}
	authorized := append([]gin.HandlerFunc{}, authOnly...)
	authorized = append(authorized,
		middlewares.AuthorizationContext(rm.authz),
		middlewares.ScopeMiddleware(rm.scopeResolver),
	)
	return authOnly, authorized
}

func (rm *Manager) authContext() middlewares.AuthContext {
	return middlewares.AuthContext{
		JWTService: rm.jwtService,
	}
}
