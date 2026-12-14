package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var Review = factory.New(func(fake *factory.Faker) models.Review {
	return models.Review{
		Status: models.ReviewAssigned,
		DueAt:  fake.Now().AddDate(0, 0, 21),
	}
}).For("paper", Paper).For("reviewer", User)
