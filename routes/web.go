package routes

import (
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/members"
	"app/handlers/registrations"
	"app/handlers/sessions"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", func(r *web.Request) *web.Response { return web.View("home", nil) }).Name("home")
	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/register", registrations.Create).Name("register")
		route.Post("/register", registrations.Store).Middleware(middleware.ThrottlePerMinute(10).WithBucket("register"))
		route.Get("/login", sessions.Create).Name("login")
		route.Post("/login", sessions.Store).Middleware(middleware.ThrottlePerMinute(10).WithBucket("login"))
	})
	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Get("/dashboard", members.Dashboard).Name("dashboard")
		route.Post("/logout", sessions.Destroy).Name("logout")
		route.Get("/members", members.Index).Name("members.index")
		route.Get("/members/{user}/edit", members.Edit).Name("members.edit")
		route.Post("/members/{user}", members.Update).Name("members.update")
		route.Post("/members/{user}/delete", members.Destroy).Name("members.destroy")
	})
}
