package app

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/LennonKP/catioros/internal/domain"
)

type AdoptionRepository interface {
	Contracts(context.Context) ([]domain.ContractVersion, error)
	Contract(context.Context, string) (domain.ContractVersion, error)
	Adopters(context.Context) ([]domain.Adopter, error)
	Adoptions(context.Context) ([]domain.Adoption, error)
	CreateAdoption(context.Context, domain.Adoption, []domain.Obligation, []byte, time.Time) (domain.Adoption, error)
	ReplaceAdopterInvite(context.Context, string, []byte, time.Time) (domain.Adoption, error)
	RevokeAdopterInvite(context.Context, string) error
	AdoptionForInvite(context.Context, []byte) (domain.Adoption, error)
	Tasks(context.Context, string) ([]domain.Task, error)
}

type Adoptions struct {
	repo AdoptionRepository
	now  func() time.Time
}

func NewAdoptions(repo AdoptionRepository, now func() time.Time) *Adoptions {
	return &Adoptions{repo: repo, now: now}
}

type DoseInput struct {
	Label string `json:"label"`
	DueOn string `json:"dueOn"`
}

type AdoptionInput struct {
	Dog         string      `json:"dog"`
	AdoptedOn   string      `json:"adoptedOn"`
	ContractID  string      `json:"contractId"`
	AdopterID   string      `json:"adopterId"`
	AdopterName string      `json:"adopterName"`
	Phone       string      `json:"phone"`
	Vaccines    []DoseInput `json:"vaccines"`
}

type AdoptionInvite struct {
	Adoption domain.Adoption `json:"adoption"`
	Token    string          `json:"token"`
}

var digits = regexp.MustCompile(`^[1-9][0-9]{9,14}$`)

func normalizePhone(value string) (string, bool) {
	phone := strings.NewReplacer(" ", "", "-", "", "(", "", ")", "").Replace(strings.TrimSpace(value))
	if international, explicit := strings.CutPrefix(phone, "+"); explicit {
		return international, digits.MatchString(international)
	}
	if (len(phone) != 10 && len(phone) != 11) || !digits.MatchString(phone) {
		return "", false
	}
	return "55" + phone, true
}

func (s *Adoptions) Create(ctx context.Context, input AdoptionInput) (AdoptionInvite, error) {
	adoptedOn, err := time.Parse(time.DateOnly, input.AdoptedOn)
	dog := strings.TrimSpace(input.Dog)
	if err != nil || adoptedOn.Year() < 1 || dog == "" || len(dog) > 120 || len(input.Vaccines) > 20 || input.ContractID == "" {
		return AdoptionInvite{}, fmt.Errorf("%w: informe o cão, a data de adoção e a versão do termo", domain.ErrInvalid)
	}
	adopter := domain.Adopter{ID: input.AdopterID}
	if adopter.ID == "" {
		adopter.Name = strings.TrimSpace(input.AdopterName)
		phone, valid := normalizePhone(input.Phone)
		if adopter.Name == "" || len(adopter.Name) > 120 || !valid {
			return AdoptionInvite{}, fmt.Errorf("%w: informe o nome e um telefone com DDD no Brasil ou com + e o código do país", domain.ErrInvalid)
		}
		adopter.Phone = phone
	}
	facts := domain.AdoptionFacts{AdoptedOn: adoptedOn}
	for _, input := range input.Vaccines {
		dueOn, err := time.Parse(time.DateOnly, input.DueOn)
		label := strings.TrimSpace(input.Label)
		if err != nil || dueOn.Year() < 1 || label == "" || len(label) > 120 {
			return AdoptionInvite{}, fmt.Errorf("%w: cada dose precisa de nome e data prevista", domain.ErrInvalid)
		}
		facts.Vaccines = append(facts.Vaccines, domain.VaccineDose{Label: label, DueOn: dueOn})
	}
	version, err := s.repo.Contract(ctx, input.ContractID)
	if err != nil {
		return AdoptionInvite{}, err
	}
	specifications, err := version.Specifications()
	if err != nil {
		return AdoptionInvite{}, err
	}
	var obligations []domain.Obligation
	for _, spec := range specifications {
		obligations = append(obligations, spec.Evaluate(facts)...)
	}
	token, hash := NewToken()
	adoption, err := s.repo.CreateAdoption(ctx, domain.Adoption{
		Dog: dog, AdoptedOn: input.AdoptedOn, ContractID: version.ID, Adopter: adopter,
	}, obligations, hash, s.now().AddDate(0, 0, 180))
	return AdoptionInvite{Adoption: adoption, Token: token}, err
}

func (s *Adoptions) RenewInvite(ctx context.Context, id string) (AdoptionInvite, error) {
	token, hash := NewToken()
	adoption, err := s.repo.ReplaceAdopterInvite(ctx, id, hash, s.now().AddDate(0, 0, 180))
	return AdoptionInvite{Adoption: adoption, Token: token}, err
}

func (s *Adoptions) RevokeInvite(ctx context.Context, id string) error {
	return s.repo.RevokeAdopterInvite(ctx, id)
}

func (s *Adoptions) Portal(ctx context.Context, token string) (string, []domain.Task, error) {
	adoption, err := s.repo.AdoptionForInvite(ctx, TokenHash(token))
	if err != nil {
		return "", nil, err
	}
	tasks, err := s.repo.Tasks(ctx, adoption.ID)
	return adoption.Dog, tasks, err
}

func (s *Adoptions) List(ctx context.Context) ([]domain.Adoption, error) {
	return s.repo.Adoptions(ctx)
}

func (s *Adoptions) Adopters(ctx context.Context) ([]domain.Adopter, error) {
	return s.repo.Adopters(ctx)
}

func (s *Adoptions) Contracts(ctx context.Context) ([]domain.ContractVersion, error) {
	return s.repo.Contracts(ctx)
}

func NewToken() (string, []byte) {
	var entropy [32]byte
	rand.Read(entropy[:])
	token := base64.RawURLEncoding.EncodeToString(entropy[:])
	return token, TokenHash(token)
}

func TokenHash(token string) []byte {
	hash := sha256.Sum256([]byte(token))
	return hash[:]
}
