package usecase

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/madiaslanov/qazTil/internal/domain"
)

type countingSynth struct {
	calls  int
	voices []domain.Voice
	rates  []float64
}

func (s *countingSynth) Synthesize(_ context.Context, text string, voice domain.Voice, rate float64) (domain.Speech, error) {
	s.calls++
	s.voices = append(s.voices, voice)
	s.rates = append(s.rates, rate)
	return domain.Speech{Audio: []byte(string(voice) + ":" + text), ContentType: "audio/mpeg"}, nil
}

type memSpeechCache map[string]domain.Speech

func (m memSpeechCache) Get(_ context.Context, key string) (domain.Speech, bool, error) {
	speech, ok := m[key]
	return speech, ok, nil
}

func (m memSpeechCache) Put(_ context.Context, key string, speech domain.Speech) error {
	m[key] = speech
	return nil
}

func TestSpeakUsesProfileVoiceAndCaches(t *testing.T) {
	ctx := context.Background()
	synth := &countingSynth{}
	profiles := newMemProfiles()
	svc := NewSpeechService(synth, memSpeechCache{}, profiles)

	prefs := domain.DefaultProfilePrefs()
	prefs.Voice = domain.VoiceMadi
	if err := profiles.Save(ctx, 1, prefs); err != nil {
		t.Fatal(err)
	}

	for range 2 {
		speech, err := svc.Speak(ctx, 1, "  Мәзір беріңізші ", "", 0)
		if err != nil {
			t.Fatal(err)
		}
		if string(speech.Audio) != "madi:Мәзір беріңізші" {
			t.Fatalf("audio = %q", speech.Audio)
		}
	}
	if synth.calls != 1 {
		t.Fatalf("synth calls = %d, want 1 (second from cache)", synth.calls)
	}

	// Предпрослушивание в настройках: явный голос важнее профиля.
	if _, err := svc.Speak(ctx, 1, "Мәзір беріңізші", domain.VoiceAmira, 0); err != nil {
		t.Fatal(err)
	}
	if synth.calls != 2 || synth.voices[1] != domain.VoiceAmira {
		t.Fatalf("preview voices = %v", synth.voices)
	}
}

func TestSpeakRejectsBadInput(t *testing.T) {
	ctx := context.Background()
	svc := NewSpeechService(&countingSynth{}, memSpeechCache{}, newMemProfiles())

	cases := []struct {
		name  string
		text  string
		voice domain.Voice
		rate  float64
	}{
		{"empty", "   ", "", 0},
		{"too long", strings.Repeat("ә", domain.MaxSpeechRunes+1), "", 0},
		{"unknown voice", "Сәлем, досым", "alena", 0},
		{"unknown rate", "Сәлем, досым", "", 2},
	}
	for _, tc := range cases {
		if _, err := svc.Speak(ctx, 1, tc.text, tc.voice, tc.rate); !errors.Is(err, domain.ErrInvalid) {
			t.Errorf("%s: err = %v, want ErrInvalid", tc.name, err)
		}
	}
}

func TestSpeakWithoutSynthesizer(t *testing.T) {
	svc := NewSpeechService(nil, memSpeechCache{}, newMemProfiles())
	_, err := svc.Speak(context.Background(), 1, "Сәлем, досым", domain.VoiceMadi, 0)
	if !errors.Is(err, domain.ErrSpeechUnavailable) {
		t.Fatalf("err = %v, want ErrSpeechUnavailable", err)
	}
}

func TestProfileUpdateVoice(t *testing.T) {
	svc, users, profiles := newProfileService()
	ctx := context.Background()
	user, err := users.Create(ctx, domain.User{Email: "voice@example.com", DisplayName: "Ерасыл"})
	if err != nil {
		t.Fatal(err)
	}

	madi := domain.VoiceMadi
	profile, err := svc.Update(ctx, user.ID, ProfileUpdate{Voice: &madi})
	if err != nil {
		t.Fatal(err)
	}
	if profile.Prefs.Voice != domain.VoiceMadi {
		t.Fatalf("voice = %q", profile.Prefs.Voice)
	}
	// Смена голоса — не ответ онбординга.
	if prefs, _ := profiles.Get(ctx, user.ID); prefs.Onboarded {
		t.Fatal("voice change marked the learner onboarded")
	}

	bad := domain.Voice("alena")
	if _, err := svc.Update(ctx, user.ID, ProfileUpdate{Voice: &bad}); !errors.Is(err, domain.ErrInvalid) {
		t.Fatalf("bad voice err = %v", err)
	}
}

func TestSpeakSlowRateIsCachedSeparately(t *testing.T) {
	ctx := context.Background()
	synth := &countingSynth{}
	svc := NewSpeechService(synth, memSpeechCache{}, newMemProfiles())
	for _, rate := range []float64{0, domain.SpeechRateSlow, domain.SpeechRateSlow} {
		if _, err := svc.Speak(ctx, 1, "Сәлем, досым", domain.VoiceMadi, rate); err != nil {
			t.Fatal(err)
		}
	}
	if synth.calls != 2 || synth.rates[0] != 1 || synth.rates[1] != domain.SpeechRateSlow {
		t.Fatalf("calls=%d rates=%v", synth.calls, synth.rates)
	}
}

func TestProfileUpdateSoundSettings(t *testing.T) {
	svc, users, _ := newProfileService()
	ctx := context.Background()
	user, err := users.Create(ctx, domain.User{Email: "sound@example.com", DisplayName: "Ерасыл"})
	if err != nil {
		t.Fatal(err)
	}
	slow, on, off := domain.SpeechRateSlow, true, false
	profile, err := svc.Update(ctx, user.ID, ProfileUpdate{SpeechRate: &slow, Autoplay: &on, UISounds: &off})
	if err != nil {
		t.Fatal(err)
	}
	if profile.Prefs.SpeechRate != slow || !profile.Prefs.Autoplay || profile.Prefs.UISounds {
		t.Fatalf("prefs = %+v", profile.Prefs)
	}
	bad := 1.5
	if _, err := svc.Update(ctx, user.ID, ProfileUpdate{SpeechRate: &bad}); !errors.Is(err, domain.ErrInvalid) {
		t.Fatalf("bad rate err = %v", err)
	}
}

func TestSpeakSkipsShortWords(t *testing.T) {
	svc := NewSpeechService(&countingSynth{}, memSpeechCache{}, newMemProfiles())
	for _, text := range []string{"Үй", "Нан", "Сәлем"} {
		if _, err := svc.Speak(context.Background(), 1, text, domain.VoiceMadi, 0); !errors.Is(err, domain.ErrInvalid) {
			t.Errorf("%q: err = %v, want ErrInvalid", text, err)
		}
	}
	for _, text := range []string{"Менің үйім", "Рақметтер", "Дәріхана"} {
		if !domain.Speakable(text) {
			t.Errorf("%q must be speakable", text)
		}
	}
}
