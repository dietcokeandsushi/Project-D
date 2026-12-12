package usecases

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"strconv"
	"strings"
	"time"

	"vehicleassist/src/domain"
)

// shopTransitions lists the status changes a shop may do on its own request.
var shopTransitions = map[domain.ServiceRequestStatus][]domain.ServiceRequestStatus{
	domain.RequestAccepted: {domain.RequestOnTheWay, domain.RequestArrived, domain.RequestPending, domain.RequestCancelled},
	domain.RequestOnTheWay: {domain.RequestArrived, domain.RequestPending, domain.RequestCancelled},
	domain.RequestArrived:  {domain.RequestCompleted},
}

// maxRequestImages is how many photos one request can carry.
const maxRequestImages = 5

// allowedImageExtensions are the photo formats the API accepts.
var allowedImageExtensions = map[string]bool{"jpg": true, "png": true, "webp": true}

// ServiceRequestUsecase handles calls for a mobile technician.
type ServiceRequestUsecase struct {
	requests  domain.ServiceRequestRepository
	users     domain.UserRepository
	vehicles  domain.VehicleRepository
	services  domain.ServiceRepository
	images    domain.ImageStore
	publisher domain.EventPublisher
}

// NewServiceRequestUsecase builds the usecase.
func NewServiceRequestUsecase(
	requests domain.ServiceRequestRepository,
	users domain.UserRepository,
	vehicles domain.VehicleRepository,
	services domain.ServiceRepository,
) *ServiceRequestUsecase {
	return &ServiceRequestUsecase{requests: requests, users: users, vehicles: vehicles, services: services, publisher: domain.NullPublisher{}}
}

// SetImageStore chooses where attached photos are stored.
func (u *ServiceRequestUsecase) SetImageStore(store domain.ImageStore) {
	u.images = store
}

// SetPublisher chooses where change events go. A nil publisher keeps the
// default that drops events.
func (u *ServiceRequestUsecase) SetPublisher(publisher domain.EventPublisher) {
	if publisher == nil {
		publisher = domain.NullPublisher{}
	}
	u.publisher = publisher
}

func (u *ServiceRequestUsecase) publish(request *domain.ServiceRequest) {
	if request == nil {
		return
	}
	u.publisher.Publish(domain.ServiceRequestRealtimeEvent{
		Type:       domain.RequestEventChanged,
		RequestID:  request.ID,
		Status:     request.Status,
		CustomerID: request.CustomerID,
		ShopID:     request.ShopID,
		At:         request.UpdatedAt,
	})
}

// ServiceRequestInput is the data a customer sends when creating a request.
type ServiceRequestInput struct {
	VehicleID        string
	VehicleType      string
	ContactPhone     string
	Province         string
	AddressLine      string
	Longitude        float64
	Latitude         float64
	HasLocation      bool
	IssueDescription string
	SymptomIDs       []string
	ServiceCodes     []string
}

