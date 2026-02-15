package database

import (
	"context"
	"log"
	"meme-bot/internal/domain"
)

func InsertMeme(ctx context.Context, fileIDs []string, isPhoto bool) error {
	log.Println("InsertMeme: ", len(fileIDs))

	tx, err := pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	_, err = tx.Exec(ctx, `
		INSERT INTO memes (file_ids, is_photo)
		VALUES ($1, $2)
	`, fileIDs, isPhoto)

	if err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func GetCurrentMemeAndMarkAsPosted(ctx context.Context) ([]string, bool, error) {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return []string{}, false, err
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
		  ORDER BY id ASC
		  LIMIT 1
		  FOR UPDATE
		)
		RETURNING file_ids, is_photo;
	`).Scan(&memeGroup, &isPhotoGroup)

	if err != nil {
		return []string{}, false, err
	}

	return memeGroup, isPhotoGroup, tx.Commit(ctx)
}

func GetNotPostedMemes(ctx context.Context, offset int, sortDesc bool) ([]domain.MemeType, error) {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	query := `
		SELECT id, file_ids, is_photo FROM memes
		WHERE posted = FALSE AND id > $1
		ORDER BY id ASC
		LIMIT 5
	`

	if sortDesc {
		query = `
		SELECT id, file_ids, is_photo FROM memes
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

	var memes []domain.MemeType

	for rows.Next() {
		var m domain.MemeType
		if err := rows.Scan(&m.ID, &m.FileIDs, &m.IsPhoto); err != nil {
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

func GetNotPostedMemesCount(ctx context.Context) (int, error) {
	tx, err := pool.Begin(ctx)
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
