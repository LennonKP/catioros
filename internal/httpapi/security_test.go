package httpapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/LennonKP/catioros/internal/app"
	"github.com/LennonKP/catioros/internal/domain"
)

type deniedUpload struct{ app.EvidenceRepository }

func (deniedUpload) TaskForInvite(context.Context, string, []byte) (domain.Task, error) {
	return domain.Task{}, domain.ErrNotFound
}

type uploadBody struct {
	read bool
}

func (body *uploadBody) Read([]byte) (int, error) {
	body.read = true
	return 0, context.Canceled
}

func (*uploadBody) Close() error { return nil }

func TestUploadAuthorizesBeforeReadingBody(t *testing.T) {
	server := &Server{followUp: app.NewFollowUp(deniedUpload{}, nil)}
	body := &uploadBody{}
	request := httptest.NewRequest(http.MethodPost, "/api/portal/tasks/sample/evidence", body)
	request.SetPathValue("id", "sample")
	request.Header.Set("Authorization", "Bearer "+strings.Repeat("a", 43))
	request.Header.Set("Content-Type", "multipart/form-data; boundary=example")

	response := httptest.NewRecorder()
	server.uploadEvidence(response, request)
	if response.Code != http.StatusNotFound || body.read {
		t.Fatalf("status = %d, corpo lido = %t; esperado 404 antes de ler", response.Code, body.read)
	}
}

func TestGoogleOwnsEmail(t *testing.T) {
	for _, test := range []struct {
		email, hostedDomain string
		want                bool
	}{
		{"staff@gmail.com", "", true},
		{"staff@example.org", "example.org", true},
		{"staff@example.org", "", false},
		{"", "example.org", false},
	} {
		if got := googleOwnsEmail(test.email, test.hostedDomain); got != test.want {
			t.Errorf("googleOwnsEmail(%q, %q) = %t; esperado %t", test.email, test.hostedDomain, got, test.want)
		}
	}
}
