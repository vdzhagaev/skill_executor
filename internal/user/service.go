package user

import "context"

type UserService struct {
	store UserStore
}

func NewUserService(store UserStore) *UserService {
	return &UserService{store: store}
}

func (svc *UserService) EnsureUserFromTG(ctx context.Context, telegramID int64) (User, error) {
	u, err := New(&telegramID, nil)
	if err != nil {
		return User{}, err
	}
	user, err := svc.store.EnsureUser(ctx, *u)
	if err != nil {
		// resolve error?
		return User{}, err
	}
	return user, nil
}
