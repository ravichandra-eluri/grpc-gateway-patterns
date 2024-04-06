package orders

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// Service is the business logic interface for OrderService.
type Service interface {
	CreateOrder(ctx context.Context, req *CreateOrderRequest) (*Order, error)
	GetOrder(ctx context.Context, req *GetOrderRequest) (*Order, error)
	ListOrders(ctx context.Context, req *ListOrdersRequest) (*ListOrdersResponse, error)
}

type inMemoryService struct {
	mu     sync.RWMutex
	orders map[string]*Order
}

// NewService returns an in-memory Service implementation.
func NewService() Service {
	return &inMemoryService{orders: make(map[string]*Order)}
}

func (s *inMemoryService) CreateOrder(_ context.Context, req *CreateOrderRequest) (*Order, error) {
	if req.CustomerID == "" {
		return nil, fmt.Errorf("customer_id is required")
	}
	if req.Amount <= 0 {
		return nil, fmt.Errorf("amount must be positive")
	}

	order := &Order{
		ID:         fmt.Sprintf("ord_%d", time.Now().UnixNano()),
		CustomerID: req.CustomerID,
		Amount:     req.Amount,
		Status:     StatusPending,
		CreatedAt:  time.Now().UTC(),
	}

	s.mu.Lock()
	s.orders[order.ID] = order
	s.mu.Unlock()

	return order, nil
}

func (s *inMemoryService) GetOrder(_ context.Context, req *GetOrderRequest) (*Order, error) {
	s.mu.RLock()
	order, ok := s.orders[req.OrderID]
	s.mu.RUnlock()

	if !ok {
		return nil, fmt.Errorf("order %q not found", req.OrderID)
	}
	return order, nil
}

func (s *inMemoryService) ListOrders(_ context.Context, req *ListOrdersRequest) (*ListOrdersResponse, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var result []*Order
	for _, o := range s.orders {
		if req.CustomerID == "" || o.CustomerID == req.CustomerID {
			result = append(result, o)
		}
	}
	return &ListOrdersResponse{Orders: result}, nil
}
