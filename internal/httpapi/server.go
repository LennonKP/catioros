package httpapi

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"os"
	"path"
	"strings"

	"github.com/LennonKP/catioros/internal/app"
	"github.com/LennonKP/catioros/internal/domain"
)

type Server struct {
	adoptions *app.Adoptions
	followUp  *app.FollowUp
	team      *app.Team
	auth      *Auth
	webDir    string
}

func New(adoptions *app.Adoptions, followUp *app.FollowUp, team *app.Team, auth *Auth, webDir string) http.Handler {
	s := &Server{adoptions: adoptions, followUp: followUp, team: team, auth: auth, webDir: webDir}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) })
	mux.HandleFunc("GET /auth/login", auth.Login)
	mux.HandleFunc("GET /auth/callback", auth.Callback)
	mux.HandleFunc("POST /auth/logout", auth.Logout)
	if auth.devEmail != "" {
		mux.HandleFunc("POST /auth/local", auth.Local)
	}
	mux.HandleFunc("GET /api/me", s.me)
	mux.HandleFunc("GET /api/adoptions", s.staff(s.listAdoptions))
	mux.HandleFunc("POST /api/adoptions", s.staff(s.createAdoption))
	mux.HandleFunc("GET /api/adopters", s.staff(s.listAdopters))
	mux.HandleFunc("GET /api/contracts", s.staff(s.listContracts))
	mux.HandleFunc("POST /api/adoptions/{id}/invite", s.staff(s.renewAdopterInvite))
	mux.HandleFunc("DELETE /api/adoptions/{id}/invite", s.staff(s.revokeAdopterInvite))
	mux.HandleFunc("GET /api/team", s.admin(s.listTeam))
	mux.HandleFunc("POST /api/team/invitations", s.admin(s.createTeamInvite))
	mux.HandleFunc("DELETE /api/team/invitations/{id}", s.admin(s.revokeTeamInvite))
	mux.HandleFunc("POST /api/team/accept", s.acceptTeamInvite)
	mux.HandleFunc("GET /api/tasks", s.staff(s.listTasks))
	mux.HandleFunc("GET /api/tasks/{id}", s.staff(s.getTask))
	mux.HandleFunc("POST /api/tasks/{id}/review", s.staff(s.reviewTask))
	mux.HandleFunc("GET /api/evidence/{id}", s.staff(s.downloadEvidence))
	mux.HandleFunc("GET /api/portal", s.portal)
	mux.HandleFunc("POST /api/portal/tasks/{id}/evidence", s.uploadEvidence)
	mux.HandleFunc("GET /", s.web)
	protected := http.NewCrossOriginProtection().Handler(mux)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		if strings.HasPrefix(r.URL.Path, "/api/") || strings.HasPrefix(r.URL.Path, "/auth/") {
			w.Header().Set("Cache-Control", "no-store")
		}
		protected.ServeHTTP(w, r)
	})
}

type memberHandler func(http.ResponseWriter, *http.Request, domain.Member)

func (s *Server) staff(next memberHandler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		email, err := s.auth.Identity(r)
		if err != nil {
			if errors.Is(err, domain.ErrNotFound) {
				problem(w, http.StatusUnauthorized, "Entre para continuar.")
			} else {
				failure(w, err)
			}
			return
		}
		member, err := s.team.Member(r.Context(), email)
		if errors.Is(err, domain.ErrNotFound) {
			failure(w, domain.ErrForbidden)
			return
		}
		if err != nil {
			failure(w, err)
			return
		}
		next(w, r, member)
	}
}

func (s *Server) admin(next memberHandler) http.HandlerFunc {
	return s.staff(func(w http.ResponseWriter, r *http.Request, member domain.Member) {
		if member.Role != domain.Admin {
			failure(w, domain.ErrForbidden)
			return
		}
		next(w, r, member)
	})
}

func (s *Server) me(w http.ResponseWriter, r *http.Request) {
	email, err := s.auth.Identity(r)
	if errors.Is(err, domain.ErrNotFound) {
		respond(w, http.StatusOK, map[string]any{"signedIn": false, "localLogin": s.auth.devEmail != ""})
		return
	}
	if err != nil {
		failure(w, err)
		return
	}
	member, err := s.team.Member(r.Context(), email)
	if err != nil && !errors.Is(err, domain.ErrNotFound) {
		failure(w, err)
		return
	}
	respond(w, http.StatusOK, map[string]any{"signedIn": true, "email": email, "role": member.Role, "localLogin": s.auth.devEmail != ""})
}

func (s *Server) web(w http.ResponseWriter, r *http.Request) {
	requestPath := r.URL.Path
	if strings.HasPrefix(requestPath, "/assets/") {
		http.ServeFile(w, r, path.Join(s.webDir, requestPath))
		return
	}
	if strings.HasPrefix(requestPath, "/api/") || strings.HasPrefix(requestPath, "/auth/") {
		http.NotFound(w, r)
		return
	}
	switch requestPath {
	case "/", "/agenda", "/adocoes", "/equipe", "/equipe/aceitar", "/adotante":
	default:
		http.NotFound(w, r)
		return
	}
	index := path.Join(s.webDir, "index.html")
	if _, err := os.Stat(index); err != nil {
		http.Error(w, "Frontend indisponível. Execute pnpm --dir web build.", http.StatusServiceUnavailable)
		return
	}
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data: blob:; object-src 'none'; base-uri 'none'; frame-ancestors 'none'; form-action 'self'")
	http.ServeFile(w, r, index)
}

func decode(w http.ResponseWriter, r *http.Request, value any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if decoder.Decode(value) != nil || decoder.Decode(new(any)) != io.EOF {
		problem(w, http.StatusBadRequest, "Corpo da requisição inválido.")
		return false
	}
	return true
}

func respond(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func result(w http.ResponseWriter, status int, value any, err error) {
	if err != nil {
		failure(w, err)
		return
	}
	if status == http.StatusNoContent {
		w.WriteHeader(status)
		return
	}
	respond(w, status, value)
}

func problem(w http.ResponseWriter, status int, message string) {
	respond(w, status, map[string]string{"error": message})
}

func failure(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, domain.ErrNotFound):
		problem(w, http.StatusNotFound, "Registro ou convite indisponível.")
	case errors.Is(err, domain.ErrInvalid):
		problem(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, domain.ErrConflict):
		problem(w, http.StatusConflict, "O registro já existe ou mudou. Atualize a página e confira o estado.")
	case errors.Is(err, domain.ErrForbidden):
		problem(w, http.StatusForbidden, "Você não tem acesso a esta ação.")
	default:
		slog.Error("falha na requisição", "error", err)
		problem(w, http.StatusInternalServerError, "Falha ao concluir a operação.")
	}
}
