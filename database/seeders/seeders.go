package seeders

import (
	"context"

	"go.laravel.com/hash"
	"go.laravel.com/model"

	laravel "go.laravel.com"

	"app/database/factories"
	"app/models"
)

var All = []laravel.Seeder{
	{Name: "database", Run: database, WithoutEvents: true},
}

func database(ctx context.Context) error {
	password, err := hash.Make(ctx, "password")
	if err != nil {
		return err
	}

	chair := models.User{
		Name:     "Alice Chair",
		Email:    "chair@ccis.test",
		Password: password,
		Role:     models.Chair,
	}
	if err := model.Create(ctx, &chair); err != nil {
		return err
	}

	editors := []models.User{
		{Name: "Bob Editor", Email: "editor1@ccis.test", Password: password, Role: models.Editor},
		{Name: "Carol Editor", Email: "editor2@ccis.test", Password: password, Role: models.Editor},
	}
	if err := model.CreateMany(ctx, editors); err != nil {
		return err
	}

	trackNames := []string{
		"Green Data Centres",
		"Sustainable Software",
		"Smart Cities",
		"IS Education",
	}
	tracks := make([]models.Track, len(trackNames))
	for i, name := range trackNames {
		tracks[i] = models.Track{Name: name}
	}
	if err := model.CreateMany(ctx, tracks); err != nil {
		return err
	}

	settings := models.Settings{}
	if err := model.Create(ctx, &settings); err != nil {
		return err
	}

	if _, err := factories.User.CreateMany(ctx, 8, func(user *models.User) {
		user.Role = models.Reviewer
		user.Password = password
	}); err != nil {
		return err
	}

	if _, err := factories.User.CreateMany(ctx, 6, func(user *models.User) {
		user.Role = models.Author
		user.Password = password
	}); err != nil {
		return err
	}

	return nil
}
