package memory

import (
	"context"
	"errors"
	"sync"

	"skill_executor/internal/user"

	"github.com/google/uuid"
)

type UserStorage struct {
	mu       sync.RWMutex
	users    []user.User
	usersMap map[uuid.UUID]int
	userToTG map[int64]int
}

func NewUserStorage() *UserStorage {
	return &UserStorage{usersMap: make(map[uuid.UUID]int), userToTG: make(map[int64]int)}
}

func (s *UserStorage) EnsureUser(ctx context.Context, u user.User) (user.User, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var tgid int64
	if v, ok := u.TgID(); !ok {
		return user.User{}, errors.New("user must have telegram id for this method")
	} else {
		tgid = v
	}
	if i, ok := s.userToTG[tgid]; ok {
		return s.users[i], nil
	}
	i := len(s.users)
	s.users = append(s.users, u)
	s.usersMap[u.ID()] = i
	s.userToTG[tgid] = i
	return u, nil
}

var _ user.UserStore = (*UserStorage)(nil)
