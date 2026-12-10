package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var Track = factory.New(func(fake *factory.Faker) models.Track {
	trackNames := []string{
		"Green Data Centres",
		"Sustainable Software",
		"Smart Cities",
		"IS Education",
	}
	return models.Track{
		Name: trackNames[fake.Number(0, 3)],
	}
})
