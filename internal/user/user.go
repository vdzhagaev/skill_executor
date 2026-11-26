package user

import (
	"errors"
	"fmt"
	"net/mail"
	"strings"
	"time"

	"github.com/google/uuid"
)

var (
	ErrInvalidEmail    = errors.New("invalid email")
	ErrNoIdentity      = errors.New("user must have a telegram id or email")
	ErrEmptyTelegramID = errors.New("telegram id can not be empty")
)

type User struct {
	id         uuid.UUID
	telegramID *int64
	email      *Email
	createdAt  time.Time
}

type Email struct {
	value string
}

func NewEmail(value string) (Email, error) {
	trimmed := strings.TrimSpace(value)
	email, err := mail.ParseAddress(trimmed)
	if err != nil {
		return Email{}, fmt.Errorf("%w: %q", ErrInvalidEmail, trimmed)
	}
	return Email{value: strings.ToLower(email.Address)}, nil
}

func (e Email) Value() string {
	return e.value
}

func New(telegramID *int64, email *string) (*User, error) {
	if telegramID == nil && email == nil {
		return nil, ErrNoIdentity
	}
	if telegramID != nil && *telegramID == 0 {
		return nil, ErrEmptyTelegramID
	}
	id, err := uuid.NewV7()
	if err != nil {
		return nil, err
	}
	u := User{
		id:         id,
		telegramID: telegramID,
		createdAt:  time.Now(),
	}
	if email != nil {
		e, err := NewEmail(*email)
		if err != nil {
			return nil, err
		}
		u.email = &e
	}
	return &u, nil
}

func (u *User) ID() uuid.UUID {
	return u.id
}

func (u *User) TgID() (int64, bool) {
	if u.telegramID == nil {
		return 0, false
	}
	return *u.telegramID, true
}

func (u *User) Email() (string, bool) {
	if u.email == nil {
		return "", false
	}
	return u.email.value, true
}

func (u *User) CreatedAt() time.Time {
	return u.createdAt
}

func Reconstruct(id uuid.UUID, telegramID *int64, email *string, createdAt time.Time) User {
	var emailvo *Email
	if email != nil {
		e, _ := NewEmail(*email)
		emailvo = &e
	}
	return User{
		id, telegramID, emailvo, createdAt,
	}
}
