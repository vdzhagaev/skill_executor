package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"skill_executor/internal/config"
	"skill_executor/internal/skillkit"
	"skill_executor/internal/skills/note"
	"skill_executor/internal/storage/postgres"
	"skill_executor/internal/user"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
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
	msgHandler := NewMessageHandler(executor, userSvc)

	b, err := bot.New(cfg.BotToken, bot.WithDefaultHandler(msgHandler))
	if err != nil {
		return err
	}

	b.Start(ctx) // внутри — long-polling loop, крутится до отмены ctx
	return nil
}

// reply отправляет сообщение и логирует сбой отправки (сеть, бот заблокирован и т.п.).
func reply(ctx context.Context, b *bot.Bot, chatID int64, text string) {
	if _, err := b.SendMessage(ctx, &bot.SendMessageParams{ChatID: chatID, Text: text}); err != nil {
		println(fmt.Sprintf("send message failed (chat %d): %v", chatID, err))
	}
}

func NewMessageHandler(executor *skillkit.Executor, userSvc *user.UserService) func(ctx context.Context, b *bot.Bot, update *models.Update) {
	return func(ctx context.Context, b *bot.Bot, update *models.Update) {
		if update.Message == nil { // апдейт может быть не сообщением (callback, edited, ...)
			return
		}
		if update.Message.From == nil {
			return
		}

		callerID := update.Message.From.ID

		u, err := userSvc.EnsureUserFromTG(ctx, callerID)
		if err != nil {
			println(fmt.Sprintf("system error: %v", err)) // залогировать
			reply(ctx, b, update.Message.Chat.ID, "Что-то пошло не так, попробуйте позже")
			return
		}

		println("[received]: ", update.Message.Text)

		args := strings.Split(strings.TrimSpace(update.Message.Text), "\n")

		println("[received args]: ", strings.Join(args, "; "))

		if !strings.HasPrefix(args[0], "/") {
			reply(ctx, b, update.Message.Chat.ID, "Такие запросы я пока не понимаю.\nПожалуйста используйте команды, которые начинаются со /")
			return
		}

		meta := strings.Fields(args[0])
		data := args[1:]

		if len(meta) < 2 {
			reply(ctx, b, update.Message.Chat.ID, "Команда не полная")
			return
		}
		println(fmt.Sprintf("meta: %s\ndata: %s", meta, data))

		skillName, cmdName := meta[0], meta[1]

		skillName = strings.TrimPrefix(skillName, "/")
		println("skillname: ", skillName)

		skill, ok := executor.Skill(skillName)

		if !ok {
			reply(ctx, b, update.Message.Chat.ID, "Я не знаю такого скила")
			return
		}

		cmd, ok := skill.Command(cmdName)

		if !ok {
			reply(ctx, b, update.Message.Chat.ID, "Я знаю скил, но такой команды не знаю")
			return
		}

		inputArgs := make(map[string]string, len(cmd.Arguments()))

		for i, argument := range cmd.Arguments() {
			if i < len(data) {
				inputArgs[argument.Name()] = data[i]
			}
		}

		res, err := executor.Execute(ctx, u.ID(), skillName, cmdName, inputArgs)
		if err != nil {
			var text string
			if errors.Is(err, skillkit.ErrValidation) {
				text = err.Error() // это косяк ввода юзера — показать
			} else {
				println(fmt.Sprintf("system error: %v", err))  // залогировать
				text = "Что-то пошло не так, попробуйте позже" // не светить детали
			}
			reply(ctx, b, update.Message.Chat.ID, text)
			return
		}

		var responseMessage string
		if notice := res.Notice(); notice != "" {
			responseMessage = notice
		}
		switch r := res.(type) {
		case skillkit.DetailResponse:
			msg := make([]string, 0, len(r.Fields))
			for _, field := range r.Fields {
				msg = append(msg, fmt.Sprintf("%s: %s", field.Label, field.Value))
			}
			responseMessage = appendResponseContent(responseMessage, strings.Join(msg, "\n"))
		case skillkit.TextResponse:
			responseMessage = appendResponseContent(responseMessage, r.Text)
		case skillkit.ItemsResponse:
			msg := make([]string, 0, len(r.Items)+1)
			for i, item := range r.Items {
				msg = append(msg, fmt.Sprintf("%d. %s", i+1, item.Label))
			}
			if len(r.Items) == 0 {
				msg = append(msg, "Заметок пока нет")
			}
			responseMessage = appendResponseContent(responseMessage, strings.Join(msg, "\n"))
		default:
			responseMessage = fmt.Sprintf("%v", r)
		}

		reply(ctx, b, update.Message.Chat.ID, responseMessage)
	}
}

func appendResponseContent(notice string, content string) string {
	if notice == "" {
		return content
	}
	if content == "" {
		return notice
	}
	return notice + "\n" + content
}
