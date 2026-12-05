package postgres

import (
	"context"

	"github.com/LennonKP/catioros/internal/domain"
	"github.com/jackc/pgx/v5"
)

const taskSelect = `SELECT t.id,t.adoption_id,a.dog,t.kind,t.label,t.due_on::text,t.status,t.reason
	FROM tasks t JOIN adoptions a ON a.id=t.adoption_id`

func scanTask(row pgx.Row) (domain.Task, error) {
	var task domain.Task
	err := row.Scan(&task.ID, &task.AdoptionID, &task.Dog, &task.Kind, &task.Label, &task.DueOn, &task.Status, &task.Reason)
	return task, translate(err)
}

func (s *Store) Tasks(ctx context.Context, adoptionID string) ([]domain.Task, error) {
	query := taskSelect
	var args []any
	if adoptionID != "" {
		query += ` WHERE t.adoption_id=$1`
		args = append(args, adoptionID)
	}
	rows, err := s.pool.Query(ctx, query+` ORDER BY t.due_on,t.id`, args...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (domain.Task, error) { return scanTask(row) })
}

func (s *Store) Task(ctx context.Context, id string) (domain.TaskDetail, error) {
	var detail domain.TaskDetail
	err := pgx.BeginTxFunc(ctx, s.pool, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly}, func(tx pgx.Tx) error {
		task, err := scanTask(tx.QueryRow(ctx, taskSelect+` WHERE t.id=$1`, id))
		if err != nil {
			return err
		}
		rows, err := tx.Query(ctx, evidenceSelect+` WHERE task_id=$1 ORDER BY submitted_at DESC,id`, id)
		if err != nil {
			return err
		}
		files, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (domain.Evidence, error) { return scanEvidence(row) })
		detail = domain.TaskDetail{Task: task, Evidence: files}
		return err
	})
	return detail, err
}

const taskInviteJoin = ` JOIN adopter_invites i ON i.adoption_id=t.adoption_id
	WHERE t.id=$1 AND i.token_hash=$2 AND i.expires_at>now() AND i.revoked_at IS NULL`

func (s *Store) TaskForInvite(ctx context.Context, id string, hash []byte) (domain.Task, error) {
	return scanTask(s.pool.QueryRow(ctx, taskSelect+taskInviteJoin, id, hash))
}

func (s *Store) SubmitEvidence(ctx context.Context, taskID string, hash []byte, file domain.Evidence) error {
	return translate(pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		task, err := scanTask(tx.QueryRow(ctx, taskSelect+taskInviteJoin+` FOR UPDATE OF t,i`, taskID, hash))
		if err != nil {
			return err
		}
		if task.Status != domain.Pending {
			return domain.ErrConflict
		}
		if _, err := tx.Exec(ctx, `INSERT INTO evidence(task_id,object_key,file_name,content_type) VALUES($1,$2,$3,$4)`,
			taskID, file.ObjectKey, file.Name, file.ContentType); err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `UPDATE tasks SET status='review',reason='' WHERE id=$1`, taskID)
		return err
	}))
}

const evidenceSelect = `SELECT id,file_name,content_type,object_key,status,reason FROM evidence`

func scanEvidence(row pgx.Row) (domain.Evidence, error) {
	var item domain.Evidence
	err := row.Scan(&item.ID, &item.Name, &item.ContentType, &item.ObjectKey, &item.Status, &item.Reason)
	return item, translate(err)
}

func (s *Store) Evidence(ctx context.Context, id string) (domain.Evidence, error) {
	return scanEvidence(s.pool.QueryRow(ctx, evidenceSelect+` WHERE id=$1`, id))
}

func (s *Store) ReviewEvidence(ctx context.Context, taskID, evidenceID, actor, decision, reason string) error {
	return translate(pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		var current string
		if err := tx.QueryRow(ctx, `SELECT status FROM tasks WHERE id=$1 FOR UPDATE`, taskID).Scan(&current); err != nil {
			return err
		}
		if current != domain.Review {
			return domain.ErrConflict
		}
		evidenceStatus, taskStatus := "approved", domain.Done
		if decision == "resend" {
			evidenceStatus, taskStatus = "rejected", domain.Pending
		}
		tag, err := tx.Exec(ctx, `UPDATE evidence SET status=$1,reason=$2,reviewed_at=now(),reviewed_by=$3
			WHERE id=$4 AND task_id=$5 AND status='submitted'`, evidenceStatus, reason, actor, evidenceID, taskID)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return domain.ErrConflict
		}
		_, err = tx.Exec(ctx, `UPDATE tasks SET status=$1,reason=$2 WHERE id=$3`, taskStatus, reason, taskID)
		return err
	}))
}
