package domain

import "time"

// QuoteStatus is where a repair quote stands.
type QuoteStatus string

const (
	// QuotePending waits for the customer to approve or reject it.
	QuotePending QuoteStatus = "pending"
	// QuoteAccepted means the customer approved the repair.
	QuoteAccepted QuoteStatus = "accepted"
	// QuoteRejected means the customer refused the repair.
	QuoteRejected QuoteStatus = "rejected"
)

// QuoteItem is one line of a repair quote.
type QuoteItem struct {
	Name  string
	Price int
}

// ServiceQuote is the price a shop offers for one request.
type ServiceQuote struct {
	ID         string
	RequestID  string
	ShopID     string
	CustomerID string
	Items      []QuoteItem
	Total      int
	Note       string
	Status     QuoteStatus
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

// ServiceRequestImage is a photo attached to a request.
type ServiceRequestImage struct {
	ID string
	// FileName is the stored file name. The API path is built by the handler.
	FileName   string
	UploadedBy string
	At         time.Time
}

// ImageStore keeps the uploaded photos.
type ImageStore interface {
	// Save stores the bytes and returns the stored file name.
	Save(data []byte, extension string) (name string, err error)
}
