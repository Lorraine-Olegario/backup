package backupsources

import (
	"context"
	"os"
	"path/filepath"

	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type NewSource struct {
	Path string `json:"path"`
}

func (f *NewSource) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Path, rule.Required, rule.Max(1024), rule.Func(existingPath)),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[NewSource]()
	if err != nil {
		return web.Fail(err)
	}

	path := filepath.Clean(form.Path)
	exists, err := model.Query[models.BackupSource]().WhereEq("path", path).Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if exists {
		return web.Invalid("path", "Esse caminho já está na lista.")
	}

	if err := model.Create(r, &models.BackupSource{Path: path}); err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/")
}

func Destroy(r *web.Request) *web.Response {
	source, err := model.FromRoute[models.BackupSource](r, "source")
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &source); err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/")
}

func existingPath(ctx context.Context, field validation.Field) error {
	path := field.String()
	if !filepath.IsAbs(path) {
		return field.Fail("Use um caminho absoluto, como /home/usuario/Documentos.")
	}
	if _, err := os.Stat(path); err != nil {
		return field.Fail("Esse caminho não existe ou não está acessível no container.")
	}

	return nil
}
