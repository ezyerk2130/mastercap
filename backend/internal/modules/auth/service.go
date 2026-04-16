package auth

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/pquerna/otp/totp"
	"github.com/redis/go-redis/v9"
	"github.com/rs/zerolog/log"
	"golang.org/x/crypto/bcrypt"

	"github.com/mastercap/backend/config"
	"github.com/mastercap/backend/internal/crypto"
	"github.com/mastercap/backend/internal/middleware"
	"github.com/mastercap/backend/internal/platform"
)

type Service struct {
	repo      *Repository
	pool      *pgxpool.Pool
	rdb       *redis.Client
	cfg       *config.Config
	encryptor *crypto.Encryptor
}

func NewService(pool *pgxpool.Pool, rdb *redis.Client, cfg *config.Config) *Service {
	enc, err := crypto.NewEncryptor(cfg.EncryptionKey)
	if err != nil {
		log.Fatal().Err(err).Msg("auth: failed to create encryptor")
	}

	return &Service{
		repo:      NewRepository(pool),
		pool:      pool,
		rdb:       rdb,
		cfg:       cfg,
		encryptor: enc,
	}
}

func (s *Service) Login(ctx context.Context, req LoginRequest, ip, userAgent string) (*LoginResponse, *platform.AppError) {
	var user *userRow
	var appErr *platform.AppError

	err := platform.WithUnscoped(ctx, s.pool, func(tx pgx.Tx) error {
		var err error
		user, err = s.repo.GetUserByEmail(ctx, tx, req.Email)
		if err != nil {
			if errors.Is(err, ErrUserNotFound) {
				// Constant-time comparison to prevent timing attacks on email enumeration
				bcrypt.CompareHashAndPassword([]byte("$2a$12$000000000000000000000000000000000000000000000000000000"), []byte(req.Password))
				appErr = platform.NewBadRequestError("invalid email or password")
				return nil
			}
			return err
		}

		if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
			appErr = platform.NewBadRequestError("invalid email or password")
			return nil
		}

		if err := s.repo.UpdateLastLogin(ctx, tx, user.ID); err != nil {
			log.Error().Err(err).Str("user_id", user.ID).Msg("failed to update last_login")
		}

		platform.WriteAuditLog(ctx, tx, platform.AuditEntry{
			OrgID:      derefStr(user.OrgID),
			UserID:     user.ID,
			Action:     "create",
			EntityType: "session",
			EntityID:   user.ID,
			IPAddress:  ip,
			UserAgent:  userAgent,
		})

		return nil
	})

	if err != nil {
		log.Error().Err(err).Msg("login: database error")
		return nil, platform.ErrInternal
	}
	if appErr != nil {
		return nil, appErr
	}

	// If MFA is enabled, return a partial response requiring MFA verification
	if user.MFAEnabled {
		return &LoginResponse{
			MFARequired: true,
			User:        toUserResponse(user),
		}, nil
	}

	return s.issueTokens(user)
}

func (s *Service) VerifyMFA(ctx context.Context, req MFAVerifyRequest, ip, userAgent string) (*LoginResponse, *platform.AppError) {
	var user *userRow

	err := platform.WithUnscoped(ctx, s.pool, func(tx pgx.Tx) error {
		var err error
		user, err = s.repo.GetUserByID(ctx, tx, req.UserID)
		return err
	})

	if err != nil {
		if errors.Is(err, ErrUserNotFound) {
			return nil, platform.NewBadRequestError("user not found")
		}
		log.Error().Err(err).Msg("mfa verify: database error")
		return nil, platform.ErrInternal
	}

	if !user.MFAEnabled || user.MFASecret == nil {
		return nil, platform.NewBadRequestError("MFA not enabled for this user")
	}

	// Decrypt the stored TOTP secret
	secret, err := s.encryptor.Decrypt(*user.MFASecret)
	if err != nil {
		log.Error().Err(err).Msg("mfa verify: failed to decrypt secret")
		return nil, platform.ErrInternal
	}

	if !totp.Validate(req.Code, secret) {
		return nil, platform.NewBadRequestError("invalid MFA code")
	}

	return s.issueTokens(user)
}

