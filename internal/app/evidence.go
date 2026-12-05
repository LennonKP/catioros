package app

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	"github.com/LennonKP/catioros/internal/domain"
)

const MaxEvidenceBytes = 10 << 20

type EvidenceRepository interface {
	Tasks(context.Context, string) ([]domain.Task, error)
	Task(context.Context, string) (domain.TaskDetail, error)
	TaskForInvite(context.Context, string, []byte) (domain.Task, error)
	SubmitEvidence(context.Context, string, []byte, domain.Evidence) error
	Evidence(context.Context, string) (domain.Evidence, error)
	ReviewEvidence(context.Context, string, string, string, string, string) error
}

type FileStore interface {
	Put(context.Context, string, string, []byte) error
	Open(context.Context, string) (io.ReadCloser, error)
	Delete(context.Context, string) error
}

type FollowUp struct {
	repo  EvidenceRepository
	files FileStore
}

func NewFollowUp(repo EvidenceRepository, files FileStore) *FollowUp {
	return &FollowUp{repo: repo, files: files}
}

func (s *FollowUp) Tasks(ctx context.Context) ([]domain.Task, error) {
	return s.repo.Tasks(ctx, "")
}

func (s *FollowUp) Task(ctx context.Context, id string) (domain.TaskDetail, error) {
	return s.repo.Task(ctx, id)
}

type Upload struct {
	task domain.Task
	hash []byte
}

func (s *FollowUp) PrepareUpload(ctx context.Context, taskID, token string) (Upload, error) {
	hash := TokenHash(token)
	task, err := s.repo.TaskForInvite(ctx, taskID, hash)
	if err != nil {
		return Upload{}, err
	}
	if task.Status != domain.Pending {
		return Upload{}, domain.ErrConflict
	}
	return Upload{task: task, hash: hash}, nil
}

func (s *FollowUp) Submit(ctx context.Context, upload Upload, name string, data []byte) error {
	if len(data) == 0 || len(data) > MaxEvidenceBytes {
		return fmt.Errorf("%w: selecione um arquivo de até 10 MB", domain.ErrInvalid)
	}
	contentType := http.DetectContentType(data)
	switch contentType {
	case "image/jpeg", "image/png", "image/webp":
	case "application/pdf":
		if upload.task.Kind == domain.Photo {
			return fmt.Errorf("%w: envie uma imagem para a pendência de foto", domain.ErrInvalid)
		}
	default:
		return fmt.Errorf("%w: use JPG, PNG, WebP ou PDF para comprovantes", domain.ErrInvalid)
	}
	name = filepath.Base(strings.ReplaceAll(name, "\\", "/"))
	if len(name) > 200 || name == "." || name == "/" {
		return fmt.Errorf("%w: nome de arquivo inválido", domain.ErrInvalid)
	}
	key, _ := NewToken()
	if err := s.files.Put(ctx, key, contentType, data); err != nil {
		return err
	}
	err := s.repo.SubmitEvidence(ctx, upload.task.ID, upload.hash, domain.Evidence{Name: name, ObjectKey: key, ContentType: contentType})
	if err != nil {
		// Only delete after a definitive refusal. A lost commit response can leave a valid reference.
		if errors.Is(err, domain.ErrNotFound) || errors.Is(err, domain.ErrConflict) {
			cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
			defer cancel()
			_ = s.files.Delete(cleanup, key)
		}
		return err
	}
	return nil
}

func (s *FollowUp) File(ctx context.Context, id string) (domain.Evidence, io.ReadCloser, error) {
	evidence, err := s.repo.Evidence(ctx, id)
	if err != nil {
		return domain.Evidence{}, nil, err
	}
	file, err := s.files.Open(ctx, evidence.ObjectKey)
	return evidence, file, err
}

func (s *FollowUp) Review(ctx context.Context, taskID, evidenceID, actor, decision, reason string) error {
	reason = strings.TrimSpace(reason)
	if evidenceID == "" || (decision != "approve" && decision != "resend") ||
		(decision == "resend" && (reason == "" || len(reason) > 1000)) {
		return fmt.Errorf("%w: informe uma decisão e o motivo quando pedir reenvio", domain.ErrInvalid)
	}
	if decision == "approve" {
		reason = ""
	}
	return s.repo.ReviewEvidence(ctx, taskID, evidenceID, actor, decision, reason)
}
