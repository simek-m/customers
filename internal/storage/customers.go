package storage

import (
	"context"

	"github.com/google/uuid"
	gen "github.com/simek-m/customers/internal/storage/generated/model"
	"github.com/simek-m/customers/internal/storage/model"
	"github.com/simek-m/customers/internal/types"
	"gorm.io/gorm"
)

type Storage struct {
	db *gorm.DB
}

func New(db *gorm.DB) *Storage {
	return &Storage{db: db}
}

func (s *Storage) InsertOrUpdateCustomer(ctx context.Context, customer *types.Customer) error {
	record := model.Customer{
		ExternalID:  customer.ExternalID,
		Name:        customer.Name,
		Email:       customer.Email,
		DateOfBirth: customer.DateOfBirth,
	}

	return s.db.WithContext(ctx).Save(&record).Error
}

func (s *Storage) GetCustomerByExternalID(ctx context.Context, id uuid.UUID) (*types.Customer, error) {
	var record model.Customer
	err := s.db.WithContext(ctx).Where(gen.Customer.ExternalID.Eq(id)).First(&record).Error
	if err != nil {
		return &types.Customer{}, err
	}

	return &types.Customer{
		ExternalID:  record.ExternalID,
		Name:        record.Name,
		Email:       record.Email,
		DateOfBirth: record.DateOfBirth,
	}, nil
}
