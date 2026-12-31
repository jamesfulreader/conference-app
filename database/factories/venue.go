package factories

import (
	"time"

	"go.laravel.com/factory"

	"app/models"
)

var Venue = factory.New(func(fake *factory.Faker) models.Venue {
	capacity := int64(50 + fake.Number(0, 5)*10)
	notes := "Projector and white-board."
	return models.Venue{
		Name:     fake.Sentence() + " Hall",
		Capacity: &capacity,
		Notes:    &notes,
	}
})

var ProgramSession = factory.New(func(fake *factory.Faker) models.ProgramSession {
	start := fake.Now().AddDate(0, 1, fake.Number(0, 4))
	end := start.Add(time.Hour)
	return models.ProgramSession{
		Title:    fake.Sentence(),
		StartsAt: start,
		EndsAt:   end,
	}
}).For(Track, "track")
