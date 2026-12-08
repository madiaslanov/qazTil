package usecase

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"log"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/madiaslanov/qazTil/internal/domain"
)

// SpeechService reads Kazakh phrases aloud in the learner's chosen voice.
type SpeechService struct {
	synth    domain.SpeechSynthesizer
	cache    domain.SpeechCache
	profiles domain.ProfileRepository
}

// NewSpeechService accepts a nil synthesizer: the server then answers that
// speech is unavailable instead of failing to start without a key.
func NewSpeechService(
	synth domain.SpeechSynthesizer,
	cache domain.SpeechCache,
	profiles domain.ProfileRepository,
) *SpeechService {
	return &SpeechService{synth: synth, cache: cache, profiles: profiles}
}

// Speak returns audio for text. An empty voice or a zero rate means the
// learner's own choice; settings pass them explicitly to preview before picking,
// and the lesson passes the slow rate for its 🐢 button.
func (s *SpeechService) Speak(ctx context.Context, userID int64, text string, voice domain.Voice, rate float64) (domain.Speech, error) {
	if userID <= 0 {
		return domain.Speech{}, domain.ErrInvalid
	}
	text = strings.TrimSpace(text)
	if text == "" || utf8.RuneCountInString(text) > domain.MaxSpeechRunes || !domain.Speakable(text) {
		return domain.Speech{}, domain.ErrInvalid
	}
	if voice == "" || rate == 0 {
		prefs, err := s.profiles.Get(ctx, userID)
		if err != nil {
			return domain.Speech{}, err
		}
		if voice == "" {
			voice = prefs.Voice
		}
		if rate == 0 {
			rate = prefs.SpeechRate
		}
	}
	if rate == 0 {
		rate = domain.SpeechRateNormal
	}
	if !voice.Valid() || !domain.ValidSpeechRate(rate) {
		return domain.Speech{}, domain.ErrInvalid
	}

	key := speechKey(text, voice, rate)
	if speech, ok, err := s.cache.Get(ctx, key); err != nil {
		return domain.Speech{}, err
	} else if ok {
		return speech, nil
	}
	if s.synth == nil {
		return domain.Speech{}, domain.ErrSpeechUnavailable
	}
	speech, err := s.synth.Synthesize(ctx, text, voice, rate)
	if err != nil {
		return domain.Speech{}, err
	}
	// A failed write only costs a second synthesis next time.
	if err := s.cache.Put(ctx, key, speech); err != nil {
		log.Printf("tts cache: %v", err)
	}
	return speech, nil
}

// speechKey keeps the old key for the normal rate, so audio cached before
// rates existed is still found.
func speechKey(text string, voice domain.Voice, rate float64) string {
	material := string(voice) + "\x00" + text
	if rate != domain.SpeechRateNormal {
		material += "\x00" + strconv.FormatFloat(rate, 'f', 2, 64)
	}
	sum := sha256.Sum256([]byte(material))
	return hex.EncodeToString(sum[:])
}
