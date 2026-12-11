package usecases

import (
	"context"
	"errors"
	"strings"
	"time"

	"vehicleassist/src/domain"
)

// ShopUsecase handles repair shops.
type ShopUsecase struct {
	shops domain.ShopRepository
	users domain.UserRepository
}

// NewShopUsecase builds the usecase.
func NewShopUsecase(shops domain.ShopRepository, users domain.UserRepository) *ShopUsecase {
	return &ShopUsecase{shops: shops, users: users}
}

// ShopInput is the editable data of a shop.
type ShopInput struct {
	Name        string
	Description string
	Phone       string
	AddressLine string
	SubDistrict string
	District    string
	Province    string
	Longitude   float64
	Latitude    float64
	Services    []string
	IsOpen      bool
	QueueStatus string
	HasLocation bool
}

// List returns shops with the optional filter.
func (u *ShopUsecase) List(ctx context.Context, filter domain.ShopFilter, page int64, pageSize int64) ([]domain.Shop, int64, error) {
	return u.shops.List(ctx, filter, page, pageSize)
}

// Provinces lists the provinces that have shops.
func (u *ShopUsecase) Provinces(ctx context.Context) ([]string, error) {
	return u.shops.DistinctProvinces(ctx)
}

// Get returns one shop by ID.
func (u *ShopUsecase) Get(ctx context.Context, id string) (*domain.Shop, error) {
	return u.shops.FindByID(ctx, id)
}

// MyShop returns the first shop of the logged-in owner.
// It returns ErrShopMissing when the owner has no shop yet.
func (u *ShopUsecase) MyShop(ctx context.Context, actor domain.Actor) (*domain.Shop, error) {
	if actor.Role != domain.RoleShopOwner && !actor.IsAdmin() {
		return nil, domain.ErrForbidden
	}
	shop, err := u.shops.FindByOwner(ctx, actor.UserID)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return nil, domain.ErrShopMissing
		}
		return nil, err
	}
	return shop, nil
}

// Create adds a shop for a shop owner account.
func (u *ShopUsecase) Create(ctx context.Context, actor domain.Actor, in ShopInput) (*domain.Shop, error) {
	if actor.Role != domain.RoleShopOwner && !actor.IsAdmin() {
		return nil, domain.ErrForbidden
	}

	validation := validateShop(in)
	if validation.Any() {
		return nil, validation
	}

	now := time.Now().UTC()
	shop := &domain.Shop{
		OwnerID:     actor.UserID,
		Name:        strings.TrimSpace(in.Name),
		Description: strings.TrimSpace(in.Description),
		Phone:       strings.TrimSpace(in.Phone),
		AddressLine: strings.TrimSpace(in.AddressLine),
		SubDistrict: strings.TrimSpace(in.SubDistrict),
		District:    strings.TrimSpace(in.District),
		Province:    strings.TrimSpace(in.Province),
		Services:    cleanList(in.Services),
		IsOpen:      in.IsOpen,
		QueueStatus: queueStatusOrDefault(in.QueueStatus),
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if in.HasLocation {
		shop.Location = domain.GeoPoint{Longitude: in.Longitude, Latitude: in.Latitude}
	}

	if err := u.shops.Create(ctx, shop); err != nil {
		return nil, err
	}
	return shop, nil
}

// Update changes the shop data of the owner, or of an admin.
func (u *ShopUsecase) Update(ctx context.Context, actor domain.Actor, id string, in ShopInput) (*domain.Shop, error) {
	shop, err := u.shops.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if !actor.IsAdmin() && shop.OwnerID != actor.UserID {
		return nil, domain.ErrForbidden
	}

	validation := validateShop(in)
	if validation.Any() {
		return nil, validation
	}

	shop.Name = strings.TrimSpace(in.Name)
	shop.Description = strings.TrimSpace(in.Description)
	shop.Phone = strings.TrimSpace(in.Phone)
	shop.AddressLine = strings.TrimSpace(in.AddressLine)
	shop.SubDistrict = strings.TrimSpace(in.SubDistrict)
	shop.District = strings.TrimSpace(in.District)
	shop.Province = strings.TrimSpace(in.Province)
	shop.Services = cleanList(in.Services)
	shop.IsOpen = in.IsOpen
	shop.QueueStatus = queueStatusOrDefault(in.QueueStatus)
	shop.UpdatedAt = time.Now().UTC()
	if in.HasLocation {
		shop.Location = domain.GeoPoint{Longitude: in.Longitude, Latitude: in.Latitude}
	}

	if err := u.shops.Update(ctx, shop); err != nil {
		return nil, err
	}
	return shop, nil
}

// UpdateMine changes the shop of the logged-in owner.
func (u *ShopUsecase) UpdateMine(ctx context.Context, actor domain.Actor, in ShopInput) (*domain.Shop, error) {
	if actor.Role != domain.RoleShopOwner && !actor.IsAdmin() {
		return nil, domain.ErrForbidden
	}

	shop, err := u.shops.FindByOwner(ctx, actor.UserID)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return nil, domain.ErrShopMissing
		}
		return nil, err
	}
	return applyShopUpdate(ctx, u.shops, shop, in)
}

