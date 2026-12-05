package skeleton

import (
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/nicolasbonnici/gorest/databasetest"
	gorestplugin "github.com/nicolasbonnici/gorest/plugin"
	"github.com/nicolasbonnici/gorest/pluginloader"
)

func TestNewPlugin(t *testing.T) {
	plugin := NewPlugin()

	if plugin == nil {
		t.Fatal("NewPlugin returned nil")
	}

	skeletonPlugin, ok := plugin.(*SkeletonPlugin)
	if !ok {
		t.Fatal("NewPlugin did not return *SkeletonPlugin")
	}

	if skeletonPlugin.Name() != "skeleton" {
		t.Errorf("Expected plugin name 'skeleton', got '%s'", skeletonPlugin.Name())
	}
}

func TestPluginInitialize(t *testing.T) {
	plugin := NewPlugin().(*SkeletonPlugin)

	config := map[string]interface{}{
		"enabled":   true,
		"max_items": 50,
	}

	err := plugin.Initialize(config)
	if err != nil {
		t.Fatalf("Initialize failed: %v", err)
	}

	if !plugin.config.Enabled {
		t.Error("Expected Enabled to be true")
	}

	if plugin.config.MaxItems != 50 {
		t.Errorf("Expected MaxItems to be 50, got %d", plugin.config.MaxItems)
	}
}

func TestPluginInitializeWithDefaults(t *testing.T) {
	plugin := NewPlugin().(*SkeletonPlugin)

	config := map[string]interface{}{}

	err := plugin.Initialize(config)
	if err != nil {
		t.Fatalf("Initialize failed: %v", err)
	}

	if !plugin.config.Enabled {
		t.Error("Expected default Enabled to be true")
	}

	if plugin.config.MaxItems != 100 {
		t.Errorf("Expected default MaxItems to be 100, got %d", plugin.config.MaxItems)
	}
}

func TestPluginInitializeWithInvalidConfig(t *testing.T) {
	plugin := NewPlugin().(*SkeletonPlugin)

	config := map[string]interface{}{
		"max_items": 2000,
	}

	err := plugin.Initialize(config)
	if err == nil {
		t.Fatal("Expected error for invalid max_items, got nil")
	}
}

func TestPluginInitializeRejectsWrongTypes(t *testing.T) {
	p := NewPlugin().(*SkeletonPlugin)

	if err := p.Initialize(map[string]any{"max_items": "fifty"}); err == nil {
		t.Fatal("a string max_items must be rejected, not silently defaulted")
	}
}

func TestPluginInitializeWithDatabase(t *testing.T) {
	p := NewPlugin().(*SkeletonPlugin)

	if err := p.Initialize(map[string]any{"database": &databasetest.Fake{}}); err != nil {
		t.Fatalf("Initialize with database failed: %v", err)
	}
	if p.db == nil {
		t.Error("Expected database to be set")
	}
}

// The loader refuses unguarded write routes from v0.8.0; mounting through it
// in strict mode proves every mutation carries an RBAC guard.
func TestWriteRoutesAreGuarded(t *testing.T) {
	prev := pluginloader.StrictWriteGuards
	pluginloader.StrictWriteGuards = true
	t.Cleanup(func() { pluginloader.StrictWriteGuards = prev })

	p := NewPlugin().(*SkeletonPlugin)
	if err := p.Initialize(map[string]any{"database": &databasetest.Fake{}}); err != nil {
		t.Fatal(err)
	}
	registry := gorestplugin.NewPluginRegistry()
	registry.Register(p)
	app := fiber.New()

	if err := pluginloader.SetupPluginEndpoints(registry, app, app.Group("/v1")); err != nil {
		t.Fatal(err)
	}

	resp, err := app.Test(httptest.NewRequest(fiber.MethodPost, "/v1"+itemsPath, nil))
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != fiber.StatusUnauthorized {
		t.Errorf("anonymous POST = %d, want 401", resp.StatusCode)
	}
}

func TestManifest(t *testing.T) {
	m := NewPlugin().(*SkeletonPlugin).Manifest()
	if err := m.CheckCompatibility("v0.8.0"); err != nil {
		t.Error(err)
	}
	if err := m.CheckCompatibility("v0.7.5"); err == nil {
		t.Error("v0.7 core must be refused")
	}
}
