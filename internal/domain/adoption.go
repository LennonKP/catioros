package domain

import (
	"errors"
	"fmt"
	"time"
)

var (
	ErrInvalid   = errors.New("dados inválidos")
	ErrNotFound  = errors.New("registro não encontrado")
	ErrConflict  = errors.New("a operação conflita com o estado atual")
	ErrForbidden = errors.New("acesso não autorizado")
)

const (
	Photo   = "photo"
	Vaccine = "vaccine"
	Pending = "pending"
	Review  = "review"
	Done    = "approved"
)

type ContractVersion struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	PhotoSpec   string `json:"-"`
	PhotoWeeks  int    `json:"photoWeeks"`
	PhotoCount  int    `json:"photoCount"`
	VaccineSpec string `json:"-"`
}

type Adopter struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Phone string `json:"phone"`
}

type Adoption struct {
	ID         string  `json:"id"`
	Dog        string  `json:"dog"`
	Adopter    Adopter `json:"adopter"`
	AdoptedOn  string  `json:"adoptedOn"`
	ContractID string  `json:"contractId"`
	Invite     string  `json:"inviteStatus"`
}

type Task struct {
	ID         string `json:"id"`
	AdoptionID string `json:"adoptionId,omitempty"`
	Dog        string `json:"dog,omitempty"`
	Kind       string `json:"kind"`
	Label      string `json:"label"`
	DueOn      string `json:"dueOn"`
	Status     string `json:"status"`
	Reason     string `json:"reason,omitempty"`
}

type Evidence struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Status      string `json:"status"`
	Reason      string `json:"reason,omitempty"`
	ObjectKey   string `json:"-"`
	ContentType string `json:"-"`
}

type TaskDetail struct {
	Task
	Evidence []Evidence `json:"evidence"`
}

type Obligation struct {
	Kind, Label, Occurrence, Specification string
	DueOn                                  time.Time
}

type AdoptionFacts struct {
	AdoptedOn time.Time
	Vaccines  []VaccineDose
}

type VaccineDose struct {
	Label string
	DueOn time.Time
}

// Specification derives obligations from the facts of one adoption.
type Specification interface {
	Evaluate(AdoptionFacts) []Obligation
}

type WeeklyPhotos struct {
	Weeks int
	Count int
}

func (rule WeeklyPhotos) Evaluate(facts AdoptionFacts) []Obligation {
	result := make([]Obligation, 0, rule.Count)
	for cycle := 1; cycle <= rule.Count; cycle++ {
		result = append(result, Obligation{
			Kind: Photo, Label: "Foto de acompanhamento",
			Occurrence: fmt.Sprint(cycle), Specification: "weekly-photo/v1",
			DueOn: facts.AdoptedOn.AddDate(0, 0, cycle*rule.Weeks*7),
		})
	}
	return result
}

type ScheduledVaccines struct{}

func (ScheduledVaccines) Evaluate(facts AdoptionFacts) []Obligation {
	result := make([]Obligation, 0, len(facts.Vaccines))
	for index, dose := range facts.Vaccines {
		result = append(result, Obligation{
			Kind: Vaccine, Label: dose.Label, Occurrence: fmt.Sprint(index + 1),
			Specification: "scheduled-vaccine/v1", DueOn: dose.DueOn,
		})
	}
	return result
}

func (version ContractVersion) Specifications() ([]Specification, error) {
	if version.PhotoSpec != "weekly-photo/v1" || version.VaccineSpec != "scheduled-vaccine/v1" ||
		version.PhotoWeeks < 1 || version.PhotoCount < 1 {
		return nil, errors.New("versão do termo contém uma specification desconhecida")
	}
	return []Specification{WeeklyPhotos{Weeks: version.PhotoWeeks, Count: version.PhotoCount}, ScheduledVaccines{}}, nil
}
