package app

import (
	"context"
	"fmt"
	"net/mail"
	"strings"
	"time"

	"github.com/LennonKP/catioros/internal/domain"
)

type TeamRepository interface {
	Member(context.Context, string) (domain.Member, error)
	Members(context.Context) ([]domain.Member, error)
	Invitations(context.Context) ([]domain.Invitation, error)
	CreateInvitation(context.Context, string, string, string, []byte, time.Time) (domain.Invitation, error)
	AcceptInvitation(context.Context, string, []byte) error
	RevokeInvitation(context.Context, string) error
	CreateSession(context.Context, string, string, []byte, time.Time) error
	SessionEmail(context.Context, []byte, bool) (string, error)
	DeleteSession(context.Context, []byte) error
}

type Team struct {
	repo TeamRepository
	now  func() time.Time
}

func NewTeam(repo TeamRepository, now func() time.Time) *Team {
	return &Team{repo: repo, now: now}
}

func (s *Team) Invite(ctx context.Context, actor, email, role string) (domain.Invitation, string, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	address, err := mail.ParseAddress(email)
	if err != nil || address.Address != email || len(email) > 254 || (role != domain.Admin && role != domain.Collaborator) {
		return domain.Invitation{}, "", fmt.Errorf("%w: informe um e-mail e um papel válido", domain.ErrInvalid)
	}
	token, hash := NewToken()
	invite, err := s.repo.CreateInvitation(ctx, actor, email, role, hash, s.now().AddDate(0, 0, 7))
	return invite, token, err
}

func (s *Team) Accept(ctx context.Context, email, token string) error {
	return s.repo.AcceptInvitation(ctx, email, TokenHash(token))
}

func (s *Team) Member(ctx context.Context, email string) (domain.Member, error) {
	return s.repo.Member(ctx, email)
}

func (s *Team) Members(ctx context.Context) ([]domain.Member, error) {
	return s.repo.Members(ctx)
}

func (s *Team) Invitations(ctx context.Context) ([]domain.Invitation, error) {
	return s.repo.Invitations(ctx)
}

func (s *Team) Revoke(ctx context.Context, id string) error {
	return s.repo.RevokeInvitation(ctx, id)
}

func (s *Team) StartSession(ctx context.Context, email, googleSubject string) (string, error) {
	token, hash := NewToken()
	err := s.repo.CreateSession(ctx, strings.ToLower(strings.TrimSpace(email)), googleSubject, hash, s.now().Add(12*time.Hour))
	return token, err
}

func (s *Team) Session(ctx context.Context, token string, local bool) (string, error) {
	return s.repo.SessionEmail(ctx, TokenHash(token), local)
}

func (s *Team) Logout(ctx context.Context, token string) error {
	return s.repo.DeleteSession(ctx, TokenHash(token))
}
