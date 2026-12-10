package factories

import (
	"fmt"

	"go.laravel.com/factory"

	"app/models"
)

var Paper = factory.New(func(fake *factory.Faker) models.Paper {
	return models.Paper{
		Title:       fake.Sentence(),
		Abstract:    fake.Paragraph(),
		Keywords:    ptr(fake.Words(3)),
		FilePath:    fmt.Sprintf("papers/%s.pdf", fake.Slug()),
		Status:      models.StatusSubmitted,
		SubmittedAt: fake.Now(),
	}
}).For("user", User).For("track", Track)

func Withdrawn(_ *factory.Faker, paper *models.Paper) {
	paper.Status = models.StatusWithdrawn
}

func ptr(s string) *string {
	return &s
}
