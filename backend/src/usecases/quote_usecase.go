package usecases

import (
	"context"
	"strings"
	"time"

	"vehicleassist/src/domain"
)

// maxQuoteItems is how many lines one quote may have.
const maxQuoteItems = 10

// QuoteItemInput is one line the shop sends.
type QuoteItemInput struct {
	Name  string
	Price int
}

// QuoteInput is the data a shop sends when it offers a price.
type QuoteInput struct {
	Items []QuoteItemInput
	Note  string
}

// QuoteUsecase handles the repair quotes of the service requests.
type QuoteUsecase struct {
	quotes    domain.QuoteRepository
	requests  domain.ServiceRequestRepository
	users     domain.UserRepository
	publisher domain.EventPublisher
}

// NewQuoteUsecase builds the usecase.
func NewQuoteUsecase(quotes domain.QuoteRepository, requests domain.ServiceRequestRepository, users domain.UserRepository) *QuoteUsecase {
	return &QuoteUsecase{quotes: quotes, requests: requests, users: users, publisher: domain.NullPublisher{}}
}

// SetPublisher chooses where change events go. A nil publisher keeps the
// default that drops events.
func (u *QuoteUsecase) SetPublisher(publisher domain.EventPublisher) {
	if publisher == nil {
		publisher = domain.NullPublisher{}
	}
	u.publisher = publisher
}

func (u *QuoteUsecase) publish(request *domain.ServiceRequest) {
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

// Create stores a new quote for a request the shop of the actor has taken.
func (u *QuoteUsecase) Create(ctx context.Context, actor domain.Actor, requestID string, in QuoteInput) (*domain.ServiceQuote, error) {
	if actor.Role != domain.RoleShopOwner && !actor.IsAdmin() {
		return nil, domain.ErrForbidden
	}

	request, err := u.requests.FindByID(ctx, requestID)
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

	validation := domain.NewValidationError()
	if request.Status != domain.RequestAccepted && request.Status != domain.RequestOnTheWay && request.Status != domain.RequestArrived {
		validation.Add("status", "อู่ต้องรับงานก่อนจึงจะส่งใบเสนอราคาได้")
		return nil, validation
	}

	items := []domain.QuoteItem{}
	total := 0
	for _, item := range in.Items {
		name := strings.TrimSpace(item.Name)
		if name == "" {
			validation.Add("items", "กรุณากรอกรายการซ่อมให้ครบทุกบรรทัด")
			return nil, validation
		}
		if item.Price < 0 {
			validation.Add("items", "ราคาต้องไม่ติดลบ")
			return nil, validation
		}
		items = append(items, domain.QuoteItem{Name: name, Price: item.Price})
		total += item.Price
	}
	if len(items) == 0 {
		validation.Add("items", "กรุณาเพิ่มรายการซ่อมอย่างน้อย 1 รายการ")
		return nil, validation
	}
	if len(items) > maxQuoteItems {
		validation.Add("items", "เพิ่มรายการได้ไม่เกิน 10 รายการ")
		return nil, validation
	}
	if total <= 0 {
		validation.Add("items", "ยอดรวมต้องมากกว่า 0 บาท")
		return nil, validation
	}

	existing, err := u.quotes.ListByRequest(ctx, request.ID)
	if err != nil {
		return nil, err
	}
	for _, quote := range existing {
		if quote.Status == domain.QuotePending {
			validation.Add("requestId", "มีใบเสนอราคารอลูกค้าอนุมัติอยู่แล้ว")
			return nil, validation
		}
	}

	now := time.Now().UTC()
	quote := &domain.ServiceQuote{
		RequestID:  request.ID,
		ShopID:     request.ShopID,
		CustomerID: request.CustomerID,
		Items:      items,
		Total:      total,
		Note:       strings.TrimSpace(in.Note),
		Status:     domain.QuotePending,
		CreatedAt:  now,
		UpdatedAt:  now,
	}
	if err := u.quotes.Create(ctx, quote); err != nil {
		return nil, err
	}
	u.publish(request)
	return quote, nil
}

// List returns the quotes of one request the actor may see.
func (u *QuoteUsecase) List(ctx context.Context, actor domain.Actor, requestID string) ([]domain.ServiceQuote, error) {
	request, err := u.requests.FindByID(ctx, requestID)
	if err != nil {
		return nil, err
	}
	if err := u.ensureCanView(ctx, actor, request); err != nil {
		return nil, err
	}
	return u.quotes.ListByRequest(ctx, request.ID)
}

// Approve lets the customer accept one quote.
func (u *QuoteUsecase) Approve(ctx context.Context, actor domain.Actor, requestID string, quoteID string) (*domain.ServiceQuote, error) {
	return u.decide(ctx, actor, requestID, quoteID, true)
}

// Reject lets the customer refuse one quote.
func (u *QuoteUsecase) Reject(ctx context.Context, actor domain.Actor, requestID string, quoteID string) (*domain.ServiceQuote, error) {
	return u.decide(ctx, actor, requestID, quoteID, false)
}

func (u *QuoteUsecase) decide(ctx context.Context, actor domain.Actor, requestID string, quoteID string, approve bool) (*domain.ServiceQuote, error) {
	request, err := u.requests.FindByID(ctx, requestID)
	if err != nil {
		return nil, err
	}
	if request.CustomerID != actor.UserID && !actor.IsAdmin() {
		return nil, domain.ErrForbidden
	}

	quote, err := u.quotes.FindByID(ctx, quoteID)
	if err != nil {
		return nil, err
	}
	if quote.RequestID != request.ID {
		return nil, domain.ErrNotFound
	}

	validation := domain.NewValidationError()
	if quote.Status != domain.QuotePending {
		validation.Add("status", "ใบเสนอราคานี้ถูกตัดสินใจไปแล้ว")
		return nil, validation
	}

	next := domain.QuoteRejected
	if approve {
		next = domain.QuoteAccepted
	}
	now := time.Now().UTC()
	if err := u.quotes.Decide(ctx, quote.ID, next, now); err != nil {
		if err == domain.ErrNotFound {
			validation.Add("status", "ใบเสนอราคานี้ถูกตัดสินใจไปแล้ว")
			return nil, validation
		}
		return nil, err
	}

	// Only one quote can be approved: the others of this request are closed.
	if approve {
		if err := u.quotes.RejectPending(ctx, request.ID, quote.ID, now); err != nil {
			return nil, err
		}
	}

	quote.Status = next
	quote.UpdatedAt = now
	u.publish(request)
	return quote, nil
}

// ensureCanView checks that the actor is the customer, the assigned shop or an admin.
func (u *QuoteUsecase) ensureCanView(ctx context.Context, actor domain.Actor, request *domain.ServiceRequest) error {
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

// shopIDForActor reads the shop of the logged-in shop owner.
func (u *QuoteUsecase) shopIDForActor(ctx context.Context, actor domain.Actor) (string, error) {
	user, err := u.users.FindByID(ctx, actor.UserID)
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(user.ShopID) == "" {
		return "", domain.ErrShopMissing
	}
	return user.ShopID, nil
}
