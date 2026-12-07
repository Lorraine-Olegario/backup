package driveaccount

import (
	"errors"
	"net/url"

	"go.laravel.com/auth/social"
	"go.laravel.com/crypt"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/drive"
	"app/models"
)

// Redirect asks for offline access with a forced consent screen, so Google always returns a refresh token...
func Redirect(r *web.Request) *web.Response {
	return social.RedirectWith(r, social.Google, social.Options{
		Scopes: []string{drive.Scope},
		Params: url.Values{"access_type": {"offline"}, "prompt": {"consent"}},
	})
}

func Callback(r *web.Request) *web.Response {
	profile, err := social.User(r, social.Google)
	if errors.Is(err, social.ErrDenied) {
		inertia.Flash(r, "toast", "Conexão com o Google Drive cancelada.")
		return web.Redirect("/")
	}
	if err != nil {
		return web.Fail(err)
	}

	if _, err := model.Query[models.DriveAccount]().Delete(r); err != nil {
		return web.Fail(err)
	}

	account := models.DriveAccount{Email: profile.Email, Token: new(crypt.NewEncrypted(profile.Token))}
	if err := model.Create(r, &account); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Google Drive conectado.")

	return web.Redirect("/")
}

func Destroy(r *web.Request) *web.Response {
	if _, err := model.Query[models.DriveAccount]().Delete(r); err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/")
}
