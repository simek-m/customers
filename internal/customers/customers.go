package customers

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/simek-m/customers/internal/storage"
	"github.com/simek-m/customers/internal/types"
)

type Service struct {
	storage *storage.Storage
}

func NewService(storage *storage.Storage) *Service {
	return &Service{
		storage: storage,
	}
}

// Save stores the `customer` in `storage` and reads it.
func (cs *Service) Save(ctx context.Context, customer *types.Customer) (*types.Customer, error) {
	err := cs.storage.InsertOrUpdateCustomer(ctx, customer)
	if err != nil {
		return &types.Customer{}, fmt.Errorf("error inserting customer to DB: %w", err)
	}

	// Read your write.
	return cs.Get(ctx, customer.ExternalID)
}

func (cs *Service) Get(ctx context.Context, id uuid.UUID) (*types.Customer, error) {
	customer, err := cs.storage.GetCustomerByExternalID(ctx, id)
	if err != nil {
		return &types.Customer{}, fmt.Errorf("error getting customer from DB: %w", err)
	}

	return customer, err
}