// Create stores a new pending request for the logged-in customer.
func (u *ServiceRequestUsecase) Create(ctx context.Context, actor domain.Actor, in ServiceRequestInput) (*domain.ServiceRequest, error) {
	validation := domain.NewValidationError()

	vehicleType := strings.TrimSpace(in.VehicleType)
	phone := strings.TrimSpace(in.ContactPhone)
	province := strings.TrimSpace(in.Province)
	address := strings.TrimSpace(in.AddressLine)
	issue := strings.TrimSpace(in.IssueDescription)
	vehicleID := strings.TrimSpace(in.VehicleID)
	serviceCodes := cleanList(in.ServiceCodes)
	symptomIDs := cleanList(in.SymptomIDs)

	if !domain.IsValidVehicleType(domain.VehicleType(vehicleType)) {
		validation.Add("vehicleType", "vehicleType ต้องเป็น car หรือ motorcycle")
	}
	if issue == "" {
		validation.Add("issueDescription", "กรุณาอธิบายอาการหรือสิ่งที่ต้องการให้ช่วย")
	}
	if address == "" {
		validation.Add("addressLine", "กรุณากรอกสถานที่ให้ช่างไปหา")
	}
	if province == "" {
		validation.Add("province", "กรุณากรอกจังหวัด")
	}
	if phone != "" && len(phone) < 9 {
		validation.Add("contactPhone", "เบอร์โทรศัพท์ไม่ถูกต้อง")
	}
	if in.HasLocation && (in.Latitude < -90 || in.Latitude > 90 || in.Longitude < -180 || in.Longitude > 180) {
		validation.Add("location", "พิกัดไม่ถูกต้อง")
	}
	if validation.Any() {
		return nil, validation
	}

	if vehicleID != "" {
		vehicle, err := u.vehicles.FindByID(ctx, vehicleID)
		if err != nil {
			validation.Add("vehicleId", "ไม่พบรถที่เลือก")
			return nil, validation
		}
		if vehicle.OwnerID != actor.UserID && !actor.IsAdmin() {
			return nil, domain.ErrForbidden
		}
	}

	if len(serviceCodes) > 0 {
		services, err := u.services.FindByCodes(ctx, serviceCodes)
		if err != nil {
			return nil, err
		}
		if len(services) != len(serviceCodes) {
			validation.Add("serviceCodes", "ไม่พบบริการที่เลือก")
			return nil, validation
		}
	}

	now := time.Now().UTC()
	request := &domain.ServiceRequest{
		CustomerID:       actor.UserID,
		VehicleID:        vehicleID,
		VehicleType:      domain.VehicleType(vehicleType),
		ContactPhone:     phone,
		Province:         province,
		AddressLine:      address,
		HasLocation:      in.HasLocation,
		IssueDescription: issue,
		SymptomIDs:       symptomIDs,
		ServiceCodes:     serviceCodes,
		Status:           domain.RequestPending,
		History: []domain.ServiceRequestEvent{
			{Status: domain.RequestPending, Note: "สร้างคำขอเรียกรถสไลด์", ActorID: actor.UserID, At: now},
		},
		CreatedAt: now,
		UpdatedAt: now,
	}
	if in.HasLocation {
		request.Location = domain.GeoPoint{Longitude: in.Longitude, Latitude: in.Latitude}
	}

	if err := u.requests.Create(ctx, request); err != nil {
		return nil, err
	}
	u.publish(request)
	return request, nil
}

// Mine lists the requests of the logged-in customer.
func (u *ServiceRequestUsecase) Mine(ctx context.Context, actor domain.Actor, status string, page int64, pageSize int64) ([]domain.ServiceRequest, int64, error) {
	filter := domain.ServiceRequestFilter{CustomerID: actor.UserID}
	if strings.TrimSpace(status) != "" {
		statusValue := domain.ServiceRequestStatus(strings.TrimSpace(status))
		if !domain.IsValidServiceRequestStatus(statusValue) {
			validation := domain.NewValidationError()
			validation.Add("status", "status ไม่ถูกต้อง")
			return nil, 0, validation
		}
		filter.Status = string(statusValue)
	}
	return u.requests.List(ctx, filter, page, pageSize)
}

// ShopJobs lists the active jobs of the shop of the logged-in owner.
func (u *ServiceRequestUsecase) ShopJobs(ctx context.Context, actor domain.Actor, status string, page int64, pageSize int64) ([]domain.ServiceRequest, int64, error) {
	if actor.Role != domain.RoleShopOwner && !actor.IsAdmin() {
		return nil, 0, domain.ErrForbidden
	}

	shopID, err := u.shopIDForActor(ctx, actor)
	if err != nil {
		// An admin has no own shop, so the list is empty.
		if actor.IsAdmin() && errors.Is(err, domain.ErrShopMissing) {
			return []domain.ServiceRequest{}, 0, nil
		}
		return nil, 0, err
	}

	filter := domain.ServiceRequestFilter{ShopID: shopID}
	if strings.TrimSpace(status) != "" {
		statusValue := domain.ServiceRequestStatus(strings.TrimSpace(status))
		if !domain.IsValidServiceRequestStatus(statusValue) {
			validation := domain.NewValidationError()
			validation.Add("status", "status ไม่ถูกต้อง")
			return nil, 0, validation
		}
		filter.Status = string(statusValue)
	}
	return u.requests.List(ctx, filter, page, pageSize)
}

