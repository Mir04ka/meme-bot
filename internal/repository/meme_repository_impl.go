package repository

import (
	"context"
	"log"
	"meme-bot/internal/domain"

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

	var isPhotoGroup bool
	var memeGroup []string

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
		RETURNING file_ids, is_photo;
	`).Scan(&memeGroup, &isPhotoGroup)

	if err != nil {
		return nil, err
	}

	memeInstance := &domain.Meme{
		ID:          0,
		FileIDs:     memeGroup,
		IsPhoto:     isPhotoGroup,
		Prioritized: false,
	}

	return memeInstance, tx.Commit(ctx)
}

func (r *MemeRepositoryImpl) GetNotPostedMemes(ctx context.Context, offset int, sortDesc bool) ([]domain.Meme, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	query := `
		SELECT id, file_ids, is_photo, prioritized FROM memes
		WHERE posted = FALSE AND id > $1
		ORDER BY id ASC
		LIMIT 5
	`

	if sortDesc {
		query = `
		SELECT id, file_ids, is_photo, prioritized FROM memes
		WHERE posted = FALSE AND id > $1
		ORDER BY id DESC 
		LIMIT 5
	`
	}

	rows, err := tx.Query(ctx, query, offset)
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

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	return memes, nil
}

func (r *MemeRepositoryImpl) GetNotPostedMemesCount(ctx context.Context) (int, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)

	var count int

	err = tx.QueryRow(ctx, `
		SELECT COUNT(*) FROM memes
		WHERE posted = FALSE
	`).Scan(&count)

	if err != nil {
		return 0, err
	}

	return count, tx.Commit(ctx)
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
