package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var PaperStatusEvent = factory.New(func(fake *factory.Faker) models.PaperStatusEvent {
	return models.PaperStatusEvent{
		ToStatus: models.StatusSubmitted,
	}
}).For(Paper, "paper")
