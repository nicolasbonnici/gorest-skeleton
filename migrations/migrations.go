package migrations

import (
	"context"

	"github.com/nicolasbonnici/gorest/database"
	"github.com/nicolasbonnici/gorest/migrations"
)

func GetMigrations() migrations.MigrationSource {
	builder := migrations.NewMigrationBuilder("gorest-skeleton")
	builder.Add("20261205000001000", "create_skeleton_items_table", upItems, downItems)
	return builder.Build()
}

func upItems(ctx context.Context, db database.Database) error {
	if err := migrations.SQL(ctx, db, migrations.DialectSQL{
		Postgres: `CREATE TABLE IF NOT EXISTS skeleton_items (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			name VARCHAR(255) NOT NULL,
			description TEXT,
			user_id UUID NOT NULL,
			active BOOLEAN DEFAULT true,
			created_at TIMESTAMP(0) WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP(0) WITH TIME ZONE
		)`,
		MySQL: `CREATE TABLE IF NOT EXISTS skeleton_items (
			id CHAR(36) PRIMARY KEY,
			name VARCHAR(255) NOT NULL,
			description TEXT,
			user_id CHAR(36) NOT NULL,
			active BOOLEAN DEFAULT true,
			created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP NULL
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci`,
		SQLite: `CREATE TABLE IF NOT EXISTS skeleton_items (
			id TEXT PRIMARY KEY,
			name TEXT NOT NULL,
			description TEXT,
			user_id TEXT NOT NULL,
			active INTEGER DEFAULT 1,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME
		)`,
	}); err != nil {
		return err
	}
	if err := migrations.CreateIndex(ctx, db, "idx_skeleton_items_user_id", "skeleton_items", "user_id"); err != nil {
		return err
	}
	return migrations.CreateIndex(ctx, db, "idx_skeleton_items_created_at", "skeleton_items", "created_at")
}

func downItems(ctx context.Context, db database.Database) error {
	return migrations.DropTableIfExists(ctx, db, "skeleton_items")
}
