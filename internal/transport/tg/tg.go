package tg

import (
	"context"

	"skill_executor/internal/skillkit"
	"skill_executor/internal/user"

	"github.com/go-telegram/bot"
	"github.com/google/uuid"
)

type UserEnsurer interface {
	EnsureUserFromTG(ctx context.Context, telegramID int64) (user.User, error)
}

type Executor interface {
	Skill(name string) (skillkit.Skill, bool)
	Execute(ctx context.Context, userID uuid.UUID, skillName string, cmdName string, args map[string]string) (skillkit.Response, error)
}

type Bot struct {
	bot         *bot.Bot
	userEnsurer UserEnsurer
	executor    Executor
}

func New(
	token string,
	executor Executor,
	userEnsurer UserEnsurer,
) (*Bot, error) {
	b, err := bot.New(token)
	if err != nil {
		return nil, err
	}
	return &Bot{bot: b, userEnsurer: userEnsurer, executor: executor}, nil
}

func (b *Bot) Start(ctx context.Context) {
	b.bot.Start(ctx)
}
