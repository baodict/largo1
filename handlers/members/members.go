package members

import (
	"app/models"
	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
	"net/http"
)

func Dashboard(r *web.Request) *web.Response { return web.View("dashboard", models.CurrentUser(r)) }
func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageMembers()); err != nil {
		return web.Fail(err)
	}
	users, err := model.Query[models.User]().OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	return web.View("members", users)
}
func Edit(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageMembers()); err != nil {
		return web.Fail(err)
	}
	u, err := model.FromRoute[models.User](r, "user")
	if err != nil {
		return web.Fail(err)
	}
	return web.View("member-edit", u)
}
func Update(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageMembers()); err != nil {
		return web.Fail(err)
	}
	u, err := model.FromRoute[models.User](r, "user")
	if err != nil {
		return web.Fail(err)
	}
	var f struct {
		Name  string `json:"name"`
		Email string `json:"email" transform:"lowercase"`
		Role  string `json:"role"`
	}
	err = r.ValidateInto(&f, rule.Field(&f.Name, rule.Required, rule.Max(255)), rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255), model.Unique[models.User]().Ignore(u)), rule.Field(&f.Role, rule.Required, rule.In("member", "admin")))
	if err != nil {
		return web.Fail(err)
	}
	if u.ID == models.CurrentUser(r).ID && f.Role != "admin" {
		return web.Abort(http.StatusForbidden)
	}
	u.Name, u.Email, u.Role = f.Name, f.Email, f.Role
	if err = model.Save(r, &u); err != nil {
		return web.Fail(err)
	}
	return web.RedirectRoute("members.index")
}
func Destroy(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageMembers()); err != nil {
		return web.Fail(err)
	}
	u, err := model.FromRoute[models.User](r, "user")
	if err != nil {
		return web.Fail(err)
	}
	if u.ID == models.CurrentUser(r).ID {
		return web.Abort(http.StatusForbidden)
	}
	if err = model.Delete(r, &u); err != nil {
		return web.Fail(err)
	}
	return web.RedirectRoute("members.index")
}
