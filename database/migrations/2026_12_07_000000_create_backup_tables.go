package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createBackupTables(ctx context.Context) error {
	err := schema.Create(ctx, "drive_accounts", func(table *schema.Blueprint) {
		table.ID()
		table.String("email")
		table.Text("token")
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "backup_sources", func(table *schema.Blueprint) {
		table.ID()
		table.Text("path")
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "backups", func(table *schema.Blueprint) {
		table.ID()
		table.String("status").Default("pending")
		table.String("file_name").Nullable()
		table.BigInteger("size").Nullable()
		table.String("drive_file_id").Nullable()
		table.Text("error").Nullable()
		table.Timestamp("finished_at").Nullable()
		table.Timestamps()
	})
}
