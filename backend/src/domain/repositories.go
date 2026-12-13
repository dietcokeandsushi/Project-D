package domain

import (
	"context"
	"time"
)

// UserRepository stores user accounts.
type UserRepository interface {
	Create(ctx context.Context, user *User) error
	FindByID(ctx context.Context, id string) (*User, error)
	FindByEmail(ctx context.Context, email string) (*User, error)
	Update(ctx context.Context, user *User) error
}

// ShopFilter is the optional search filter for the shop list.
type ShopFilter struct {
	Query       string
	Province    string
	IsOpen      *bool
	QueueStatus string
}

// VehicleRepository stores vehicles of customers.
type VehicleRepository interface {
	Create(ctx context.Context, vehicle *Vehicle) error
	FindByID(ctx context.Context, id string) (*Vehicle, error)
	ListByOwner(ctx context.Context, ownerID string, page int64, pageSize int64) ([]Vehicle, int64, error)
	Update(ctx context.Context, vehicle *Vehicle) error
	Delete(ctx context.Context, id string) error
}

// ShopRepository stores repair shops.
type ShopRepository interface {
	Create(ctx context.Context, shop *Shop) error
	FindByID(ctx context.Context, id string) (*Shop, error)
	// FindByOwner returns the first shop of an owner, or ErrNotFound.
	FindByOwner(ctx context.Context, ownerID string) (*Shop, error)
	List(ctx context.Context, filter ShopFilter, page int64, pageSize int64) ([]Shop, int64, error)
	Update(ctx context.Context, shop *Shop) error
	// DistinctProvinces lists the provinces that have at least one shop.
	DistinctProvinces(ctx context.Context) ([]string, error)
}

// SymptomFilter is the optional filter for the symptom list.
type SymptomFilter struct {
	VehicleType     string
	Category        string
	Query           string
	IncludeInactive bool
}

// SymptomRepository stores the symptom knowledge base.
type SymptomRepository interface {
	Create(ctx context.Context, symptom *Symptom) error
	Update(ctx context.Context, symptom *Symptom) error
	FindByID(ctx context.Context, id string) (*Symptom, error)
	FindByIDs(ctx context.Context, ids []string) ([]Symptom, error)
	List(ctx context.Context, filter SymptomFilter, page int64, pageSize int64) ([]Symptom, int64, error)
}

// CauseRepository stores possible causes of the symptoms.
type CauseRepository interface {
	Create(ctx context.Context, cause *Cause) error
	Update(ctx context.Context, cause *Cause) error
	FindByID(ctx context.Context, id string) (*Cause, error)
	FindBySymptomIDs(ctx context.Context, symptomIDs []string) ([]Cause, error)
}

// ServiceFilter is the optional filter for the price catalog.
type ServiceFilter struct {
	VehicleType     string
	Category        string
	Query           string
	IncludeInactive bool
}

// ServiceRepository stores the repair price catalog.
type ServiceRepository interface {
	Create(ctx context.Context, service *Service) error
	Update(ctx context.Context, service *Service) error
	FindByID(ctx context.Context, id string) (*Service, error)
	FindByCodes(ctx context.Context, codes []string) ([]Service, error)
	List(ctx context.Context, filter ServiceFilter, page int64, pageSize int64) ([]Service, int64, error)
}

// ServiceRequestFilter is the optional filter for the request list.
type ServiceRequestFilter struct {
	CustomerID string
	ShopID     string
	VehicleID  string
	Status     string
	Province   string
}

// ServiceRequestRepository stores the calls for mobile service.
type ServiceRequestRepository interface {
	Create(ctx context.Context, request *ServiceRequest) error
	FindByID(ctx context.Context, id string) (*ServiceRequest, error)
	Update(ctx context.Context, request *ServiceRequest) error
	// Accept atomically sets shop and status only while status is still pending.
	// It returns ErrAlreadyTaken when another shop won the race.
	Accept(ctx context.Context, id string, shopID string, event ServiceRequestEvent) (*ServiceRequest, error)
	List(ctx context.Context, filter ServiceRequestFilter, page int64, pageSize int64) ([]ServiceRequest, int64, error)
}

// QuoteRepository stores the repair quotes of the requests.
type QuoteRepository interface {
	Create(ctx context.Context, quote *ServiceQuote) error
	FindByID(ctx context.Context, id string) (*ServiceQuote, error)
	ListByRequest(ctx context.Context, requestID string) ([]ServiceQuote, error)
	// Decide changes a pending quote in one atomic update.
	// It returns ErrNotFound when the quote is not pending any more.
	Decide(ctx context.Context, id string, status QuoteStatus, at time.Time) error
	// RejectPending rejects every pending quote of a request except keepID.
	RejectPending(ctx context.Context, requestID string, keepID string, at time.Time) error
}

// ReviewRepository stores the shop reviews of finished requests.
type ReviewRepository interface {
	Create(ctx context.Context, review *ShopReview) error
	// FindByRequest returns ErrNotFound when the request has no review.
	FindByRequest(ctx context.Context, requestID string) (*ShopReview, error)
	ListByShop(ctx context.Context, shopID string, page int64, pageSize int64) ([]ShopReview, int64, error)
	// Summary returns the average rating and the number of reviews of a shop.
	Summary(ctx context.Context, shopID string) (average float64, count int, err error)
}

// ShopRatingStore keeps the rating summary that comes from the reviews.
type ShopRatingStore interface {
	SetRating(ctx context.Context, shopID string, average float64, count int) error
}

// PasswordHasher hashes and checks passwords.
type PasswordHasher interface {
	Hash(plain string) (string, error)
	Compare(hash string, plain string) bool
}

// TokenIssuer makes signed access tokens.
type TokenIssuer interface {
	Issue(userID string, role string) (token string, expiresAt time.Time, err error)
}
