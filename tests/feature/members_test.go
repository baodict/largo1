package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/factory"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestRegistrationAndLogin(t *testing.T) {
	c := tests.New(t)
	c.Post("/register", url.Values{"name": {"Nguyen"}, "email": {"test@example.com"}, "password": {"secret123"}, "password_confirmation": {"secret123"}}).AssertRedirect("/dashboard").AssertAuthenticated()
	c.AssertDatabaseHas("users", db.Values{"email": "test@example.com", "role": "member"})
	c.Post("/logout", nil).AssertRedirect("/")
	c.Post("/login", url.Values{"email": {"test@example.com"}, "password": {"secret123"}}).AssertRedirect("/dashboard").AssertAuthenticated()
}

func TestMemberManagementIsRestricted(t *testing.T) {
	c := tests.New(t)
	member := c.Create(factories.User)
	admin := c.Create(factories.User.State(func(_ *factory.Faker, user *models.User) { user.Role = "admin" }))
	c.Get("/members").AssertRedirect("/login")
	c.ActingAs(&member).Get("/members").AssertForbidden()
	c.ActingAs(&admin).Get("/members").AssertOK().AssertSee(member.Email)
	c.ActingAs(&admin).Get(fmt.Sprintf("/members/%d/edit", member.ID)).AssertOK()
	c.ActingAs(&admin).Post(fmt.Sprintf("/members/%d", member.ID), url.Values{"name": {"Tên mới"}, "email": {member.Email}, "role": {"member"}}).AssertRedirect("/members")
	c.AssertDatabaseHas("users", db.Values{"id": member.ID, "name": "Tên mới"})
	c.ActingAs(&admin).Post(fmt.Sprintf("/members/%d/delete", admin.ID), nil).AssertForbidden()
}
