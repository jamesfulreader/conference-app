package seeders

import (
	"context"

	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/storage"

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

	authors, err := factories.User.CreateMany(ctx, 6, func(user *models.User) {
		user.Role = models.Author
		user.Password = password
	})
	if err != nil {
		return err
	}

	return seedPapers(ctx, authors, tracks)
}

func seedPapers(ctx context.Context, authors []models.User, tracks []models.Track) error {
	titles := []string{
		"Cooling Strategies for Green Data Centres",
		"Carbon-Aware Workload Scheduling",
		"Measuring the Energy Cost of Microservices",
		"Refactoring Legacy Systems for Sustainability",
		"Green Software Patterns in Practice",
		"Smart Grids and Campus Energy Data",
		"Sustainable Mobility Dashboards for Cities",
		"Teaching Green IS in the Undergraduate Curriculum",
		"A Case Study of Server Virtualisation Savings",
		"Lifecycle Assessment of Conference Travel",
	}
	keywords := []string{
		"datacentres, cooling",
		"carbon, scheduling",
		"energy, microservices",
		"refactoring, legacy",
		"patterns, sustainability",
		"smart grids, energy",
		"mobility, dashboards",
		"is education, curriculum",
		"virtualisation, savings",
		"lifecycle, travel",
	}

	for i, title := range titles {
		author := authors[i%len(authors)]
		track := tracks[i%len(tracks)]

		paper, err := factories.Paper.For("user", author).For("track", track).Create(ctx, func(p *models.Paper) {
			p.Title = title
			p.Keywords = &keywords[i]
			if i == len(titles)-1 {
				p.Status = models.StatusWithdrawn
			}
		})
		if err != nil {
			return err
		}

		if err := storage.Put(ctx, paper.FilePath, []byte("%PDF-1.4\n1 0 obj<</Type/Catalog/Pages 2 0 R>>endobj\ntrailer<</Root 1 0 R>>\n%%EOF\n")); err != nil {
			return err
		}

		coauthors := i % 3
		for j := 0; j <= coauthors; j++ {
			_, err := factories.PaperAuthor.For("paper", paper).Create(ctx, func(a *models.PaperAuthor) {
				a.Position = int64(j + 1)
				a.IsCorresponding = j == 0
				if j == 0 {
					a.Name = author.Name
					a.Email = author.Email
					a.Affiliation = author.Affiliation
				}
			})
			if err != nil {
				return err
			}
		}
	}

	return nil
}