func (s *Service) RefreshToken(ctx context.Context, req RefreshRequest) (*TokenResponse, *platform.AppError) {
	// Parse and validate the refresh token
	claims, err := middleware.ParseRefreshToken(s.cfg, req.RefreshToken)
	if err != nil {
		return nil, &platform.AppError{Code: 401, Message: "invalid refresh token"}
	}

	userID := claims.Subject

	// Check if the refresh token has been revoked
	revoked, err := s.rdb.Exists(ctx, revokedTokenKey(req.RefreshToken)).Result()
	if err != nil {
		log.Error().Err(err).Msg("refresh: redis error checking revocation")
		return nil, platform.ErrInternal
	}
	if revoked > 0 {
		return nil, &platform.AppError{Code: 401, Message: "refresh token has been revoked"}
	}

	var user *userRow
	err = platform.WithUnscoped(ctx, s.pool, func(tx pgx.Tx) error {
		var err error
		user, err = s.repo.GetUserByID(ctx, tx, userID)
		return err
	})
	if err != nil {
		if errors.Is(err, ErrUserNotFound) {
			return nil, &platform.AppError{Code: 401, Message: "user not found"}
		}
		log.Error().Err(err).Msg("refresh: database error")
		return nil, platform.ErrInternal
	}

	// Revoke the old refresh token (token rotation)
	s.revokeRefreshToken(ctx, req.RefreshToken)

	// Issue new token pair
	jwtClaims := &middleware.JWTClaims{
		UserID:     user.ID,
		OrgID:      derefStr(user.OrgID),
		Email:      user.Email,
		Role:       user.Role,
		IsInternal: user.IsInternal,
	}

	accessToken, err := middleware.GenerateToken(s.cfg, jwtClaims)
	if err != nil {
		log.Error().Err(err).Msg("refresh: failed to generate access token")
		return nil, platform.ErrInternal
	}

	refreshToken, err := middleware.GenerateRefreshToken(s.cfg, user.ID)
	if err != nil {
		log.Error().Err(err).Msg("refresh: failed to generate refresh token")
		return nil, platform.ErrInternal
	}

	return &TokenResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}, nil
}

func (s *Service) Logout(ctx context.Context, refreshToken string) {
	if refreshToken != "" {
		s.revokeRefreshToken(ctx, refreshToken)
	}
}

func (s *Service) SetupMFA(ctx context.Context, userID string) (*MFASetupResponse, *platform.AppError) {
	var user *userRow

	err := platform.WithUnscoped(ctx, s.pool, func(tx pgx.Tx) error {
		var err error
		user, err = s.repo.GetUserByID(ctx, tx, userID)
		return err
	})
	if err != nil {
		return nil, platform.ErrInternal
	}

	key, err := totp.Generate(totp.GenerateOpts{
		Issuer:      "MasterCap",
		AccountName: user.Email,
	})
	if err != nil {
		log.Error().Err(err).Msg("mfa setup: failed to generate TOTP key")
		return nil, platform.ErrInternal
	}

	// Encrypt and store the secret
	encryptedSecret, err := s.encryptor.Encrypt(key.Secret())
	if err != nil {
		log.Error().Err(err).Msg("mfa setup: failed to encrypt secret")
		return nil, platform.ErrInternal
	}

	err = platform.WithUnscoped(ctx, s.pool, func(tx pgx.Tx) error {
		return s.repo.SetMFASecret(ctx, tx, userID, encryptedSecret)
	})
	if err != nil {
		log.Error().Err(err).Msg("mfa setup: failed to store secret")
		return nil, platform.ErrInternal
	}

	return &MFASetupResponse{
		Secret: key.Secret(),
		QRCode: key.URL(),
	}, nil
}

