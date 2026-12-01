package repository

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/Hello256World/oms/order-service/internal/model"
)

var ErrNotFound = errors.New("not found")

type OrderRepository interface {
	Create(ctx context.Context, userID, productID, quantity int) (model.Order, error)
	List(ctx context.Context) ([]model.Order, error)
	GetByID(ctx context.Context, id int) (model.Order, error)
}

type MemoryRepository struct {
	mu     sync.RWMutex
	orders []model.Order
	nextID int
}

func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{nextID: 1}
}

func (r *MemoryRepository) Create(_ context.Context, userID, productID, quantity int) (model.Order, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	o := model.Order{
		ID:        r.nextID,
		UserID:    userID,
		ProductID: productID,
		Quantity:  quantity,
		Status:    model.StatusPending,
		CreatedAt: time.Now().UTC(),
	}
	r.nextID++
	r.orders = append(r.orders, o)
	return o, nil
}

func (r *MemoryRepository) List(_ context.Context) ([]model.Order, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	out := make([]model.Order, len(r.orders))
	copy(out, r.orders)
	return out, nil
}

func (r *MemoryRepository) GetByID(_ context.Context, id int) (model.Order, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	for _, o := range r.orders {
		if o.ID == id {
			return o, nil
		}
	}
	return model.Order{}, ErrNotFound
}