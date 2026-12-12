package campus

import (
	"context"
	"strings"
)

// InitialGrant is an operator-supplied, one-time bootstrap. HTTP callers cannot set it.
func (s *Server) InitialGrant(ctx context.Context, userID, email, name, schoolName string) error {
	if userID == "" || email == "" || schoolName == "" {
		return nil
	}
	tx, err := s.DB.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if _, err = tx.Exec(ctx, `SELECT pg_advisory_xact_lock(6723902)`); err != nil {
		return err
	}
	var n int
	if err = tx.QueryRow(ctx, `SELECT count(*) FROM campus_schools`).Scan(&n); err != nil {
		return err
	}
	if n > 0 {
		return nil
	}
	if _, err = tx.Exec(ctx, `INSERT INTO campus_users(id,email,name) VALUES($1,$2,$3) ON CONFLICT(id) DO NOTHING`, userID, strings.TrimSpace(email), name); err != nil {
		return err
	}
	school := ID()
	if _, err = tx.Exec(ctx, `INSERT INTO campus_schools(id,name,created_by) VALUES($1,$2,$3)`, school, schoolName, userID); err != nil {
		return err
	}
	if _, err = tx.Exec(ctx, `INSERT INTO campus_roles(school_id,user_id,role,created_by) VALUES($1,$2,'academic',$2)`, school, userID); err != nil {
		return err
	}
	if err = txAudit(ctx, tx, Actor{ID: userID}, "school.operator_initialize", school, map[string]string{"school_id": school, "name": schoolName}); err != nil {
		return err
	}
	return tx.Commit(ctx)
}
