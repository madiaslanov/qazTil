package httpapi

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/madiaslanov/qazTil/internal/domain"
)

/*
 * Перевод доменных ошибок в коды HTTP. Это тот слой, где ошибка легко
 * теряет смысл: клиент отличает «нет жизней» от «урок недоступен» только
 * по коду ответа и полю code, и ошибиться здесь значит сломать поведение
 * экрана, не сломав ни одного теста уровнем ниже.
 */

func TestWriteErrMapsDomainErrors(t *testing.T) {
	cases := []struct {
		name    string
		err     error
		status  int
		code    string
		message string
	}{
		{"не найдено", domain.ErrNotFound, http.StatusNotFound, "", "не найдено"},
		{"некорректные данные", domain.ErrInvalid, http.StatusBadRequest, "", "некорректные данные"},
		{"мало слов", domain.ErrNotEnoughWords, http.StatusBadRequest, "", ""},
		{"уже отвечали", domain.ErrAlreadyAnswered, http.StatusConflict, "", ""},
		{"почта занята", domain.ErrEmailTaken, http.StatusConflict, "", ""},
		{"неверный пароль", domain.ErrBadCredentials, http.StatusUnauthorized, "", ""},
		{"нужна авторизация", domain.ErrUnauthorized, http.StatusUnauthorized, "", ""},
		{"озвучка недоступна", domain.ErrSpeechUnavailable, http.StatusServiceUnavailable, "", ""},
		{"урок закрыт", domain.ErrLocked, http.StatusForbidden, "", ""},
		{"жизни полные", domain.ErrLivesFull, http.StatusConflict, "lives_full", ""},
		{"нужна практика", domain.ErrPracticeNeeded, http.StatusConflict, "practice_needed", ""},
		{"слишком часто", domain.ErrTooSoon, http.StatusTooManyRequests, "too_soon", ""},
		{"нет жизней", domain.ErrNoLives, http.StatusConflict, "no_lives", ""},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			writeErr(rec, c.err)

			if rec.Code != c.status {
				t.Fatalf("ждали %d, получили %d", c.status, rec.Code)
			}
			if got := rec.Header().Get("Content-Type"); got != "application/json" {
				t.Fatalf("Content-Type %q", got)
			}
			var body ErrorResponse
			if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
				t.Fatalf("ответ не JSON: %v", err)
			}
			if body.Error == "" {
				t.Fatal("пустое поле error")
			}
			if body.Code != c.code {
				t.Fatalf("поле code: ждали %q, получили %q", c.code, body.Code)
			}
			if c.message != "" && body.Error != c.message {
				t.Fatalf("текст ошибки: ждали %q, получили %q", c.message, body.Error)
			}
		})
	}
}

// Неизвестная ошибка наружу не протекает: клиент видит общий текст,
// подробности уходят в лог.
func TestWriteErrHidesUnknownError(t *testing.T) {
	rec := httptest.NewRecorder()
	writeErr(rec, fmt.Errorf("таблица users: пароль в соединении неверный"))

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("ждали 500, получили %d", rec.Code)
	}
	var body ErrorResponse
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("ответ не JSON: %v", err)
	}
	if strings.Contains(body.Error, "пароль") || strings.Contains(body.Error, "users") {
		t.Fatalf("подробности ошибки ушли клиенту: %q", body.Error)
	}
}

// Обёрнутая ошибка должна отображаться так же, как исходная.
func TestWriteErrUnwrapsError(t *testing.T) {
	rec := httptest.NewRecorder()
	writeErr(rec, fmt.Errorf("урок 7: %w", domain.ErrLocked))

	if rec.Code != http.StatusForbidden {
		t.Fatalf("обёрнутая ErrLocked: ждали 403, получили %d", rec.Code)
	}
}

func TestDecodeRejectsBadJSON(t *testing.T) {
	for _, body := range []string{"", "{", "не json", `{"email":}`} {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body))

		var dst LoginRequest
		if err := decode(rec, req, &dst); err == nil {
			t.Fatalf("тело %q приняли как корректное", body)
		}
	}
}

// Лишнее поле — это опечатка клиента или рассинхрон контракта.
// Молча проглотить его значит потом искать, почему настройка не применилась.
func TestDecodeRejectsUnknownField(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/",
		strings.NewReader(`{"email":"a@b.c","password":"secret","nickname":"zh"}`))

	var dst LoginRequest
	if err := decode(rec, req, &dst); err == nil {
		t.Fatal("неизвестное поле прошло проверку")
	}
}

func TestDecodeAcceptsValidBody(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/",
		strings.NewReader(`{"email":"a@b.c","password":"secret"}`))

	var dst LoginRequest
	if err := decode(rec, req, &dst); err != nil {
		t.Fatalf("корректное тело отвергли: %v", err)
	}
	if dst.Email != "a@b.c" || dst.Password != "secret" {
		t.Fatalf("тело разобрано неверно: %+v", dst)
	}
}

/*
 * Идентификатор в пути. Проверяем через настоящий роутер: так в тест
 * попадает и разбор chi, и порядок проверок в хендлере.
 */
func TestBadPathIDIsBadRequest(t *testing.T) {
	handler := testHandler()
	for _, id := range []string{"abc", "0", "-1", "1.5"} {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/lessons/"+id, nil)
		req.Header.Set("Authorization", "Bearer good-token")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("id %q: ждали 400, получили %d", id, rec.Code)
		}
	}
}

// Тело ответа на упражнение разбирается до обращения к сервисам,
// поэтому кривой JSON обязан давать 400, а не падение.
func TestAnswerExerciseRejectsBadBody(t *testing.T) {
	handler := testHandler()
	bodies := []string{
		`{`,
		`{"kind":"choice","option_id":"o1","unknown":true}`,
		`[]`,
	}
	for _, body := range bodies {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/exercises/1/answers", strings.NewReader(body))
		req.Header.Set("Authorization", "Bearer good-token")
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("тело %q: ждали 400, получили %d", body, rec.Code)
		}
	}
}
