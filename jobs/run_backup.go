package jobs

import (
	"context"
	"time"

	"go.laravel.com/queue"

	"app/actions"
	"app/models"
)

type RunBackup struct {
	Backup models.Backup `queue:"model"`
}

func (RunBackup) JobOptions() queue.Options {
	return queue.Options{Timeout: 6 * time.Hour}
}

func (j RunBackup) Handle(ctx context.Context) error {
	return actions.RunBackup(ctx, &j.Backup)
}

func (j RunBackup) Failed(ctx context.Context, err error) error {
	return actions.FailBackup(ctx, j.Backup.ID, err)
}
