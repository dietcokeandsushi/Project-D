package domain

import "time"

// ShopReview is the rating a customer gives after a finished repair job.
// One service request can have at most one review.
type ShopReview struct {
	ID         string
	ShopID     string
	RequestID  string
	CustomerID string
	// CustomerName is copied when the review is made, so the list needs no join.
	CustomerName string
	// Rating is 1 to 5 stars.
	Rating    int
	Comment   string
	CreatedAt time.Time
	UpdatedAt time.Time
}

// IsValidRating checks a star value from the client.
func IsValidRating(rating int) bool {
	return rating >= 1 && rating <= 5
}
