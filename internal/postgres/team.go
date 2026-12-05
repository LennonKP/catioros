package postgres

import (
	"context"
	"time"

	"github.com/LennonKP/catioros/internal/domain"
	"github.com/jackc/pgx/v5"
)

func (s *Store) Member(ctx context.Context, email string) (domain.Member, error) {
	var item domain.Member
	err := s.pool.QueryRow(ctx, `SELECT email,role FROM members WHERE email=$1`, email).Scan(&item.Email, &item.Role)
	return item, translate(err)
}

func (s *Store) Members(ctx context.Context) ([]domain.Member, error) {
	rows, err := s.pool.Query(ctx, `SELECT email,role FROM members ORDER BY email`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (domain.Member, error) {
		var item domain.Member
		err := row.Scan(&item.Email, &item.Role)
		return item, err
	})
}

func (s *Store) Invitations(ctx context.Context) ([]domain.Invitation, error) {
	rows, err := s.pool.Query(ctx, `SELECT id,email,role,expires_at,
		CASE WHEN accepted_at IS NOT NULL THEN 'accepted' WHEN revoked_at IS NOT NULL THEN 'revoked'
		WHEN expires_at<=now() THEN 'expired' ELSE 'pending' END
		FROM collaborator_invites ORDER BY created_at DESC,id`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (domain.Invitation, error) {
		var item domain.Invitation
		var expires time.Time
		err := row.Scan(&item.ID, &item.Email, &item.Role, &expires, &item.Status)
		item.ExpiresAt = expires.UTC().Format(time.RFC3339)
		return item, err
	})
}

func (s *Store) CreateInvitation(ctx context.Context, actor, email, role string, hash []byte, expires time.Time) (domain.Invitation, error) {
	item := domain.Invitation{Email: email, Role: role, ExpiresAt: expires.UTC().Format(time.RFC3339), Status: "pending"}
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		var member bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM members WHERE email=$1)`, email).Scan(&member); err != nil {
			return err
		}
		if member {
			return domain.ErrConflict
		}
		if _, err := tx.Exec(ctx, `UPDATE collaborator_invites SET revoked_at=now()
			WHERE email=$1 AND expires_at<=now() AND accepted_at IS NULL AND revoked_at IS NULL`, email); err != nil {
			return err
		}
		return tx.QueryRow(ctx, `INSERT INTO collaborator_invites(email,role,created_by,token_hash,expires_at)
			VALUES($1,$2,$3,$4,$5) RETURNING id`, email, role, actor, hash, expires).Scan(&item.ID)
	})
	return item, translate(err)
}

func (s *Store) AcceptInvitation(ctx context.Context, email string, hash []byte) error {
	return translate(pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		var role string
		if err := tx.QueryRow(ctx, `UPDATE collaborator_invites SET accepted_at=now()
			WHERE token_hash=$1 AND email=$2 AND expires_at>now() AND accepted_at IS NULL AND revoked_at IS NULL
			RETURNING role`, hash, email).Scan(&role); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `INSERT INTO members(email,role) VALUES($1,$2) ON CONFLICT(email) DO NOTHING`, email, role)
		return err
	}))
}

func (s *Store) RevokeInvitation(ctx context.Context, id string) error {
	tag, err := s.pool.Exec(ctx, `UPDATE collaborator_invites SET revoked_at=now() WHERE id=$1 AND accepted_at IS NULL AND revoked_at IS NULL`, id)
	if err == nil && tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return translate(err)
}

func (s *Store) CreateSession(ctx context.Context, email, googleSubject string, hash []byte, expires time.Time) error {
	return translate(pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if googleSubject != "" {
			if _, err := tx.Exec(ctx, `INSERT INTO google_identities(email,subject)
				SELECT $1,$2 WHERE EXISTS (SELECT 1 FROM members WHERE email=$1)
					OR EXISTS (SELECT 1 FROM collaborator_invites WHERE email=$1 AND expires_at>now()
						AND revoked_at IS NULL AND accepted_at IS NULL)
				ON CONFLICT DO NOTHING`, email, googleSubject); err != nil {
				return err
			}
			var bound bool
			if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM google_identities WHERE email=$1 AND subject=$2)`,
				email, googleSubject).Scan(&bound); err != nil {
				return err
			}
			if !bound {
				return domain.ErrForbidden
			}
		}
		if _, err := tx.Exec(ctx, `DELETE FROM sessions WHERE expires_at<=now()`); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `INSERT INTO sessions(email,token_hash,expires_at,local_login) VALUES($1,$2,$3,$4)`,
			email, hash, expires, googleSubject == "")
		return err
	}))
}

func (s *Store) SessionEmail(ctx context.Context, hash []byte, local bool) (string, error) {
	var email string
	err := s.pool.QueryRow(ctx, `SELECT email FROM sessions WHERE token_hash=$1 AND local_login=$2 AND expires_at>now()`, hash, local).Scan(&email)
	return email, translate(err)
}

func (s *Store) DeleteSession(ctx context.Context, hash []byte) error {
	_, err := s.pool.Exec(ctx, `DELETE FROM sessions WHERE token_hash=$1`, hash)
	return err
}
