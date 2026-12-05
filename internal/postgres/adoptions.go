package postgres

import (
	"context"
	"time"

	"github.com/LennonKP/catioros/internal/domain"
	"github.com/jackc/pgx/v5"
)

func scanContract(row pgx.CollectableRow) (domain.ContractVersion, error) {
	var item domain.ContractVersion
	err := row.Scan(&item.ID, &item.Name, &item.PhotoSpec, &item.PhotoWeeks, &item.PhotoCount, &item.VaccineSpec)
	return item, err
}

func (s *Store) Contracts(ctx context.Context) ([]domain.ContractVersion, error) {
	rows, err := s.pool.Query(ctx, `SELECT id,name,photo_spec,photo_weeks,photo_count,vaccine_spec FROM contract_versions ORDER BY id`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, scanContract)
}

func (s *Store) Contract(ctx context.Context, id string) (domain.ContractVersion, error) {
	var item domain.ContractVersion
	err := s.pool.QueryRow(ctx, `SELECT id,name,photo_spec,photo_weeks,photo_count,vaccine_spec FROM contract_versions WHERE id=$1`, id).
		Scan(&item.ID, &item.Name, &item.PhotoSpec, &item.PhotoWeeks, &item.PhotoCount, &item.VaccineSpec)
	return item, translate(err)
}

func (s *Store) Adopters(ctx context.Context) ([]domain.Adopter, error) {
	rows, err := s.pool.Query(ctx, `SELECT id,name,phone FROM adopters ORDER BY name,id`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (domain.Adopter, error) {
		var item domain.Adopter
		err := row.Scan(&item.ID, &item.Name, &item.Phone)
		return item, err
	})
}

const adoptionSelect = `SELECT a.id,a.dog,a.adopted_on::text,a.contract_version_id,p.id,p.name,p.phone,
	CASE WHEN i.revoked_at IS NOT NULL THEN 'revoked' WHEN i.expires_at <= now() THEN 'expired'
	WHEN i.adoption_id IS NOT NULL THEN 'active' ELSE 'none' END
	FROM adoptions a JOIN adopters p ON p.id=a.adopter_id LEFT JOIN adopter_invites i ON i.adoption_id=a.id`

func scanAdoption(row pgx.Row) (domain.Adoption, error) {
	var item domain.Adoption
	err := row.Scan(&item.ID, &item.Dog, &item.AdoptedOn, &item.ContractID, &item.Adopter.ID, &item.Adopter.Name, &item.Adopter.Phone, &item.Invite)
	return item, translate(err)
}

func (s *Store) Adoptions(ctx context.Context) ([]domain.Adoption, error) {
	rows, err := s.pool.Query(ctx, adoptionSelect+` ORDER BY a.created_at DESC, a.id`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (domain.Adoption, error) { return scanAdoption(row) })
}

func (s *Store) CreateAdoption(ctx context.Context, item domain.Adoption, obligations []domain.Obligation, hash []byte, expires time.Time) (domain.Adoption, error) {
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if item.Adopter.ID == "" {
			if err := tx.QueryRow(ctx, `INSERT INTO adopters(name,phone) VALUES($1,$2) RETURNING id`, item.Adopter.Name, item.Adopter.Phone).Scan(&item.Adopter.ID); err != nil {
				return err
			}
		} else {
			if err := tx.QueryRow(ctx, `SELECT name,phone FROM adopters WHERE id=$1`, item.Adopter.ID).Scan(&item.Adopter.Name, &item.Adopter.Phone); err != nil {
				return err
			}
		}
		if err := tx.QueryRow(ctx, `INSERT INTO adoptions(adopter_id,dog,adopted_on,contract_version_id)
			VALUES($1,$2,$3::text::date,$4) RETURNING id`, item.Adopter.ID, item.Dog, item.AdoptedOn, item.ContractID).Scan(&item.ID); err != nil {
			return err
		}
		for _, obligation := range obligations {
			if _, err := tx.Exec(ctx, `INSERT INTO tasks(adoption_id,kind,label,specification,occurrence,due_on)
				VALUES($1,$2,$3,$4,$5,$6)`, item.ID, obligation.Kind, obligation.Label, obligation.Specification, obligation.Occurrence, obligation.DueOn); err != nil {
				return err
			}
		}
		_, err := tx.Exec(ctx, `INSERT INTO adopter_invites(adoption_id,token_hash,expires_at) VALUES($1,$2,$3)`, item.ID, hash, expires)
		return err
	})
	item.Invite = "active"
	return item, translate(err)
}

func (s *Store) ReplaceAdopterInvite(ctx context.Context, id string, hash []byte, expires time.Time) (domain.Adoption, error) {
	var item domain.Adoption
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		var err error
		item, err = scanAdoption(tx.QueryRow(ctx, adoptionSelect+` WHERE a.id=$1 FOR UPDATE OF a`, id))
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `INSERT INTO adopter_invites(adoption_id,token_hash,expires_at) VALUES($1,$2,$3)
			ON CONFLICT(adoption_id) DO UPDATE SET token_hash=EXCLUDED.token_hash,expires_at=EXCLUDED.expires_at,revoked_at=NULL`, id, hash, expires)
		return err
	})
	item.Invite = "active"
	return item, translate(err)
}

func (s *Store) RevokeAdopterInvite(ctx context.Context, id string) error {
	tag, err := s.pool.Exec(ctx, `UPDATE adopter_invites SET revoked_at=now() WHERE adoption_id=$1 AND revoked_at IS NULL`, id)
	if err == nil && tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return translate(err)
}

func (s *Store) AdoptionForInvite(ctx context.Context, hash []byte) (domain.Adoption, error) {
	return scanAdoption(s.pool.QueryRow(ctx, adoptionSelect+` WHERE i.token_hash=$1 AND i.expires_at>now() AND i.revoked_at IS NULL`, hash))
}
