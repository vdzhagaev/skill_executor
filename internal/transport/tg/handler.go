package tg

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"skill_executor/internal/skillkit"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
	"github.com/google/uuid"
)

type StateStore interface {
	Get(userID uuid.UUID) State
	Set(userID uuid.UUID, state State) error
	Clear(userID uuid.UUID) error
}

func setupBotHandler(executor Executor, userSvc UserEnsurer) bot.HandlerFunc {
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

func reply(ctx context.Context, b *bot.Bot, chatID int64, text string) {
	if _, err := b.SendMessage(ctx, &bot.SendMessageParams{ChatID: chatID, Text: text}); err != nil {
		println(fmt.Sprintf("send message failed (chat %d): %v", chatID, err))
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

func NewMessageHandler(executor Executor, userEnsurer UserEnsurer) bot.HandlerFunc {
}
