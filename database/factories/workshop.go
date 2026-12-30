package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var Workshop = factory.New(func(fake *factory.Faker) models.Workshop {
	desc := fake.Paragraph()
	return models.Workshop{
		Title:       fake.Sentence(),
		Description: &desc,
		Capacity:    20,
		Status:      models.WorkshopProposed,
	}
}).For("proposer", User)
