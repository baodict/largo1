package seeders

import (
	"context"

	laravel "go.laravel.com"

)

var All = []laravel.Seeder{
	{Name: "database", Run: database, WithoutEvents: true},
}

func database(ctx context.Context) error {
	return nil
}
