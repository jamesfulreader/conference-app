package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var ReviewerTrack = factory.New(func(_ *factory.Faker) models.ReviewerTrack {
	return models.ReviewerTrack{}
}).For("user", User).For("track", Track)
