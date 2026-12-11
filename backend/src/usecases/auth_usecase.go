package usecases

import (
	"context"
	"errors"
	"regexp"
	"strings"
	"time"

	"vehicleassist/src/domain"
)

var emailPattern = regexp.MustCompile(`^[^@\s]+@[^@\s]+\.[^@\s]+$`)

// AuthUsecase handles register, login and profile reads.
type AuthUsecase struct {
	users  domain.UserRepository
	hasher domain.PasswordHasher
	tokens domain.TokenIssuer
}

// NewAuthUsecase builds the usecase.
func NewAuthUsecase(users domain.UserRepository, hasher domain.PasswordHasher, tokens domain.TokenIssuer) *AuthUsecase {
	return &AuthUsecase{users: users, hasher: hasher, tokens: tokens}
}

// RegisterInput is the data of a new account.
type RegisterInput struct {
	Email    string
	Password string
	FullName string
	Phone    string
	Role     string
}

// LoginResult has the token and the logged-in user.
type LoginResult struct {
	Token     string
	ExpiresAt time.Time
	User      *domain.User
}

// Register creates a customer or shop owner account.
func (u *AuthUsecase) Register(ctx context.Context, in RegisterInput) (*domain.User, error) {
	email := strings.ToLower(strings.TrimSpace(in.Email))
	fullName := strings.TrimSpace(in.FullName)
	phone := strings.TrimSpace(in.Phone)

	role := domain.Role(strings.TrimSpace(in.Role))
	if role == "" {
		role = domain.RoleCustomer
	}

	validation := domain.NewValidationError()
	if !emailPattern.MatchString(email) {
		validation.Add("email", "รูปแบบอีเมลไม่ถูกต้อง")
	}
	if len(in.Password) < 8 {
		validation.Add("password", "รหัสผ่านต้องมีอย่างน้อย 8 ตัวอักษร")
	}
	if fullName == "" {
		validation.Add("fullName", "กรุณากรอกชื่อ-นามสกุล")
	}
	if phone != "" && len(phone) < 9 {
		validation.Add("phone", "เบอร์โทรศัพท์ไม่ถูกต้อง")
	}
	if role != domain.RoleCustomer && role != domain.RoleShopOwner {
		validation.Add("role", "สมัครได้เฉพาะ customer หรือ shopOwner")
	}
	if validation.Any() {
		return nil, validation
	}

	existing, err := u.users.FindByEmail(ctx, email)
	if err == nil && existing != nil {
		return nil, domain.ErrEmailTaken
	}
	if err != nil && !errors.Is(err, domain.ErrNotFound) {
		return nil, err
	}

	hash, err := u.hasher.Hash(in.Password)
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	user := &domain.User{
		Email:        email,
		PasswordHash: hash,
		FullName:     fullName,
		Phone:        phone,
		Role:         role,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	if err := u.users.Create(ctx, user); err != nil {
		return nil, err
	}
	return user, nil
}

// Login checks the credentials and issues a token.
func (u *AuthUsecase) Login(ctx context.Context, email string, password string) (*LoginResult, error) {
	validation := domain.NewValidationError()
	if strings.TrimSpace(email) == "" {
		validation.Add("email", "กรุณากรอกอีเมล")
	}
	if strings.TrimSpace(password) == "" {
		validation.Add("password", "กรุณากรอกรหัสผ่าน")
	}
	if validation.Any() {
		return nil, validation
	}

	user, err := u.users.FindByEmail(ctx, strings.ToLower(strings.TrimSpace(email)))
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return nil, domain.ErrInvalidCredentials
		}
		return nil, err
	}
	if !u.hasher.Compare(user.PasswordHash, password) {
		return nil, domain.ErrInvalidCredentials
	}

	token, expiresAt, err := u.tokens.Issue(user.ID, string(user.Role))
	if err != nil {
		return nil, err
	}
	return &LoginResult{Token: token, ExpiresAt: expiresAt, User: user}, nil
}

// Me returns the logged-in user.
func (u *AuthUsecase) Me(ctx context.Context, userID string) (*domain.User, error) {
	return u.users.FindByID(ctx, userID)
}
