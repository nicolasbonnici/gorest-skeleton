# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Repository Overview

This is the **gorest-skeleton** plugin, a comprehensive template/boilerplate for creating new GoREST plugins. It demonstrates all common patterns, structures, and best practices used across the GoREST plugin ecosystem.

**Purpose**: Clone this repository as a starting point when creating new plugins. It includes complete CRUD operations, database integration, configuration management, testing, and CI/CD.

## Build & Test Commands

```bash
# Install development tools and git hooks (run this first)
make install

# Run all checks (lint, test, build)
make all

# Run tests with race detector
make test

# Run tests with HTML coverage report
make test-coverage

# Run linter
make lint

# Auto-fix linting issues
make lint-fix

# Run all Go Report Card quality checks
make audit

# Build verification
make build

# Clean build artifacts and caches
make clean
```

### Running Specific Tests

```bash
# Run tests for a specific file
go test -v -race ./handler_test.go

# Run a single test function
go test -v -race -run TestHandler_Create

# Run integration tests (when available)
go test -v -race -tags=integration ./...
```

## Architecture & Plugin System

This is the reference layout for every GoREST plugin from v0.8:

```
plugin.go          # SkeletonPlugin: Name, Initialize, Manifest, SetupEndpoints, interface assertions
config.go          # Config with json tags, SetDefaults, Validate, chains()
resources.go       # processor wiring and route mounting
hooks.go           # create/update/delete/read hooks
models.go dtos.go converters.go
migrations/        # Go migration source (migrations.GetMigrations)
*_test.go
```

### Contract

`plugin.Plugin` is only `Name()` + `Initialize()`. The skeleton also implements
`EndpointSetup`, `ManifestProvider` and `MigrationProvider`, each asserted in
`plugin.go` so a signature drift fails the build:

```go
var _ plugin.EndpointSetup = (*SkeletonPlugin)(nil)
```

It implements no `Handler()`: `plugin.Middleware` is optional and only for
plugins with a real global handler. A plugin holding buffers or goroutines
implements `plugin.Closer`.

### Configuration

`Initialize` calls `plugin.DecodeConfig[Config](raw)`, which runs
`SetDefaults`, decodes the plugin's YAML block and the host-injected keys
(`pagination_limit`, `max_pagination_limit`, ...) through `json` tags, fails on
a value of the wrong type, and runs `Validate`. The returned `plugin.Env`
carries `DB`, `AppConfig`, `Deps`, `Version` and `AuthMiddleware()`.

### Routes and RBAC

Reads mount behind `rbac.ReadChain`, mutations behind `rbac.WriteChain`, both
through `router.Mount`. The manifest lists the write routes. The core loader
reports any write route without a guard, and refuses to boot from v0.8.0;
`TestWriteRoutesAreGuarded` runs the loader in strict mode to prove it.

| Method | Path | Chain |
|--------|------|-------|
| GET | `/api/skeleton`, `/api/skeleton/:id` | read |
| POST | `/api/skeleton` | write |
| PUT, DELETE | `/api/skeleton/:id` | write |

### Migrations

`migrations/migrations.go` builds a `migrations.MigrationSource` with one
`migrations.DialectSQL` per step (PostgreSQL, MySQL, SQLite). Versions are
`YYYYMMDDHHMMSSmmm`; never edit an applied migration, add a new one.

## Important Patterns

- **Errors**: return `fiber.NewError(fiber.StatusBadRequest, "fixed message")`
  or `response.SendError`. Never put `err.Error()` in a response: a driver
  message names the table and column. `SendError` replaces any 5xx message
  with the status text.
- **SQL**: never raw SQL; build with `query.New(db.Dialect())`.
- **Tests**: use `databasetest.Fake` for a database value, and `-race` (the
  Makefile already does).
- **Logging**: `logger.Log.Info("msg", "key", value)`.

## Customizing This Template

When creating a new plugin from this skeleton:

1. **Clone and rename**: `cp -r gorest-skeleton gorest-yourplugin`
2. **Global find/replace**: `skeleton` → `yourplugin`, `Skeleton` → `YourPlugin`
3. **Update go.mod**: Module name, dependencies
4. **Customize models**: Update `models.go` and `dtos.go` for your domain
5. **Update migrations**: Create appropriate database schema
6. **Modify handlers**: Add plugin-specific business logic
7. **Update docs**: README.md, CLAUDE.md, configuration examples
8. **Test thoroughly**: Add tests for all custom logic

## Pre-commit Hooks

Git pre-commit hooks are installed via:
```bash
make install
# or manually:
./.githooks/install.sh
```

The hook runs `make lint && make test` before each commit to ensure code quality.

**Skip hooks** (use sparingly): `git commit --no-verify`

## Related Files

- **Main GoREST framework**: `/home/nicolas/Projects/go/gorest/`
- **Other plugins**: `/home/nicolas/Projects/go/gorest-*/`
- **Plugin docs**: See `/home/nicolas/Projects/go/gorest/PLUGINS.md`

## Common Issues

### "Database not initialized" warnings

The plugin can run without a database for testing middleware-only features. If you see this warning but need database features, ensure `gorest.yaml` includes database configuration.

### Migration conflicts

If migrations fail, check:
1. Database connection is valid
2. Migration version doesn't conflict with existing versions
3. SQL syntax is compatible with target database (PostgreSQL/MySQL/SQLite)
