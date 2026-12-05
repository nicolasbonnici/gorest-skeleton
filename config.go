package skeleton

import (
	"errors"
	"fmt"

	"github.com/gofiber/fiber/v3"
	"github.com/nicolasbonnici/gorest/rbac"
)

type Config struct {
	Enabled            bool `json:"enabled"`
	MaxItems           int  `json:"max_items"`
	PaginationLimit    int  `json:"pagination_limit"`
	MaxPaginationLimit int  `json:"max_pagination_limit"`

	// Reads are public; every mutation requires one of WriteRoles or the
	// superuser role.
	WriteRoles    []string            `json:"write_roles"`
	SuperuserRole string              `json:"superuser_role"`
	RoleHierarchy map[string][]string `json:"role_hierarchy"`

	// AuthMiddleware comes from the host's auth config, not from YAML.
	AuthMiddleware fiber.Handler `json:"-"`
}

func DefaultConfig() Config {
	var c Config
	c.SetDefaults()
	return c
}

func (c *Config) SetDefaults() {
	c.Enabled = true
	c.MaxItems = 100
	c.PaginationLimit = 20
	c.MaxPaginationLimit = 100
	c.WriteRoles = []string{"writer"}
	c.SuperuserRole = "admin"
}

func (c *Config) Validate() error {
	if c.MaxItems < 1 {
		return errors.New("max_items must be greater than 0")
	}

	if c.MaxItems > 1000 {
		return fmt.Errorf("max_items cannot exceed 1000, got %d", c.MaxItems)
	}

	return nil
}

func (c *Config) chains() rbac.ChainConfig {
	return rbac.ChainConfig{
		AuthMiddleware: c.AuthMiddleware,
		RoleHierarchy:  c.RoleHierarchy,
		SuperuserRole:  c.SuperuserRole,
		WriteRoles:     c.WriteRoles,
	}
}
