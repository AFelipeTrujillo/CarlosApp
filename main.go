package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"

	"carlosapp/infrastructure/auth"
	"carlosapp/infrastructure/db"
	httpserver "carlosapp/infrastructure/http"
	"carlosapp/infrastructure/markdown"
	"carlosapp/internal/config"
	"carlosapp/services"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		log.Fatal(err)
	}
}

func run(args []string) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	sqlDB, err := db.Open(cfg.DBPath)
	if err != nil {
		return err
	}
	defer sqlDB.Close()

	if err := db.ApplySchema(sqlDB); err != nil {
		return err
	}

	store, err := auth.NewCookieStore(cfg.SessionSecret)
	if err != nil {
		return err
	}
	userRepo := db.NewUserRepo(sqlDB)
	authService := services.NewAuthService(userRepo, store, auth.Hasher{})
	ctx := context.Background()

	if err := authService.SeedUsers(ctx, cfg.SeedFamilyUsername, cfg.SeedFamilyPassword, cfg.SeedAdminUsername, cfg.SeedAdminPassword); err != nil {
		return err
	}

	if len(args) > 0 {
		switch args[0] {
		case "seed":
			fmt.Println("seed complete")
			return nil
		case "passwd":
			return changePassword(ctx, authService, userRepo, args[1:])
		}
	}

	postService := services.NewPostService(db.NewPostRepo(sqlDB))
	handlers, err := httpserver.NewHandlers(authService, postService, markdown.NewRenderer())
	if err != nil {
		return err
	}

	addr := ":" + cfg.Port
	log.Printf("listening on %s", addr)
	return http.ListenAndServe(addr, httpserver.NewServer(handlers, authService).Handler())
}

func changePassword(ctx context.Context, authService *services.AuthService, users *db.UserRepo, args []string) error {
	fs := flag.NewFlagSet("passwd", flag.ContinueOnError)
	username := fs.String("username", "", "username whose password will change")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *username == "" {
		return fmt.Errorf("passwd requires -username")
	}
	current := os.Getenv("CURRENT_PASSWORD")
	next := os.Getenv("NEW_PASSWORD")
	if current == "" || next == "" {
		return fmt.Errorf("CURRENT_PASSWORD and NEW_PASSWORD are required")
	}
	user, err := users.GetByUsername(ctx, *username)
	if err != nil {
		return err
	}
	if err := authService.ChangePassword(ctx, user.ID, current, next); err != nil {
		return err
	}
	fmt.Printf("password updated for %s\n", *username)
	return nil
}
