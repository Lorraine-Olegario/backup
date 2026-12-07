package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"

	"app/drive"
)

type Services struct {
	Drive *drive.Client
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{
		Drive: drive.NewClient(env.String("GOOGLE_CLIENT_ID", ""), env.String("GOOGLE_CLIENT_SECRET", "")),
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
