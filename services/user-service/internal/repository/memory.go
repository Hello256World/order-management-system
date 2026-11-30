package repository

import (
	"context"
	"errors"
	"sync"

	"github.com/Hello256World/oms/user-service/internal/model"
)

var ErrNotFound = errors.New("not found")

type UserRepository interface {
	Create(c context.Context, name, email string) (model.User, error)
	List(ctx context.Context) ([]model.User, error)
	GetByID(ctx context.Context, id int) (model.User, error)
}

type MemoryRepository struct {
	mu     sync.RWMutex
	users  []model.User
	nextID int
}

func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{
		nextID: 1,
	}
}

func (r *MemoryRepository) Create(_ context.Context, name, email string) (model.User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	u := model.User{
		ID:    r.nextID,
		Name:  name,
		Email: email,
	}
	r.nextID++
	r.users = append(r.users, u)
	return u, nil
}

func (r *MemoryRepository) List(_ context.Context) ([]model.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	out := make([]model.User, len(r.users))
	copy(out, r.users)

	return out, nil
}

func (r *MemoryRepository) GetByID(_ context.Context, id int) (model.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	for _, u := range r.users {
		if u.ID == id {
			return u, nil
		}
	}

	return model.User{}, ErrNotFound
}
