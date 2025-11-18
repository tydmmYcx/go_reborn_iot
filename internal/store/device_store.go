package store

import (
	"context"
	"errors"

	"reborn/internal/model"

	"gorm.io/gorm"
)

// DeviceStore interface
type DeviceStore interface {
	Create(ctx context.Context, device *model.Device) error
	GetDeviceByID(ctx context.Context, id uint) (*model.Device, error)
	UpdateDevice(ctx context.Context, device *model.Device) error
	DeleteDeviceByID(ctx context.Context, id uint) error
	GetAllDevices(ctx context.Context) ([]model.Device, error)
}

// devicestore
type devicestore struct {
	db *gorm.DB
}

// NewDeviceStore constructure
func NewDeviceStore(db *gorm.DB) DeviceStore {
	return &devicestore{db: db}
}

func (s *devicestore) Create(ctx context.Context, device *model.Device) error {
	return s.db.WithContext(ctx).Create(device).Error
}

func (s *devicestore) GetDeviceByID(ctx context.Context, id uint) (*model.Device, error) {
	var device model.Device
	if err := s.db.WithContext(ctx).First(&device, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &device, nil
}

func (s *devicestore) UpdateDevice(ctx context.Context, device *model.Device) error {
	return s.db.WithContext(ctx).Save(device).Error
}

func (s *devicestore) DeleteDeviceByID(ctx context.Context, id uint) error {
	return s.db.WithContext(ctx).Delete(&model.Device{}, id).Error
}

func (s *devicestore) GetAllDevices(ctx context.Context) ([]model.Device, error) {
	var devices []model.Device
	err := s.db.WithContext(ctx).Find(&devices).Error
	return devices, err
}
