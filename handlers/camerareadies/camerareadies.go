package camerareadies

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type CameraReadyForm struct {
	PDF *web.Upload `json:"pdf"`
}

func (f *CameraReadyForm) Rules(r *web.Request) (validation.Rules, error) {
	maxPDFMB, err := maxPDFMB(r)
	if err != nil {
		return validation.Rules{}, err
	}
	return validation.For(f,
		rule.Field(&f.PDF,
			rule.Required,
			rule.Mimes("pdf"),
			rule.Max(maxPDFMB*1024),
		),
	), nil
}

func Create(r *web.Request) *web.Response {
	paper, err := model.FromRoute[models.Paper](r, "paper")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.UploadCameraReady(&paper)); err != nil {
		return web.Fail(err)
	}

	return inertia.Render("CameraReadies/Create", inertia.Props{
		"user":  models.CurrentUser(r),
		"paper": paper,
	})
}

func Store(r *web.Request) *web.Response {
	paper, err := model.FromRoute[models.Paper](r, "paper")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.UploadCameraReady(&paper)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[CameraReadyForm]()
	if err != nil {
		return web.Fail(err)
	}

	filePath, err := form.PDF.Store(r, storage.From(r), "papers")
	if err != nil {
		return web.Fail(err)
	}

	if !models.CanTransition(paper.Status, models.StatusCameraReady) {
		var errs validation.Errors
		errs.Add("paper", "This paper is not open for a camera-ready upload.")
		return web.InvalidErrors(errs)
	}

	actor := models.CurrentUser(r)

	err = db.Transaction(r, func(ctx context.Context) error {
		paper.CameraReadyPath = &filePath
		if err := model.Save(ctx, &paper); err != nil {
			return err
		}
		return models.Transition(ctx, &paper, models.StatusCameraReady, actor, nil)
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Camera-ready PDF uploaded. The paper is ready for the conference program.")

	return web.RedirectRoute("papers.show", "paper", paper.ID)
}

func maxPDFMB(r *web.Request) (int64, error) {
	max := int64(10)
	settings, err := model.Query[models.Settings]().First(r)
	if err != nil {
		if db.IsNotFound(err) {
			return max, nil
		}
		return 0, err
	}
	return settings.MaxPDFMB, nil
}
