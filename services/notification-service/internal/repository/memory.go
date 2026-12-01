package repository

import (
	"context"
	"sync"
	"time"

	"github.com/Hello256World/oms/notification-service/internal/model"
)

type NotificationRepository interface {
	Create(ctx context.Context, eventType, message string) (model.Notification, error)
	List(ctx context.Context) ([]model.Notification, error)
}

type MemoryRepository struct {
	mu            sync.RWMutex
	notifications []model.Notification
	nextID        int
}

func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{nextID: 1}
}

func (r *MemoryRepository) Create(_ context.Context, eventType, message string) (model.Notification, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	n := model.Notification{
		ID:        r.nextID,
		Type:      eventType,
		Message:   message,
		CreatedAt: time.Now().UTC(),
	}
	r.nextID++
	r.notifications = append(r.notifications, n)
	return n, nil
}

func (r *MemoryRepository) List(_ context.Context) ([]model.Notification, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	out := make([]model.Notification, len(r.notifications))
	copy(out, r.notifications)
	return out, nil
}