func (s *Service) EnableMFA(ctx context.Context, userID string, code string) *platform.AppError {
	var user *userRow

	err := platform.WithUnscoped(ctx, s.pool, func(tx pgx.Tx) error {
		var err error
		user, err = s.repo.GetUserByID(ctx, tx, userID)
		return err
	})
	if err != nil {
		return platform.ErrInternal
	}

	if user.MFASecret == nil {
		return platform.NewBadRequestError("run MFA setup first")
	}

	secret, err := s.encryptor.Decrypt(*user.MFASecret)
	if err != nil {
		return platform.ErrInternal
	}

	if !totp.Validate(code, secret) {
		return platform.NewBadRequestError("invalid MFA code — setup failed")
	}

	err = platform.WithUnscoped(ctx, s.pool, func(tx pgx.Tx) error {
		return s.repo.EnableMFA(ctx, tx, userID)
	})
	if err != nil {
		return platform.ErrInternal
	}

	return nil
}

func (s *Service) Register(ctx context.Context, req RegisterRequest, ip, userAgent string) (*RegisterResponse, *platform.AppError) {
	type regResult struct {
		user *userRow
		orgID string
		orgName string
	}

	result, err := platform.WithUnscopedResult(ctx, s.pool, func(tx pgx.Tx) (regResult, error) {
		// Check email uniqueness
		_, err := s.repo.GetUserByEmail(ctx, tx, req.Email)
		if err == nil {
			return regResult{}, fmt.Errorf("email_conflict")
		}
		if !errors.Is(err, ErrUserNotFound) {
			return regResult{}, err
		}

		// Hash password with bcrypt cost 12
		passwordHash, err := HashPassword(req.Password)
		if err != nil {
			return regResult{}, fmt.Errorf("hash password: %w", err)
		}

		// Create organization
		var orgID string
		err = tx.QueryRow(ctx,
			`INSERT INTO organizations (name, status, plan)
			 VALUES ($1, $2, $3) RETURNING id`,
			req.CompanyName, "pending", "free",
		).Scan(&orgID)
		if err != nil {
			return regResult{}, fmt.Errorf("create organization: %w", err)
		}

		// Encrypt phone if provided
		phone := req.Phone
		if phone != "" {
			encrypted, err := s.encryptor.Encrypt(phone)
			if err != nil {
				return regResult{}, fmt.Errorf("encrypt phone: %w", err)
			}
			phone = encrypted
		}

		// Create user
		userID, err := s.repo.CreateUser(ctx, tx, &orgID, req.Email, passwordHash, req.FullName, phone, "", "founder", false)
		if err != nil {
			return regResult{}, fmt.Errorf("create user: %w", err)
		}

		// Create onboarding case
		_, err = tx.Exec(ctx,
			`INSERT INTO onboarding_cases (org_id, stage) VALUES ($1, $2)`,
			orgID, "collection",
		)
		if err != nil {
			return regResult{}, fmt.Errorf("create onboarding case: %w", err)
		}

		// Audit log for organization creation
		platform.WriteAuditLog(ctx, tx, platform.AuditEntry{
			OrgID:      orgID,
			UserID:     userID,
			Action:     "create",
			EntityType: "organization",
			EntityID:   orgID,
			IPAddress:  ip,
			UserAgent:  userAgent,
		})

		// Audit log for user creation
		platform.WriteAuditLog(ctx, tx, platform.AuditEntry{
			OrgID:      orgID,
			UserID:     userID,
			Action:     "create",
			EntityType: "user",
			EntityID:   userID,
			IPAddress:  ip,
			UserAgent:  userAgent,
		})

		// Fetch the created user for token issuance
		user, err := s.repo.GetUserByID(ctx, tx, userID)
		if err != nil {
			return regResult{}, fmt.Errorf("fetch created user: %w", err)
		}

		return regResult{user: user, orgID: orgID, orgName: req.CompanyName}, nil
	})

	if err != nil {
		if err.Error() == "email_conflict" {
			return nil, platform.NewConflictError("a user with this email already exists")
		}
		log.Error().Err(err).Msg("register: database error")
		return nil, platform.ErrInternal
	}

	// Issue JWT tokens
	claims := &middleware.JWTClaims{
		UserID:     result.user.ID,
		OrgID:      result.orgID,
		Email:      result.user.Email,
		Role:       result.user.Role,
		IsInternal: result.user.IsInternal,
	}

	accessToken, err := middleware.GenerateToken(s.cfg, claims)
	if err != nil {
		log.Error().Err(err).Msg("register: failed to generate access token")
		return nil, platform.ErrInternal
	}

	refreshToken, err := middleware.GenerateRefreshToken(s.cfg, result.user.ID)
	if err != nil {
		log.Error().Err(err).Msg("register: failed to generate refresh token")
		return nil, platform.ErrInternal
	}

	resp := &RegisterResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		User:         toUserResponse(result.user),
	}
	resp.Organization.ID = result.orgID
	resp.Organization.Name = result.orgName

	return resp, nil
}

