package httpapi

import (
	"context"
	"crypto/subtle"
	"errors"
	"net"
	"net/http"
	"strings"

	"github.com/LennonKP/catioros/internal/app"
	"github.com/LennonKP/catioros/internal/domain"
	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"
)

const sessionCookie = "catioros_session"
const flowCookie = "catioros_oauth"

type Auth struct {
	team             *app.Team
	oauth            oauth2.Config
	verifier         *oidc.IDTokenVerifier
	secure           bool
	devEmail         string
	originProtection *http.CrossOriginProtection
}

func NewAuth(ctx context.Context, team *app.Team, baseURL, clientID, clientSecret, devEmail string) (*Auth, error) {
	originProtection := http.NewCrossOriginProtection()
	if err := originProtection.AddTrustedOrigin(baseURL); err != nil {
		return nil, err
	}
	auth := &Auth{team: team, secure: strings.HasPrefix(baseURL, "https://"), devEmail: devEmail, originProtection: originProtection}
	if devEmail != "" {
		return auth, nil
	}
	if clientID == "" || clientSecret == "" {
		return nil, errors.New("configure GOOGLE_CLIENT_ID e GOOGLE_CLIENT_SECRET")
	}
	provider, err := oidc.NewProvider(ctx, "https://accounts.google.com")
	if err != nil {
		return nil, err
	}
	auth.oauth = oauth2.Config{ClientID: clientID, ClientSecret: clientSecret, Endpoint: provider.Endpoint(),
		RedirectURL: baseURL + "/auth/callback", Scopes: []string{oidc.ScopeOpenID, "email"}}
	auth.verifier = provider.Verifier(&oidc.Config{ClientID: clientID})
	return auth, nil
}

func (a *Auth) cookie(w http.ResponseWriter, name, value string, maxAge int) {
	http.SetCookie(w, &http.Cookie{Name: a.cookieName(name), Value: value, Path: "/", MaxAge: maxAge,
		Secure: a.secure, HttpOnly: true, SameSite: http.SameSiteLaxMode})
}

func (a *Auth) cookieName(name string) string {
	if a.secure {
		return "__Host-" + name
	}
	return name
}

func (a *Auth) Identity(r *http.Request) (string, error) {
	cookie, err := r.Cookie(a.cookieName(sessionCookie))
	if err != nil {
		return "", domain.ErrNotFound
	}
	return a.team.Session(r.Context(), cookie.Value, a.devEmail != "")
}

func (a *Auth) Login(w http.ResponseWriter, r *http.Request) {
	if a.verifier == nil {
		http.NotFound(w, r)
		return
	}
	state, _ := app.NewToken()
	nonce, _ := app.NewToken()
	verifier := oauth2.GenerateVerifier()
	a.cookie(w, flowCookie, strings.Join([]string{state, nonce, verifier}, "."), 600)
	http.Redirect(w, r, a.oauth.AuthCodeURL(state, oidc.Nonce(nonce), oauth2.S256ChallengeOption(verifier)), http.StatusFound)
}

func (a *Auth) Callback(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie(a.cookieName(flowCookie))
	a.cookie(w, flowCookie, "", -1)
	if a.verifier == nil || err != nil {
		problem(w, http.StatusBadRequest, "Inicie o login novamente.")
		return
	}
	parts := strings.Split(cookie.Value, ".")
	if len(parts) != 3 || subtle.ConstantTimeCompare([]byte(parts[0]), []byte(r.URL.Query().Get("state"))) != 1 {
		problem(w, http.StatusBadRequest, "Inicie o login novamente.")
		return
	}
	token, err := a.oauth.Exchange(r.Context(), r.URL.Query().Get("code"), oauth2.VerifierOption(parts[2]))
	if err != nil {
		problem(w, http.StatusUnauthorized, "O Google não confirmou o login.")
		return
	}
	raw, _ := token.Extra("id_token").(string)
	id, err := a.verifier.Verify(r.Context(), raw)
	if err != nil || id.Nonce != parts[1] {
		problem(w, http.StatusUnauthorized, "O Google não confirmou o login.")
		return
	}
	var claims struct {
		Email        string `json:"email"`
		Verified     bool   `json:"email_verified"`
		HostedDomain string `json:"hd"`
	}
	if err := id.Claims(&claims); err != nil || !claims.Verified || !googleOwnsEmail(claims.Email, claims.HostedDomain) || id.Subject == "" {
		problem(w, http.StatusUnauthorized, "Use Gmail ou Google Workspace com e-mail verificado.")
		return
	}
	if err := a.start(w, r, claims.Email, id.Subject); err != nil {
		failure(w, err)
		return
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func googleOwnsEmail(email, hostedDomain string) bool {
	return email != "" && (strings.HasSuffix(strings.ToLower(email), "@gmail.com") || hostedDomain != "")
}

func (a *Auth) Local(w http.ResponseWriter, r *http.Request) {
	host, _, err := net.SplitHostPort(r.Host)
	if err != nil {
		host = r.Host
	}
	if a.devEmail == "" || (host != "localhost" && !net.ParseIP(strings.Trim(host, "[]")).IsLoopback()) {
		http.NotFound(w, r)
		return
	}
	result(w, http.StatusNoContent, nil, a.start(w, r, a.devEmail, ""))
}

func (a *Auth) start(w http.ResponseWriter, r *http.Request, email, subject string) error {
	token, err := a.team.StartSession(r.Context(), email, subject)
	if err != nil {
		return err
	}
	a.cookie(w, sessionCookie, token, 43200)
	return nil
}

func (a *Auth) Logout(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie(a.cookieName(sessionCookie)); err == nil {
		if err := a.team.Logout(r.Context(), cookie.Value); err != nil {
			failure(w, err)
			return
		}
	}
	a.cookie(w, sessionCookie, "", -1)
	w.WriteHeader(http.StatusNoContent)
}
