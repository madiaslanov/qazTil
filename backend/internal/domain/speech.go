package domain

import (
	"context"
	"errors"
	"strings"
	"unicode"
)

// Voice is the SpeechKit voice that reads Kazakh phrases aloud.
type Voice string

const (
	VoiceMadi  Voice = "madi"
	VoiceAmira Voice = "amira"
)

// DefaultVoice is what a learner hears before choosing one in settings.
const DefaultVoice = VoiceAmira

// Valid reports whether the voice is one the app offers.
func (v Voice) Valid() bool {
	switch v {
	case VoiceMadi, VoiceAmira:
		return true
	}
	return false
}

// Speech rates the settings offer: normal and slow for listening practice.
const (
	SpeechRateNormal = 1.0
	SpeechRateSlow   = 0.75
)

// ValidSpeechRate reports whether the rate is one the app offers.
func ValidSpeechRate(rate float64) bool {
	return rate == SpeechRateNormal || rate == SpeechRateSlow
}

// MaxSpeechRunes caps one synthesis request. Lesson answers are short phrases;
// the cap keeps the endpoint from becoming a free general-purpose TTS.
const MaxSpeechRunes = 200

// Speakable tells whether a line is worth synthesizing. SpeechKit bills at
// least a second per request, and a lone short word comes out clipped and hard
// to make out — so only phrases of two words or more, or words of six letters
// or more, are read aloud.
func Speakable(text string) bool {
	words := strings.Fields(text)
	if len(words) >= 2 {
		return true
	}
	letters := 0
	for _, r := range text {
		if unicode.IsLetter(r) {
			letters++
		}
	}
	return letters >= 6
}

// ErrSpeechUnavailable means no synthesizer is configured on this server.
var ErrSpeechUnavailable = errors.New("speech unavailable")

// Speech is synthesized audio ready to send to the client.
type Speech struct {
	Audio       []byte
	ContentType string
}

// SpeechSynthesizer turns Kazakh text into audio.
type SpeechSynthesizer interface {
	Synthesize(ctx context.Context, text string, voice Voice, rate float64) (Speech, error)
}

// SpeechCache keeps synthesized audio so each phrase is paid for once.
type SpeechCache interface {
	Get(ctx context.Context, key string) (Speech, bool, error)
	Put(ctx context.Context, key string, speech Speech) error
}
