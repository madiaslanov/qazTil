package httpapi

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"github.com/madiaslanov/qazTil/internal/domain"
)

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if payload == nil {
		return
	}
	if err := json.NewEncoder(w).Encode(payload); err != nil {
		log.Printf("write json: %v", err)
	}
}

func writeErr(w http.ResponseWriter, err error) {
	status, message := http.StatusInternalServerError, "внутренняя ошибка"
	switch {
	case errors.Is(err, domain.ErrNotFound):
		status, message = http.StatusNotFound, "не найдено"
	case errors.Is(err, domain.ErrInvalid):
		status, message = http.StatusBadRequest, "некорректные данные"
	case errors.Is(err, domain.ErrNotEnoughWords):
		status, message = http.StatusBadRequest, "в категории меньше четырёх разных слов"
	case errors.Is(err, domain.ErrAlreadyAnswered):
		status, message = http.StatusConflict, "на вопрос уже ответили"
	case errors.Is(err, domain.ErrEmailTaken):
		status, message = http.StatusConflict, "почта уже занята"
	case errors.Is(err, domain.ErrBadCredentials):
		status, message = http.StatusUnauthorized, "неверная почта или пароль"
	case errors.Is(err, domain.ErrUnauthorized):
		status, message = http.StatusUnauthorized, "нужна авторизация"
	case errors.Is(err, domain.ErrSpeechUnavailable):
		status, message = http.StatusServiceUnavailable, "озвучка недоступна"
	case errors.Is(err, domain.ErrLocked):
		status, message = http.StatusForbidden, "урок недоступен"
	case errors.Is(err, domain.ErrLivesFull):
		writeJSON(w, http.StatusConflict, ErrorResponse{Error: "жизни и так полные", Code: "lives_full"})
		return
	case errors.Is(err, domain.ErrPracticeNeeded):
		writeJSON(w, http.StatusConflict, ErrorResponse{Error: "нужно 8 верных ответов из 10 в практике", Code: "practice_needed"})
		return
	case errors.Is(err, domain.ErrTooSoon):
		writeJSON(w, http.StatusTooManyRequests, ErrorResponse{Error: "жизнь за практику — не чаще раза в 30 минут", Code: "too_soon"})
		return
	case errors.Is(err, domain.ErrNoLives):
		writeJSON(w, http.StatusConflict, ErrorResponse{Error: "нет жизней", Code: "no_lives"})
		return
	default:
		log.Printf("api error: %v", err)
	}
	writeJSON(w, status, ErrorResponse{Error: message})
}

func decode(w http.ResponseWriter, r *http.Request, dst any) error {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return domain.ErrInvalid
	}
	return nil
}

// plainWriter keeps FileServer on the normal copy path.
type plainWriter struct {
	http.ResponseWriter
}

func pathID(r *http.Request) (int64, error) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id <= 0 {
		return 0, domain.ErrInvalid
	}
	return id, nil
}
