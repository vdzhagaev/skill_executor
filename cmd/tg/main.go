package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"skill_executor/internal/config"
	"skill_executor/internal/skillkit"
	"skill_executor/internal/skills/note"
	"skill_executor/internal/storage/postgres"
	"skill_executor/internal/transport/tg"
	"skill_executor/internal/user"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	// todo: setup config
	configPath := flag.String("config", "config/config.yaml", "Path to configuration file")

	flag.Parse()
	cfg, err := config.Load(*configPath)
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}
	// todo: setup logger

	pgstorage, err := postgres.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		return fmt.Errorf("error with init db: %w", err)
	}
	defer pgstorage.Close()

	err = postgres.DoMigrations(cfg.DatabaseURL)
	if err != nil {
		return fmt.Errorf("error with db migrations: %w", err)
	}

	notestore := postgres.NewNoteStorage(pgstorage.Pool())
	executor := skillkit.NewExecutor()
	noteskill := note.DefaultSkill(notestore)
	executor.Register(*noteskill)
	userstore := postgres.NewUserStorage(pgstorage.Pool())
	userSvc := user.NewUserService(userstore)

	tgBot, err := tg.New(cfg.BotToken, executor, userSvc)
	if err != nil {
		return err
	}

	tgBot.Start(ctx) // внутри — long-polling loop, крутится до отмены ctx
	return nil
}
