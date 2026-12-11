package usecases

import (
	"context"
	"strings"
	"time"

	"vehicleassist/src/domain"
)

// VehicleUsecase handles the vehicles of a customer.
type VehicleUsecase struct {
	vehicles domain.VehicleRepository
}

// NewVehicleUsecase builds the usecase.
func NewVehicleUsecase(vehicles domain.VehicleRepository) *VehicleUsecase {
	return &VehicleUsecase{vehicles: vehicles}
}

// VehicleInput is the data of a vehicle.
type VehicleInput struct {
	VehicleType    string
	Brand          string
	Model          string
	Year           int
	PlateNumber    string
	CurrentMileage int
}

// List returns the vehicles of the actor.
func (u *VehicleUsecase) List(ctx context.Context, actor domain.Actor, page int64, pageSize int64) ([]domain.Vehicle, int64, error) {
	return u.vehicles.ListByOwner(ctx, actor.UserID, page, pageSize)
}

// Get returns one vehicle after the ownership check.
func (u *VehicleUsecase) Get(ctx context.Context, actor domain.Actor, id string) (*domain.Vehicle, error) {
	vehicle, err := u.vehicles.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if !canTouchVehicle(actor, vehicle) {
		return nil, domain.ErrForbidden
	}
	return vehicle, nil
}

// Create adds a vehicle for the actor.
func (u *VehicleUsecase) Create(ctx context.Context, actor domain.Actor, in VehicleInput) (*domain.Vehicle, error) {
	validation := validateVehicle(in)
	if validation.Any() {
		return nil, validation
	}

	now := time.Now().UTC()
	vehicle := &domain.Vehicle{
		OwnerID:        actor.UserID,
		VehicleType:    domain.VehicleType(strings.TrimSpace(in.VehicleType)),
		Brand:          strings.TrimSpace(in.Brand),
		Model:          strings.TrimSpace(in.Model),
		Year:           in.Year,
		PlateNumber:    strings.TrimSpace(in.PlateNumber),
		CurrentMileage: in.CurrentMileage,
		CreatedAt:      now,
		UpdatedAt:      now,
	}
	if err := u.vehicles.Create(ctx, vehicle); err != nil {
		return nil, err
	}
	return vehicle, nil
}

// Update changes the fields of one vehicle.
func (u *VehicleUsecase) Update(ctx context.Context, actor domain.Actor, id string, in VehicleInput) (*domain.Vehicle, error) {
	vehicle, err := u.vehicles.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if !canTouchVehicle(actor, vehicle) {
		return nil, domain.ErrForbidden
	}

	validation := validateVehicle(in)
	if validation.Any() {
		return nil, validation
	}

	vehicle.VehicleType = domain.VehicleType(strings.TrimSpace(in.VehicleType))
	vehicle.Brand = strings.TrimSpace(in.Brand)
	vehicle.Model = strings.TrimSpace(in.Model)
	vehicle.Year = in.Year
	vehicle.PlateNumber = strings.TrimSpace(in.PlateNumber)
	vehicle.CurrentMileage = in.CurrentMileage
	vehicle.UpdatedAt = time.Now().UTC()

	if err := u.vehicles.Update(ctx, vehicle); err != nil {
		return nil, err
	}
	return vehicle, nil
}

// Delete removes one vehicle of the actor.
func (u *VehicleUsecase) Delete(ctx context.Context, actor domain.Actor, id string) error {
	vehicle, err := u.vehicles.FindByID(ctx, id)
	if err != nil {
		return err
	}
	if !canTouchVehicle(actor, vehicle) {
		return domain.ErrForbidden
	}
	return u.vehicles.Delete(ctx, id)
}

func canTouchVehicle(actor domain.Actor, vehicle *domain.Vehicle) bool {
	if actor.IsAdmin() {
		return true
	}
	return vehicle.OwnerID == actor.UserID
}

func validateVehicle(in VehicleInput) *domain.ValidationError {
	validation := domain.NewValidationError()
	maxYear := time.Now().Year() + 1

	if !domain.IsValidVehicleType(domain.VehicleType(strings.TrimSpace(in.VehicleType))) {
		validation.Add("vehicleType", "vehicleType ต้องเป็น car หรือ motorcycle")
	}
	if strings.TrimSpace(in.Brand) == "" {
		validation.Add("brand", "กรุณากรอกยี่ห้อรถ")
	}
	if strings.TrimSpace(in.Model) == "" {
		validation.Add("model", "กรุณากรอกรุ่นรถ")
	}
	if in.Year < 1980 || in.Year > maxYear {
		validation.Add("year", "ปีรถไม่ถูกต้อง")
	}
	if in.CurrentMileage < 0 {
		validation.Add("currentMileage", "เลขไมล์ต้องไม่ติดลบ")
	}
	return validation
}
