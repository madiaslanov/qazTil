package httpapi

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	httpSwagger "github.com/swaggo/http-swagger/v2"

	_ "github.com/madiaslanov/qazTil/internal/adapter/http/docs"
	"github.com/madiaslanov/qazTil/internal/domain"
	"github.com/madiaslanov/qazTil/internal/usecase"
)

// API is the HTTP adapter over the use cases.
type API struct {
	categories *usecase.CategoryService
	words      *usecase.WordService
	quizzes    *usecase.QuizService
	progress   *usecase.ProgressService
	situations *usecase.SituationService
	course     *usecase.CourseService
	path       *usecase.PathService
	attempts   *usecase.AttemptService
	auth       *usecase.AuthService
	profile    *usecase.ProfileService
	speech     *usecase.SpeechService
	review     *usecase.ReviewService
	tokens     domain.TokenIssuer
	webDir     string
	origins    []string
}

func NewAPI(
	categories *usecase.CategoryService,
	words *usecase.WordService,
	quizzes *usecase.QuizService,
	progress *usecase.ProgressService,
	situations *usecase.SituationService,
	course *usecase.CourseService,
	path *usecase.PathService,
	attempts *usecase.AttemptService,
	auth *usecase.AuthService,
	profile *usecase.ProfileService,
	speech *usecase.SpeechService,
	review *usecase.ReviewService,
	tokens domain.TokenIssuer,
	webDir string,
	origins []string,
) *API {
	return &API{
		categories: categories,
		words:      words,
		quizzes:    quizzes,
		progress:   progress,
		situations: situations,
		course:     course,
		path:       path,
		attempts:   attempts,
		auth:       auth,
		profile:    profile,
		speech:     speech,
		review:     review,
		tokens:     tokens,
		webDir:     webDir,
		origins:    origins,
	}
}

// NewHandler wires JSON routes, Swagger UI, the static page and a readiness check.
func NewHandler(api *API, ready func(context.Context) error, webDir string) http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	// Фронтенд живёт на своём домене (Vercel), поэтому браузеру нужен CORS.
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   api.origins,
		AllowedMethods:   []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodDelete, http.MethodOptions},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type"},
		AllowCredentials: false,
		MaxAge:           300,
	}))

	// /health — живость процесса без базы: им фронт будит уснувший Render,
	// и он же служит health check. /ready проверяет ещё и базу.
	r.Get("/health", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	r.Get("/ready", healthHandler(ready))

	r.Route("/api/v1", func(r chi.Router) {
		r.Route("/auth", func(r chi.Router) {
			r.Post("/register", api.Register)
			r.Post("/login", api.Login)
			r.With(api.RequireUser).Get("/me", api.Me)
		})

		r.Get("/categories", api.ListCategories)
		r.Post("/categories", api.CreateCategory)
		r.Get("/categories/{id}", api.GetCategory)
		r.Put("/categories/{id}", api.UpdateCategory)
		r.Delete("/categories/{id}", api.DeleteCategory)

		r.Get("/words", api.ListWords)
		r.Post("/words", api.CreateWord)
		r.Get("/words/{id}", api.GetWord)
		r.Put("/words/{id}", api.UpdateWord)
		r.Delete("/words/{id}", api.DeleteWord)

		r.Post("/quizzes", api.StartQuiz)
		r.Get("/quizzes/{id}", api.GetQuiz)
		r.Post("/quizzes/{id}/answers", api.AnswerQuiz)

		r.With(api.RequireUser).Get("/progress", api.ListProgress)
		r.With(api.RequireUser).Get("/me/stats", api.Stats)
		r.With(api.RequireUser).Get("/me/activity", api.Activity)
		r.With(api.RequireUser).Get("/me/profile", api.GetProfile)
		r.With(api.RequireUser).Put("/me/profile", api.UpdateProfile)
		r.With(api.RequireUser).Get("/tts", api.Speak)
		r.With(api.RequireUser).Post("/me/lives/earn", api.EarnLife)

		r.With(api.RequireUser).Get("/review/due", api.ReviewDue)
		r.With(api.RequireUser).Get("/review/summary", api.ReviewSummary)
		r.With(api.RequireUser).Post("/review/answers", api.AnswerReview)
		r.With(api.RequireUser).Post("/review/words", api.AddReviewWord)
		r.With(api.RequireUser).Get("/review/words", api.ReviewWordStatuses)

		r.Get("/situations", api.ListSituations)
		r.Get("/situations/{id}", api.GetSituation)
		r.Get("/situations/{id}/words", api.ListSituationWords)

		r.With(api.RequireUser).Get("/path", api.GetPath)
		r.Get("/units", api.ListUnits)
		r.Get("/units/{id}", api.GetUnit)
		r.Get("/units/{id}/lessons", api.ListLessons)
		r.With(api.RequireUser).Get("/lessons/{id}", api.GetLesson)
		r.Get("/lessons/{id}/exercises", api.ListExercises)
		r.With(api.RequireUser).Post("/exercises/{id}/answers", api.AnswerExercise)
		r.With(api.RequireUser).Get("/exercises/{id}/hint", api.ExerciseHint)
	})

	r.Get("/swagger/*", httpSwagger.Handler(httpSwagger.URL("/swagger/doc.json")))

	var files http.Handler
	if webDir != "" {
		files = http.FileServer(http.Dir(webDir))
	}
	r.NotFound(func(w http.ResponseWriter, req *http.Request) {
		if files == nil || strings.HasPrefix(req.URL.Path, "/api/") {
			writeJSON(w, http.StatusNotFound, ErrorResponse{Error: "не найдено"})
			return
		}
		// Hide io.ReaderFrom. chi's writer makes FileServer stop after the first 512 bytes.
		files.ServeHTTP(plainWriter{w}, req)
	})
	return r
}

func healthHandler(ready func(context.Context) error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if err := ready(ctx); err != nil {
			writeJSON(w, http.StatusServiceUnavailable, ErrorResponse{Error: "база недоступна"})
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	}
}