// Available lists the pending requests a shop can accept.
func (u *ServiceRequestUsecase) Available(ctx context.Context, actor domain.Actor, province string, page int64, pageSize int64) ([]domain.ServiceRequest, int64, error) {
	if actor.Role != domain.RoleShopOwner && !actor.IsAdmin() {
		return nil, 0, domain.ErrForbidden
	}

	filter := domain.ServiceRequestFilter{Status: string(domain.RequestPending), Province: strings.TrimSpace(province)}
	return u.requests.List(ctx, filter, page, pageSize)
}

// Get returns one request the actor may see.
func (u *ServiceRequestUsecase) Get(ctx context.Context, actor domain.Actor, id string) (*domain.ServiceRequest, error) {
	request, err := u.requests.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := u.ensureCanView(ctx, actor, request); err != nil {
		return nil, err
	}
	return request, nil
}

// Accept lets a shop take a pending request.
func (u *ServiceRequestUsecase) Accept(ctx context.Context, actor domain.Actor, id string, shopID string) (*domain.ServiceRequest, error) {
	if actor.Role != domain.RoleShopOwner && !actor.IsAdmin() {
		return nil, domain.ErrForbidden
	}

	// Fail fast for a bad id before we touch the database.
	if _, err := u.requests.FindByID(ctx, id); err != nil {
		return nil, err
	}

	targetShopID, err := u.resolveShopID(ctx, actor, shopID)
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	event := domain.ServiceRequestEvent{
		Status:  domain.RequestAccepted,
		Note:    "อู่รับงานแล้ว",
		ActorID: actor.UserID,
		At:      now,
	}

	// One atomic update in MongoDB decides the winner.
	accepted, err := u.requests.Accept(ctx, id, targetShopID, event)
	if err != nil {
		if errors.Is(err, domain.ErrAlreadyTaken) {
			validation := domain.NewValidationError()
			validation.Add("status", "งานนี้มีอู่รับไปแล้ว")
			return nil, validation
		}
		return nil, err
	}
	u.publish(accepted)
	return accepted, nil
}

// ChangeStatus moves a request along the shop workflow.
func (u *ServiceRequestUsecase) ChangeStatus(ctx context.Context, actor domain.Actor, id string, status string, note string) (*domain.ServiceRequest, error) {
	if actor.Role != domain.RoleShopOwner && !actor.IsAdmin() {
		return nil, domain.ErrForbidden
	}

	next := domain.ServiceRequestStatus(strings.TrimSpace(status))
	if !domain.IsValidServiceRequestStatus(next) {
		validation := domain.NewValidationError()
		validation.Add("status", "status ไม่ถูกต้อง")
		return nil, validation
	}
	if next == domain.RequestAccepted {
		validation := domain.NewValidationError()
		validation.Add("status", "ใช้ endpoint accept เพื่อรับงาน")
		return nil, validation
	}

	request, err := u.requests.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if !actor.IsAdmin() {
		shopID, err := u.shopIDForActor(ctx, actor)
		if err != nil {
			return nil, err
		}
		if request.ShopID != shopID {
			return nil, domain.ErrForbidden
		}
	}

	allowed := false
	for _, candidate := range shopTransitions[request.Status] {
		if candidate == next {
			allowed = true
			break
		}
	}
	if !allowed {
		validation := domain.NewValidationError()
		validation.Add("status", "เปลี่ยนสถานะจาก "+string(request.Status)+" เป็น "+string(next)+" ไม่ได้")
		return nil, validation
	}

	now := time.Now().UTC()
	request.Status = next
	if next == domain.RequestPending {
		// The shop released the job, so another shop can take it.
		request.ShopID = ""
	}
	if next == domain.RequestCancelled {
		request.CancelReason = strings.TrimSpace(note)
	}
	request.History = append(request.History, domain.ServiceRequestEvent{
		Status:  next,
		Note:    strings.TrimSpace(note),
		ActorID: actor.UserID,
		At:      now,
	})
	request.UpdatedAt = now

	if err := u.requests.Update(ctx, request); err != nil {
		return nil, err
	}
	u.publish(request)
	return request, nil
}

