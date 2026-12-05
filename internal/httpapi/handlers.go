package httpapi

import (
	"errors"
	"io"
	"mime"
	"net/http"
	"strings"

	"github.com/LennonKP/catioros/internal/app"
	"github.com/LennonKP/catioros/internal/domain"
)

func (s *Server) listAdoptions(w http.ResponseWriter, r *http.Request, _ domain.Member) {
	items, err := s.adoptions.List(r.Context())
	result(w, http.StatusOK, items, err)
}

func (s *Server) listAdopters(w http.ResponseWriter, r *http.Request, _ domain.Member) {
	items, err := s.adoptions.Adopters(r.Context())
	result(w, http.StatusOK, items, err)
}

func (s *Server) listContracts(w http.ResponseWriter, r *http.Request, _ domain.Member) {
	items, err := s.adoptions.Contracts(r.Context())
	result(w, http.StatusOK, items, err)
}

func (s *Server) createAdoption(w http.ResponseWriter, r *http.Request, _ domain.Member) {
	var input app.AdoptionInput
	if !decode(w, r, &input) {
		return
	}
	invite, err := s.adoptions.Create(r.Context(), input)
	result(w, http.StatusCreated, invite, err)
}

func (s *Server) renewAdopterInvite(w http.ResponseWriter, r *http.Request, _ domain.Member) {
	invite, err := s.adoptions.RenewInvite(r.Context(), r.PathValue("id"))
	result(w, http.StatusCreated, invite, err)
}

func (s *Server) revokeAdopterInvite(w http.ResponseWriter, r *http.Request, _ domain.Member) {
	result(w, http.StatusNoContent, nil, s.adoptions.RevokeInvite(r.Context(), r.PathValue("id")))
}

func (s *Server) listTeam(w http.ResponseWriter, r *http.Request, _ domain.Member) {
	members, err := s.team.Members(r.Context())
	if err != nil {
		failure(w, err)
		return
	}
	invitations, err := s.team.Invitations(r.Context())
	result(w, http.StatusOK, map[string]any{"members": members, "invitations": invitations}, err)
}

func (s *Server) createTeamInvite(w http.ResponseWriter, r *http.Request, actor domain.Member) {
	var input struct {
		Email string `json:"email"`
		Role  string `json:"role"`
	}
	if !decode(w, r, &input) {
		return
	}
	invite, token, err := s.team.Invite(r.Context(), actor.Email, input.Email, input.Role)
	result(w, http.StatusCreated, map[string]any{"invitation": invite, "token": token}, err)
}

func (s *Server) revokeTeamInvite(w http.ResponseWriter, r *http.Request, _ domain.Member) {
	result(w, http.StatusNoContent, nil, s.team.Revoke(r.Context(), r.PathValue("id")))
}

func (s *Server) acceptTeamInvite(w http.ResponseWriter, r *http.Request) {
	email, err := s.auth.Identity(r)
	if errors.Is(err, domain.ErrNotFound) {
		problem(w, http.StatusUnauthorized, "Entre com o e-mail convidado.")
		return
	}
	if err != nil {
		failure(w, err)
		return
	}
	var input struct {
		Token string `json:"token"`
	}
	if !decode(w, r, &input) {
		return
	}
	result(w, http.StatusNoContent, nil, s.team.Accept(r.Context(), email, input.Token))
}

func (s *Server) listTasks(w http.ResponseWriter, r *http.Request, _ domain.Member) {
	tasks, err := s.followUp.Tasks(r.Context())
	result(w, http.StatusOK, tasks, err)
}

func (s *Server) getTask(w http.ResponseWriter, r *http.Request, _ domain.Member) {
	task, err := s.followUp.Task(r.Context(), r.PathValue("id"))
	result(w, http.StatusOK, task, err)
}

func (s *Server) reviewTask(w http.ResponseWriter, r *http.Request, member domain.Member) {
	var input struct {
		EvidenceID string `json:"evidenceId"`
		Decision   string `json:"decision"`
		Reason     string `json:"reason"`
	}
	if !decode(w, r, &input) {
		return
	}
	result(w, http.StatusNoContent, nil, s.followUp.Review(r.Context(), r.PathValue("id"), input.EvidenceID, member.Email, input.Decision, input.Reason))
}

func (s *Server) downloadEvidence(w http.ResponseWriter, r *http.Request, _ domain.Member) {
	evidence, file, err := s.followUp.File(r.Context(), r.PathValue("id"))
	if err != nil {
		failure(w, err)
		return
	}
	defer file.Close()
	w.Header().Set("Content-Type", evidence.ContentType)
	w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": evidence.Name}))
	_, _ = io.Copy(w, file)
}

func bearer(r *http.Request) string {
	token, found := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	if !found || len(token) != 43 {
		return ""
	}
	return token
}

func (s *Server) portal(w http.ResponseWriter, r *http.Request) {
	token := bearer(r)
	if token == "" {
		failure(w, domain.ErrNotFound)
		return
	}
	dog, tasks, err := s.adoptions.Portal(r.Context(), token)
	for index := range tasks {
		tasks[index].AdoptionID = ""
		tasks[index].Dog = ""
	}
	result(w, http.StatusOK, map[string]any{"dog": dog, "tasks": tasks}, err)
}

func (s *Server) uploadEvidence(w http.ResponseWriter, r *http.Request) {
	token := bearer(r)
	if token == "" {
		failure(w, domain.ErrNotFound)
		return
	}
	upload, err := s.followUp.PrepareUpload(r.Context(), r.PathValue("id"), token)
	if err != nil {
		failure(w, err)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, app.MaxEvidenceBytes+(64<<10))
	reader, err := r.MultipartReader()
	if err != nil {
		problem(w, http.StatusBadRequest, "Selecione o arquivo a enviar.")
		return
	}
	part, err := reader.NextPart()
	if err != nil || part.FormName() != "file" || part.FileName() == "" {
		problem(w, http.StatusBadRequest, "Selecione o arquivo a enviar.")
		return
	}
	defer part.Close()
	data, err := io.ReadAll(io.LimitReader(part, app.MaxEvidenceBytes+1))
	if err != nil || len(data) > app.MaxEvidenceBytes {
		problem(w, http.StatusRequestEntityTooLarge, "O arquivo ultrapassa 10 MB.")
		return
	}
	result(w, http.StatusNoContent, nil, s.followUp.Submit(r.Context(), upload, part.FileName(), data))
}
