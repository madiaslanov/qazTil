package usecase

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"log"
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

// Speak returns audio for text. An empty voice means the learner's own choice;
// settings pass one explicitly to preview a voice before picking it.
func (s *SpeechService) Speak(ctx context.Context, userID int64, text string, voice domain.Voice) (domain.Speech, error) {
	if userID <= 0 {
		return domain.Speech{}, domain.ErrInvalid
	}
	text = strings.TrimSpace(text)
	if text == "" || utf8.RuneCountInString(text) > domain.MaxSpeechRunes {
		return domain.Speech{}, domain.ErrInvalid
	}
	if voice == "" {
		prefs, err := s.profiles.Get(ctx, userID)
		if err != nil {
			return domain.Speech{}, err
		}
		voice = prefs.Voice
	}
	if !voice.Valid() {
		return domain.Speech{}, domain.ErrInvalid
	}

	key := speechKey(text, voice)
	if speech, ok, err := s.cache.Get(ctx, key); err != nil {
		return domain.Speech{}, err
	} else if ok {
		return speech, nil
	}
	if s.synth == nil {
		return domain.Speech{}, domain.ErrSpeechUnavailable
	}
	speech, err := s.synth.Synthesize(ctx, text, voice)
	if err != nil {
		return domain.Speech{}, err
	}
	// A failed write only costs a second synthesis next time.
	if err := s.cache.Put(ctx, key, speech); err != nil {
		log.Printf("tts cache: %v", err)
	}
	return speech, nil
}

func speechKey(text string, voice domain.Voice) string {
	sum := sha256.Sum256([]byte(string(voice) + "\x00" + text))
	return hex.EncodeToString(sum[:])
}
