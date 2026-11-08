package repository

import (
	"context"
	"errors"
	"log"
	"meme-bot/internal/domain"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type MemeRepositoryImpl struct {
	pool *pgxpool.Pool
}

func NewMemeRepositoryImpl(pool *pgxpool.Pool) *MemeRepositoryImpl {
	return &MemeRepositoryImpl{
		pool: pool,
	}
}

func (r *MemeRepositoryImpl) Add(ctx context.Context, meme domain.Meme) error {
	log.Println("InsertMeme: ", len(meme.FileIDs))

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	_, err = tx.Exec(ctx, `
		INSERT INTO memes (file_ids, is_photo)
		VALUES ($1, $2)
	`, meme.FileIDs, meme.IsPhoto)

	if err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func (r *MemeRepositoryImpl) GetNextMemeAndMarkAsPosted(ctx context.Context) (*domain.Meme, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	var meme domain.Meme

	err = tx.QueryRow(ctx, `
		UPDATE memes
		SET posted = TRUE
		WHERE id = (
		  SELECT id FROM memes
		  WHERE posted = FALSE
		  ORDER BY prioritized DESC, id ASC
		  LIMIT 1
		  FOR UPDATE
		)
		RETURNING id, file_ids, is_photo, prioritized;
	`).Scan(&meme.ID, &meme.FileIDs, &meme.IsPhoto, &meme.Prioritized)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}

	return &meme, tx.Commit(ctx)
}

func (r *MemeRepositoryImpl) GetNotPostedMemes(ctx context.Context, limit, offset int) ([]domain.Meme, error) {
	query := `
		SELECT id, file_ids, is_photo, prioritized FROM memes
		WHERE posted = FALSE
		ORDER BY prioritized DESC, id ASC
		LIMIT $1 OFFSET $2
	`

	rows, err := r.pool.Query(ctx, query, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var memes []domain.Meme

	for rows.Next() {
		var m domain.Meme
		if err := rows.Scan(&m.ID, &m.FileIDs, &m.IsPhoto, &m.Prioritized); err != nil {
			return nil, err
		}
		memes = append(memes, m)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return memes, nil
}

func (r *MemeRepositoryImpl) GetNotPostedMemesCount(ctx context.Context) (int, error) {
	var count int

	err := r.pool.QueryRow(ctx, `
		SELECT COUNT(*) FROM memes
		WHERE posted = FALSE
	`).Scan(&count)

	if err != nil {
		return 0, err
	}

	return count, nil
}

func (r *MemeRepositoryImpl) SetPrioritized(ctx context.Context, meme domain.Meme) error {
	log.Println("Set meme priority: ", meme.ID)

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	_, err = tx.Exec(ctx, `
		UPDATE memes
		SET prioritized = $1
		WHERE id = $2
	`, meme.Prioritized, meme.ID)

	if err != nil {
		return err
	}

	return tx.Commit(ctx)
}