// Cancel lets the customer stop a request that is not finished yet.
func (u *ServiceRequestUsecase) Cancel(ctx context.Context, actor domain.Actor, id string, reason string) (*domain.ServiceRequest, error) {
	request, err := u.requests.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if request.CustomerID != actor.UserID && !actor.IsAdmin() {
		return nil, domain.ErrForbidden
	}
	if domain.IsFinalServiceRequestStatus(request.Status) || request.Status == domain.RequestArrived {
		validation := domain.NewValidationError()
		validation.Add("status", "ยกเลิกคำขอที่ช่างถึงแล้วหรือปิดงานแล้วไม่ได้")
		return nil, validation
	}

	now := time.Now().UTC()
	request.Status = domain.RequestCancelled
	request.CancelReason = strings.TrimSpace(reason)
	request.History = append(request.History, domain.ServiceRequestEvent{
		Status:  domain.RequestCancelled,
		Note:    strings.TrimSpace(reason),
		ActorID: actor.UserID,
		At:      now,
	})
	request.UpdatedAt = now

	if err := u.requests.Update(ctx, request); err != nil {
		return nil, err
	}
	u.publish(request)
	return request, nil
}

// AttachImage saves one photo and adds it to the request.
func (u *ServiceRequestUsecase) AttachImage(ctx context.Context, actor domain.Actor, id string, data []byte, extension string) (*domain.ServiceRequest, error) {
	if u.images == nil {
		return nil, errors.New("image store is not configured")
	}

	request, err := u.requests.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := u.ensureCanView(ctx, actor, request); err != nil {
		return nil, err
	}

	validation := domain.NewValidationError()
	if domain.IsFinalServiceRequestStatus(request.Status) {
		validation.Add("status", "แนบรูปในคำขอที่ปิดแล้วไม่ได้")
	}
	if len(request.Images) >= maxRequestImages {
		validation.Add("images", "แนบรูปได้ไม่เกิน 5 รูปต่อคำขอ")
	}
	extension = strings.ToLower(strings.TrimSpace(extension))
	if !allowedImageExtensions[extension] {
		validation.Add("file", "รองรับเฉพาะรูป jpg, png หรือ webp")
	}
	if len(data) == 0 {
		validation.Add("file", "ไฟล์รูปว่างเปล่า")
	}
	if validation.Any() {
		return nil, validation
	}

	name, err := u.images.Save(data, extension)
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	request.Images = append(request.Images, domain.ServiceRequestImage{
		ID:         newImageID(),
		FileName:   name,
		UploadedBy: actor.UserID,
		At:         now,
	})
	request.UpdatedAt = now

	if err := u.requests.Update(ctx, request); err != nil {
		return nil, err
	}
	u.publish(request)
	return request, nil
}

// newImageID makes a random id for one attached photo.
func newImageID() string {
	buffer := make([]byte, 8)
	if _, err := rand.Read(buffer); err != nil {
		return strconv.FormatInt(time.Now().UnixNano(), 16)
	}
	return hex.EncodeToString(buffer)
}

// ensureCanView checks that the actor is the customer, the assigned shop or an admin.
func (u *ServiceRequestUsecase) ensureCanView(ctx context.Context, actor domain.Actor, request *domain.ServiceRequest) error {
	if actor.IsAdmin() || request.CustomerID == actor.UserID {
		return nil
	}
	if actor.Role != domain.RoleShopOwner {
		return domain.ErrForbidden
	}
	shopID, err := u.shopIDForActor(ctx, actor)
	if err != nil {
		return domain.ErrForbidden
	}
	if request.ShopID != shopID {
		return domain.ErrForbidden
	}
	return nil
}

// resolveShopID returns the shop id of the actor, or the given id for an admin.
func (u *ServiceRequestUsecase) resolveShopID(ctx context.Context, actor domain.Actor, requested string) (string, error) {
	if actor.IsAdmin() {
		shopID := strings.TrimSpace(requested)
		if shopID == "" {
			validation := domain.NewValidationError()
			validation.Add("shopId", "admin ต้องระบุ shopId")
			return "", validation
		}
		return shopID, nil
	}
	return u.shopIDForActor(ctx, actor)
}

// shopIDForActor reads the shop of the logged-in shop owner.
func (u *ServiceRequestUsecase) shopIDForActor(ctx context.Context, actor domain.Actor) (string, error) {
	user, err := u.users.FindByID(ctx, actor.UserID)
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(user.ShopID) == "" {
		return "", domain.ErrShopMissing
	}
	return user.ShopID, nil
}
