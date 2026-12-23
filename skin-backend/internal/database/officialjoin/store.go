package officialjoin

import (
	"context"

	"element-skin/backend/internal/model"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Store struct {
	Pool *pgxpool.Pool
}

func (s Store) Get(ctx context.Context) (model.OfficialJoinPolicy, error) {
	var policy model.OfficialJoinPolicy
	err := s.Pool.QueryRow(ctx, `
		SELECT enabled, require_enabled_provider, updated_at
		FROM official_join_policy
		WHERE singleton=TRUE
	`).Scan(&policy.Enabled, &policy.RequireEnabledProvider, &policy.UpdatedAt)
	if err != nil {
		return model.OfficialJoinPolicy{}, err
	}
	return policy, nil
}

func (s Store) Update(ctx context.Context, policy model.OfficialJoinPolicy) error {
	tx, err := s.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	var singleton bool
	if err := tx.QueryRow(ctx, `
		SELECT singleton
		FROM official_join_policy
		WHERE singleton=TRUE
		FOR UPDATE
	`).Scan(&singleton); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `
		UPDATE official_join_policy
		SET enabled=$1, require_enabled_provider=$2, updated_at=$3
		WHERE singleton=TRUE
	`, policy.Enabled, policy.RequireEnabledProvider, policy.UpdatedAt); err != nil {
		return err
	}
	return tx.Commit(ctx)
}