func applyShopUpdate(ctx context.Context, shops domain.ShopRepository, shop *domain.Shop, in ShopInput) (*domain.Shop, error) {
	validation := validateShop(in)
	if validation.Any() {
		return nil, validation
	}

	shop.Name = strings.TrimSpace(in.Name)
	shop.Description = strings.TrimSpace(in.Description)
	shop.Phone = strings.TrimSpace(in.Phone)
	shop.AddressLine = strings.TrimSpace(in.AddressLine)
	shop.SubDistrict = strings.TrimSpace(in.SubDistrict)
	shop.District = strings.TrimSpace(in.District)
	shop.Province = strings.TrimSpace(in.Province)
	shop.Services = cleanList(in.Services)
	shop.IsOpen = in.IsOpen
	shop.QueueStatus = queueStatusOrDefault(in.QueueStatus)
	shop.UpdatedAt = time.Now().UTC()
	if in.HasLocation {
		shop.Location = domain.GeoPoint{Longitude: in.Longitude, Latitude: in.Latitude}
	}

	if err := shops.Update(ctx, shop); err != nil {
		return nil, err
	}
	return shop, nil
}

func validateShop(in ShopInput) *domain.ValidationError {
	validation := domain.NewValidationError()
	if strings.TrimSpace(in.Name) == "" {
		validation.Add("name", "กรุณากรอกชื่อร้าน")
	}
	if strings.TrimSpace(in.Phone) == "" {
		validation.Add("phone", "กรุณากรอกเบอร์โทรศัพท์ของร้าน")
	}
	if strings.TrimSpace(in.Province) == "" {
		validation.Add("province", "กรุณากรอกจังหวัด")
	}
	queueStatus := strings.TrimSpace(in.QueueStatus)
	if queueStatus != "" && !domain.IsValidQueueStatus(domain.QueueStatus(queueStatus)) {
		validation.Add("queueStatus", "queueStatus ต้องเป็น available, busy หรือ full")
	}
	if in.HasLocation {
		if in.Latitude < -90 || in.Latitude > 90 || in.Longitude < -180 || in.Longitude > 180 {
			validation.Add("location", "พิกัดไม่ถูกต้อง")
		}
	}
	return validation
}

func queueStatusOrDefault(value string) domain.QueueStatus {
	trimmed := domain.QueueStatus(strings.TrimSpace(value))
	if domain.IsValidQueueStatus(trimmed) {
		return trimmed
	}
	return domain.QueueAvailable
}

func cleanList(values []string) []string {
	result := []string{}
	for _, value := range values {
		trimmed := strings.TrimSpace(value)
		if trimmed != "" {
			result = append(result, trimmed)
		}
	}
	return result
}
