package commands

import (
	"context"
	"fmt"
	laravel "go.laravel.com"
	"go.laravel.com/console"
	"go.laravel.com/db"
	"strings"
)

type PromoteAdmin struct{}

func (*PromoteAdmin) Name() string        { return "members:promote" }
func (*PromoteAdmin) Description() string { return "Grant administrator access to an existing member" }
func (*PromoteAdmin) Arguments() []laravel.Argument {
	return []laravel.Argument{{Name: "email", Description: "Registered member email", Required: true}}
}
func (*PromoteAdmin) Run(ctx context.Context, c *console.Console) error {
	n, err := db.Table("users").Where("email", "=", strings.ToLower(c.Args[0])).Update(ctx, db.Values{"role": "admin"})
	if err != nil {
		return err
	}
	if n != 1 {
		return fmt.Errorf("member not found")
	}
	c.Successf("Administrator access granted.")
	return nil
}
