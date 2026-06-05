package wire

import (
	"context"
	"net/http"

	"cloudpsi-backend/configs"
	"cloudpsi-backend/internal/bootstrap"
	loggerinfra "cloudpsi-backend/internal/infrastructure/support/logger"
	"cloudpsi-backend/internal/infrastructure/support/security"
	"cloudpsi-backend/internal/interface/restful/livesync"
	authUC "cloudpsi-backend/internal/usecase/auth"
	"github.com/jackc/pgx/v5/pgxpool"
	"gorm.io/gorm"
)

type applicationDeps struct {
	loadConfig          func() *configs.Config
	provideDB           func(*configs.Config) (*gorm.DB, error)
	provideLogger       func() (loggerinfra.Contract, error)
	providePostgresPool func(context.Context, *configs.Config) (*pgxpool.Pool, error)
	provideJWTService   func(*configs.Config) *security.JWTService
	provideOIDCManager  func(context.Context, *configs.Config) (*authUC.Manager, error)
	provideRepositories func(*gorm.DB, *pgxpool.Pool) Repos
	provideUsecases     func(*configs.Config, *gorm.DB, Repos, *security.JWTService) usecaseSet
	provideLiveSyncBus  func() livesync.Bus
	seedSupplyChainData func(*gorm.DB) error
	provideHTTPServer   func(*http.Server, *configs.Config, usecaseSet, *security.JWTService, *authUC.Manager, *gorm.DB, Repos, livesync.Bus) *http.Server
}

func defaultApplicationDeps() applicationDeps {
	return applicationDeps{
		loadConfig:          configs.Load,
		provideDB:           ProvideDB,
		provideLogger:       ProvideLogger,
		providePostgresPool: ProvidePostgresPool,
		provideJWTService:   ProvideJWTService,
		provideOIDCManager:  ProvideOIDCManager,
		provideRepositories: ProvideRepositoriesWithPostgres,
		provideUsecases:     provideUsecases,
		provideLiveSyncBus:  ProvideLiveSyncBus,
		seedSupplyChainData: bootstrap.SeedSupplyChainData,
		provideHTTPServer:   provideHTTPServer,
	}
}
