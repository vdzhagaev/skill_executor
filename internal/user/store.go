package user

import "context"

type UserStore interface {
	EnsureUser(ctx context.Context, user User) (User, error)
}
