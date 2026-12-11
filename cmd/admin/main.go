package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/rizalarfiyan/golang-boilerplate/internal/app"
	auth "github.com/rizalarfiyan/golang-boilerplate/internal/modules/auth/usecase"
	user "github.com/rizalarfiyan/golang-boilerplate/internal/modules/user/usecase"
	"github.com/samber/do/v2"
	"golang.org/x/term"
)

func run() error {
	action := flag.String("action", "provision", "provision or prune-sessions")
	name := flag.String("name", "", "admin display name")
	email := flag.String("email", "", "admin email")
	flag.Parse()
	if *action != "provision" && *action != "prune-sessions" {
		return fmt.Errorf("unknown action")
	}
	a, err := app.Bootstrap()
	if err != nil {
		return err
	}
	defer a.Close()
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	if *action == "prune-sessions" {
		service := do.MustInvoke[*auth.Service](a.Injector)
		for {
			count, err := service.Prune(ctx, 1000)
			if err != nil {
				return err
			}
			if count < 1000 {
				return nil
			}
		}
	}
	fmt.Fprint(os.Stderr, "Password: ")
	password, err := term.ReadPassword(int(os.Stdin.Fd()))
	fmt.Fprintln(os.Stderr)
	if err != nil {
		return err
	}
	defer clear(password)
	_, err = do.MustInvoke[*user.Service](a.Injector).Create(ctx, user.CreateInput{Name: *name, Email: *email, Password: string(password)}, "admin")
	return err
}
func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "Admin operation failed")
		os.Exit(1)
	}
}