// --- helpers ---

func (s *Service) issueTokens(user *userRow) (*LoginResponse, *platform.AppError) {
	claims := &middleware.JWTClaims{
		UserID:     user.ID,
		OrgID:      derefStr(user.OrgID),
		Email:      user.Email,
		Role:       user.Role,
		IsInternal: user.IsInternal,
	}

	accessToken, err := middleware.GenerateToken(s.cfg, claims)
	if err != nil {
		log.Error().Err(err).Msg("login: failed to generate access token")
		return nil, platform.ErrInternal
	}

	refreshToken, err := middleware.GenerateRefreshToken(s.cfg, user.ID)
	if err != nil {
		log.Error().Err(err).Msg("login: failed to generate refresh token")
		return nil, platform.ErrInternal
	}

	return &LoginResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		User:         toUserResponse(user),
		MFARequired:  false,
	}, nil
}

func (s *Service) revokeRefreshToken(ctx context.Context, token string) {
	ttl := time.Duration(s.cfg.RefreshExpiryDays) * 24 * time.Hour
	if err := s.rdb.Set(ctx, revokedTokenKey(token), "1", ttl).Err(); err != nil {
		log.Error().Err(err).Msg("failed to revoke refresh token in Redis")
	}
}

func revokedTokenKey(token string) string {
	return fmt.Sprintf("revoked_rt:%s", token)
}

func toUserResponse(u *userRow) UserResponse {
	var lastLogin *string
	if u.LastLogin != nil {
		s := u.LastLogin.Format(time.RFC3339)
		lastLogin = &s
	}
	return UserResponse{
		ID:         u.ID,
		OrgID:      derefStr(u.OrgID),
		Email:      u.Email,
		FullName:   u.FullName,
		Role:       u.Role,
		IsInternal: u.IsInternal,
		MFAEnabled: u.MFAEnabled,
		LastLogin:  lastLogin,
		CreatedAt:  u.CreatedAt,
	}
}

func derefStr(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func (s *Service) GetCurrentUser(ctx context.Context, userID string) (*UserResponse, *platform.AppError) {
	var user *userRow

	err := platform.WithUnscoped(ctx, s.pool, func(tx pgx.Tx) error {
		var err error
		user, err = s.repo.GetUserByID(ctx, tx, userID)
		return err
	})
	if err != nil {
		if errors.Is(err, ErrUserNotFound) {
			return nil, platform.NewNotFoundError("user")
		}
		log.Error().Err(err).Msg("get current user: database error")
		return nil, platform.ErrInternal
	}

	resp := toUserResponse(user)
	return &resp, nil
}

// HashPassword hashes a password using bcrypt with cost 12.
func HashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), 12)
	if err != nil {
		return "", fmt.Errorf("hash password: %w", err)
	}
	return string(hash), nil
}
