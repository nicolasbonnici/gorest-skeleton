package skeleton

import (
	"github.com/gofiber/fiber/v3"
	"github.com/nicolasbonnici/gorest-skeleton/migrations"
	"github.com/nicolasbonnici/gorest/database"
	"github.com/nicolasbonnici/gorest/logger"
	"github.com/nicolasbonnici/gorest/plugin"
)

const modulePath = "github.com/nicolasbonnici/gorest-skeleton"

type SkeletonPlugin struct {
	config Config
	db     database.Database
}

var (
	_ plugin.Plugin            = (*SkeletonPlugin)(nil)
	_ plugin.EndpointSetup     = (*SkeletonPlugin)(nil)
	_ plugin.ManifestProvider  = (*SkeletonPlugin)(nil)
	_ plugin.MigrationProvider = (*SkeletonPlugin)(nil)
)

func NewPlugin() plugin.Plugin {
	return &SkeletonPlugin{}
}

func (p *SkeletonPlugin) Name() string {
	return "skeleton"
}

func (p *SkeletonPlugin) Manifest() plugin.Manifest {
	return plugin.Manifest{
		Version: plugin.ModuleVersion(modulePath),
		GoREST:  ">=0.8.0 <0.9.0",
		WriteRoutes: []plugin.Route{
			{Method: fiber.MethodPost, Path: itemsPath},
			{Method: fiber.MethodPut, Path: itemsPath + "/:id"},
			{Method: fiber.MethodDelete, Path: itemsPath + "/:id"},
		},
	}
}

func (p *SkeletonPlugin) Initialize(raw map[string]any) error {
	cfg, env, err := plugin.DecodeConfig[Config](raw)
	if err != nil {
		return err
	}
	cfg.AuthMiddleware = env.AuthMiddleware()
	p.config, p.db = *cfg, env.DB

	if p.db == nil {
		logger.Log.Warn("Skeleton plugin initialized without database - endpoints will not be available")
	}
	return nil
}

func (p *SkeletonPlugin) SetupEndpoints(router fiber.Router) error {
	if p.db == nil {
		logger.Log.Warn("Skeleton plugin database not initialized, skipping endpoint registration")
		return nil
	}

	RegisterItemRoutes(router, p.db, &p.config)
	return nil
}

func (p *SkeletonPlugin) MigrationSource() any {
	return migrations.GetMigrations()
}

func (p *SkeletonPlugin) MigrationDependencies() []string {
	return nil
}

func (p *SkeletonPlugin) Config() *Config {
	return &p.config
}
