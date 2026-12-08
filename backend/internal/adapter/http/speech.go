package httpapi

import (
	"net/http"
	"strconv"

	"github.com/madiaslanov/qazTil/internal/domain"
)

// Speak godoc
// @Summary Озвучить казахскую фразу
// @Description Синтез через Yandex SpeechKit голосом из профиля. Параметр voice нужен настройкам, чтобы прослушать голос до выбора.
// @Tags speech
// @Produce audio/mpeg
// @Security BearerAuth
// @Param text query string true "Фраза, до 200 символов"
// @Param voice query string false "Голос" Enums(madi, amira)
// @Param rate query number false "Скорость: 1 или 0.75 (по умолчанию из профиля)"
// @Success 200 {file} binary
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 503 {object} ErrorResponse
// @Router /tts [get]
func (a *API) Speak(w http.ResponseWriter, r *http.Request) {
	userID, ok := UserID(r.Context())
	if !ok {
		writeErr(w, domain.ErrUnauthorized)
		return
	}
	query := r.URL.Query()
	var rate float64
	if raw := query.Get("rate"); raw != "" {
		parsed, err := strconv.ParseFloat(raw, 64)
		if err != nil {
			writeErr(w, domain.ErrInvalid)
			return
		}
		rate = parsed
	}
	speech, err := a.speech.Speak(r.Context(), userID, query.Get("text"), domain.Voice(query.Get("voice")), rate)
	if err != nil {
		writeErr(w, err)
		return
	}
	w.Header().Set("Content-Type", speech.ContentType)
	w.Header().Set("Content-Length", strconv.Itoa(len(speech.Audio)))
	// Без voice ответ зависит от голоса в профиле, который можно сменить.
	// Повторы дешёвые: аудио уже лежит в tts_cache.
	w.Header().Set("Cache-Control", "private, no-cache")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(speech.Audio)
}
