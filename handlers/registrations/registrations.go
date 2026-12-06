package registrations

import (
	"app/models"
	"go.laravel.com/auth"
	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

type SignUp struct {
	Name     string `json:"name"`
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
}

func (f *SignUp) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Name, rule.Required, rule.Max(255)), rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255), model.Unique[models.User]()), rule.Field(&f.Password, rule.Required, rule.Min(8), hash.Password, rule.Confirmed))
}
func Create(*web.Request) *web.Response { return web.View("register", nil) }
func Store(r *web.Request) *web.Response {
	f, err := r.Validate[SignUp]()
	if err != nil {
		return web.Fail(err)
	}
	p, err := hash.Make(r, f.Password)
	if err != nil {
		return web.Fail(err)
	}
	u := models.User{Name: f.Name, Email: f.Email, Password: p}
	if err = model.Create(r, &u); err != nil {
		return web.Fail(err)
	}
	if err = auth.Login(r, &u, false); err != nil {
		return web.Fail(err)
	}
	return web.RedirectRoute("dashboard")
}
