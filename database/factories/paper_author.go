package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var PaperAuthor = factory.New(func(fake *factory.Faker) models.PaperAuthor {
	affiliation := fake.Company()
	return models.PaperAuthor{
		Name:        fake.Name(),
		Email:       fake.Unique().Email(),
		Affiliation: &affiliation,
		Position:    1,
	}
}).For("paper", Paper)

func Corresponding(_ *factory.Faker, author *models.PaperAuthor) {
	author.IsCorresponding = true
}
