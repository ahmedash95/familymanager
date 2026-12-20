package auth

import (
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/rate"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type LoginForm struct {
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
	Remember bool   `json:"remember"`
}

func (f *LoginForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Password, rule.Required),
	)
}

type SetupForm struct {
	Name     string `json:"name"`
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
}

func (f *SetupForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(120)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255)),
		rule.Field(&f.Password, rule.Required, rule.Min(8), hash.Password),
	)
}

func Create(r *web.Request) *web.Response {
	count, err := model.Query[models.User]().Count(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Auth/Login", inertia.Props{
		"needsSetup": count == 0,
	})
}

func Store(r *web.Request) *web.Response {
	count, err := model.Query[models.User]().Count(r)
	if err != nil {
		return web.Fail(err)
	}

	if count == 0 {
		form, err := r.Validate[SetupForm]()
		if err != nil {
			return web.Fail(err)
		}

		hashed, err := hash.Make(r, form.Password)
		if err != nil {
			return web.Fail(err)
		}

		user := models.User{
			Name:     strings.TrimSpace(form.Name),
			Email:    strings.TrimSpace(form.Email),
			Password: hashed,
		}
		if err := model.Create(r, &user); err != nil {
			return web.Fail(err)
		}

		if err := auth.Login(r, &user, true); err != nil {
			return web.Fail(err)
		}

		inertia.Flash(r, "toast", "Household account created.")
		return web.RedirectRoute("dashboard")
	}

	form, err := r.Validate[LoginForm]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.AttemptThrottled(r, form.Email, form.Password, form.Remember, rate.PerMinute(10)); err != nil {
		return web.Fail(err)
	}

	return auth.RedirectIntendedRoute("dashboard")
}

func Destroy(r *web.Request) *web.Response {
	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}
	inertia.ClearHistory(r)
	return web.RedirectRoute("login")
}
