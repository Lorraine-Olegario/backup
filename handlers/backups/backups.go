package backups

import (
	"database/sql"
	"errors"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/queue"
	"go.laravel.com/web"

	"app/jobs"
	"app/models"
)

func Index(r *web.Request) *web.Response {
	sources, err := model.Query[models.BackupSource]().OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	backups, err := model.Query[models.Backup]().Latest("id").Limit(20).Get(r)
	if err != nil {
		return web.Fail(err)
	}

	var email *string
	account, err := model.Query[models.DriveAccount]().Latest("id").First(r)
	switch {
	case err == nil:
		email = &account.Email
	case !errors.Is(err, sql.ErrNoRows):
		return web.Fail(err)
	}

	return inertia.Render("Backups/Index", inertia.Props{
		"sources":    sources,
		"backups":    backups,
		"driveEmail": email,
	})
}

func Store(r *web.Request) *web.Response {
	backup := models.Backup{Status: models.BackupPending}
	if err := model.Create(r, &backup); err != nil {
		return web.Fail(err)
	}

	if _, err := queue.Dispatch(r, jobs.RunBackup{Backup: backup}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Backup iniciado.")

	return web.Redirect("/")
}
