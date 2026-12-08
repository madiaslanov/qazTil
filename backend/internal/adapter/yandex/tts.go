// Package yandex talks to Yandex SpeechKit.
package yandex

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/madiaslanov/qazTil/internal/domain"
)

const synthesizeURL = "https://tts.api.cloud.yandex.net/speech/v1/tts:synthesize"

// maxAudioBytes guards memory: a 200-character phrase is well under 100 KB.
const maxAudioBytes = 2 << 20

// TTS synthesizes speech with SpeechKit API v1 and a service account API key.
// The folder comes from the service account, so it is optional.
type TTS struct {
	apiKey   string
	folderID string
	client   *http.Client
}

func NewTTS(apiKey, folderID string) *TTS {
	return &TTS{
		apiKey:   apiKey,
		folderID: folderID,
		client:   &http.Client{Timeout: 10 * time.Second},
	}
}

func (t *TTS) Synthesize(ctx context.Context, text string, voice domain.Voice, rate float64) (domain.Speech, error) {
	form := url.Values{
		"text":   {text},
		"lang":   {"kk-KZ"},
		"voice":  {string(voice)},
		"format": {"mp3"},
	}
	if rate > 0 && rate != 1 {
		form.Set("speed", strconv.FormatFloat(rate, 'f', 2, 64))
	}
	if t.folderID != "" {
		form.Set("folderId", t.folderID)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, synthesizeURL, strings.NewReader(form.Encode()))
	if err != nil {
		return domain.Speech{}, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Authorization", "Api-Key "+t.apiKey)

	resp, err := t.client.Do(req)
	if err != nil {
		return domain.Speech{}, fmt.Errorf("speechkit: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxAudioBytes))
	if err != nil {
		return domain.Speech{}, fmt.Errorf("speechkit: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return domain.Speech{}, fmt.Errorf("speechkit: status %d: %s", resp.StatusCode, truncate(body, 300))
	}
	if len(body) == 0 {
		return domain.Speech{}, fmt.Errorf("speechkit: empty audio")
	}
	return domain.Speech{Audio: body, ContentType: "audio/mpeg"}, nil
}

func truncate(body []byte, n int) string {
	if len(body) > n {
		body = body[:n]
	}
	return string(body)
}
