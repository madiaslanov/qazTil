package postgres

import (
	"context"
	"database/sql"
	"errors"

	"github.com/madiaslanov/qazTil/internal/domain"
)

// SpeechCache stores synthesized audio by the hash of voice and text.
type SpeechCache struct {
	db *sql.DB
}

func NewSpeechCache(db *sql.DB) *SpeechCache {
	return &SpeechCache{db: db}
}

func (c *SpeechCache) Get(ctx context.Context, key string) (domain.Speech, bool, error) {
	var speech domain.Speech
	err := c.db.QueryRowContext(ctx,
		`SELECT audio, content_type FROM tts_cache WHERE key = $1`, key).
		Scan(&speech.Audio, &speech.ContentType)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Speech{}, false, nil
	}
	if err != nil {
		return domain.Speech{}, false, err
	}
	return speech, true, nil
}

func (c *SpeechCache) Put(ctx context.Context, key string, speech domain.Speech) error {
	_, err := c.db.ExecContext(ctx, `
		INSERT INTO tts_cache (key, audio, content_type)
		VALUES ($1, $2, $3)
		ON CONFLICT (key) DO NOTHING`,
		key, speech.Audio, speech.ContentType)
	return err
}
