package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var Settings = factory.New(func(_ *factory.Faker) models.Settings {
	return models.Settings{}
})
