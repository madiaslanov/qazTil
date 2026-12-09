package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/madiaslanov/qazTil/internal/domain"
)

/*
 * Тесты слоя HTTP. Сервисы здесь нулевые: RequireUser отбивает запрос
 * раньше, чем до них дойдёт очередь, поэтому проверка авторизации не
 * тянет за собой ни базу, ни фейки.
 *
 * Список protectedRoutes держим руками. Добавил маршрут в router.go —
 * добавь строку и сюда: это и есть смысл теста, иначе новый маршрут
 * уедет в прод без проверки токена и никто не заметит.
 */

// stubTokens принимает ровно один токен и отвергает всё остальное.
type stubTokens struct {
	token  string
	userID int64
}

func (s stubTokens) Issue(int64) (string, time.Time, error) {
	return s.token, time.Now().Add(time.Hour), nil
}

func (s stubTokens) Parse(token string) (int64, error) {
	if token != s.token {
		return 0, domain.ErrUnauthorized
	}
	return s.userID, nil
}

// testHandler собирает роутер с нулевыми сервисами и предсказуемыми токенами.
func testHandler() http.Handler {
	api := &API{
		tokens:  stubTokens{token: "good-token", userID: 1},
		origins: []string{"http://localhost:3000"},
	}
	ready := func(context.Context) error { return nil }
	return NewHandler(api, ready, "")
}

type route struct {
	method string
	path   string
}

// protectedRoutes — всё, что обязано требовать Bearer-токен.
var protectedRoutes = []route{
	{http.MethodGet, "/api/v1/auth/me"},
	{http.MethodGet, "/api/v1/progress"},
	{http.MethodGet, "/api/v1/me/stats"},
	{http.MethodGet, "/api/v1/me/activity"},
	{http.MethodGet, "/api/v1/me/profile"},
	{http.MethodPut, "/api/v1/me/profile"},
	{http.MethodGet, "/api/v1/tts"},
	{http.MethodPost, "/api/v1/me/lives/earn"},
	{http.MethodGet, "/api/v1/review/due"},
	{http.MethodGet, "/api/v1/review/summary"},
	{http.MethodPost, "/api/v1/review/answers"},
	{http.MethodPost, "/api/v1/review/words"},
	{http.MethodGet, "/api/v1/review/words"},
	{http.MethodGet, "/api/v1/path"},
	{http.MethodGet, "/api/v1/lessons/1"},
	{http.MethodPost, "/api/v1/exercises/1/answers"},
	{http.MethodGet, "/api/v1/exercises/1/hint"},
}

func TestProtectedRoutesRefuseWithoutToken(t *testing.T) {
	handler := testHandler()
	for _, r := range protectedRoutes {
		t.Run(r.method+" "+r.path, func(t *testing.T) {
			req := httptest.NewRequest(r.method, r.path, nil)
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)

			if rec.Code != http.StatusUnauthorized {
				t.Fatalf("без токена ждали 401, получили %d", rec.Code)
			}
			var body ErrorResponse
			if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
				t.Fatalf("ответ не JSON: %v", err)
			}
			if body.Error == "" {
				t.Fatal("в ответе пустое поле error")
			}
		})
	}
}

func TestProtectedRoutesRefuseWrongToken(t *testing.T) {
	handler := testHandler()
	for _, r := range protectedRoutes {
		t.Run(r.method+" "+r.path, func(t *testing.T) {
			req := httptest.NewRequest(r.method, r.path, nil)
			req.Header.Set("Authorization", "Bearer forged")
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)

			if rec.Code != http.StatusUnauthorized {
				t.Fatalf("с чужим токеном ждали 401, получили %d", rec.Code)
			}
		})
	}
}

// Схема без "Bearer" — тоже отказ: иначе сырой токен в заголовке прошёл бы.
func TestTokenWithoutBearerSchemeIsRefused(t *testing.T) {
	handler := testHandler()
	for _, header := range []string{"good-token", "Basic good-token", "Bearer", "bearer"} {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/me/profile", nil)
		req.Header.Set("Authorization", header)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("заголовок %q: ждали 401, получили %d", header, rec.Code)
		}
	}
}

// /health будит уснувший Render и обязан отвечать без токена и без базы.
func TestHealthNeedsNoToken(t *testing.T) {
	handler := testHandler()
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("ждали 200, получили %d", rec.Code)
	}
}

// /ready отличается от /health тем, что проверяет базу.
func TestReadyReportsBrokenDatabase(t *testing.T) {
	api := &API{tokens: stubTokens{token: "good-token", userID: 1}}
	handler := NewHandler(api, func(context.Context) error { return domain.ErrNotFound }, "")

	req := httptest.NewRequest(http.MethodGet, "/ready", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("при недоступной базе ждали 503, получили %d", rec.Code)
	}
}

// Неизвестный путь под /api/ отвечает JSON-ошибкой, а не страницей.
func TestUnknownAPIPathAnswersJSON(t *testing.T) {
	handler := testHandler()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/nothing-here", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("ждали 404, получили %d", rec.Code)
	}
	var body ErrorResponse
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("ответ не JSON: %v", err)
	}
	if body.Error == "" {
		t.Fatal("в ответе пустое поле error")
	}
}

// Браузер фронта ходит с другого домена, поэтому предполётный запрос
// обязан получить разрешение именно для него.
func TestCORSAllowsTheFrontendOrigin(t *testing.T) {
	handler := testHandler()
	req := httptest.NewRequest(http.MethodOptions, "/api/v1/me/profile", nil)
	req.Header.Set("Origin", "http://localhost:3000")
	req.Header.Set("Access-Control-Request-Method", http.MethodGet)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "http://localhost:3000" {
		t.Fatalf("ждали разрешение для фронта, получили %q", got)
	}
}

func TestCORSRefusesUnknownOrigin(t *testing.T) {
	handler := testHandler()
	req := httptest.NewRequest(http.MethodOptions, "/api/v1/me/profile", nil)
	req.Header.Set("Origin", "https://evil.example")
	req.Header.Set("Access-Control-Request-Method", http.MethodGet)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "" {
		t.Fatalf("чужой домен получил разрешение %q", got)
	}
}
