package httpapi

import (
	"net/http"
	"strconv"

	"github.com/madiaslanov/qazTil/internal/domain"
)

// ReviewDue godoc
// @Summary Карточки повторения, которые пора повторить
// @Description Ошибки и «почти» из уроков и слова из словаря по коробкам Лейтнера (1 → 3 → 7 → 14 → 30 дней). Без жизней и без XP.
// @Tags review
// @Produce json
// @Security BearerAuth
// @Param limit query int false "Сколько карточек (по умолчанию 10)"
// @Success 200 {object} ReviewDueResponse
// @Failure 401 {object} ErrorResponse
// @Router /review/due [get]
func (a *API) ReviewDue(w http.ResponseWriter, r *http.Request) {
	userID, ok := UserID(r.Context())
	if !ok {
		writeErr(w, domain.ErrUnauthorized)
		return
	}
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	session, err := a.review.Due(r.Context(), userID, limit)
	if err != nil {
		writeErr(w, err)
		return
	}
	out := ReviewDueResponse{
		DueCount: session.DueCount,
		Practice: toPractice(session.Practice),
		Cards:    make([]ReviewCardResponse, 0, len(session.Cards)),
	}
	for _, card := range session.Cards {
		out.Cards = append(out.Cards, ReviewCardResponse{
			ItemID:   card.Item.ID,
			Source:   string(card.Item.Source),
			Box:      card.Item.Box,
			Exercise: toExercise(card.Exercise),
		})
	}
	writeJSON(w, http.StatusOK, out)
}

// AnswerReview godoc
// @Summary Ответ на карточку повторения
// @Description Верный ответ (и «почти») поднимает карточку в следующую коробку, неверный возвращает в первую.
// @Tags review
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param body body ReviewAnswerRequest true "Ответ"
// @Success 200 {object} ReviewAnswerResponse
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Router /review/answers [post]
func (a *API) AnswerReview(w http.ResponseWriter, r *http.Request) {
	userID, ok := UserID(r.Context())
	if !ok {
		writeErr(w, domain.ErrUnauthorized)
		return
	}
	var req ReviewAnswerRequest
	if err := decode(w, r, &req); err != nil {
		writeErr(w, err)
		return
	}
	result, err := a.review.Answer(r.Context(), userID, req.ItemID, domain.ExerciseAnswer{
		Text:     req.Answer,
		OptionID: req.OptionID,
		Pairs:    req.Pairs,
		TileIDs:  req.TileIDs,
	})
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, ReviewAnswerResponse{
		Correct:  result.Judgement.Verdict.Accepted(),
		Verdict:  string(result.Judgement.Verdict),
		Expected: result.Judgement.Expected,
		Diff:     toDiff(result.Judgement.Diff),
		Box:      result.Item.Box,
		DueAt:    result.Item.DueAt,
		Practice: toPractice(result.Practice),
	})
}

// AddReviewWord godoc
// @Summary Добавить слово из словаря в повторение
// @Tags review
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param body body ReviewWordRequest true "Слово"
// @Success 200 {object} ReviewItemResponse
// @Failure 400 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Router /review/words [post]
func (a *API) AddReviewWord(w http.ResponseWriter, r *http.Request) {
	userID, ok := UserID(r.Context())
	if !ok {
		writeErr(w, domain.ErrUnauthorized)
		return
	}
	var req ReviewWordRequest
	if err := decode(w, r, &req); err != nil {
		writeErr(w, err)
		return
	}
	item, err := a.review.AddWord(r.Context(), userID, req.WordID)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, ReviewItemResponse{
		ItemID: item.ID, WordID: req.WordID, Box: item.Box,
		Status: string(domain.StatusOfBox(item.Box)), DueAt: item.DueAt,
	})
}

// ReviewWordStatuses godoc
// @Summary Статусы слов словаря: учу / знаю
// @Description Слова, которых нет в ответе, — новые.
// @Tags review
// @Produce json
// @Security BearerAuth
// @Success 200 {array} WordStatusResponse
// @Router /review/words [get]
func (a *API) ReviewWordStatuses(w http.ResponseWriter, r *http.Request) {
	userID, ok := UserID(r.Context())
	if !ok {
		writeErr(w, domain.ErrUnauthorized)
		return
	}
	statuses, err := a.review.WordStatuses(r.Context(), userID)
	if err != nil {
		writeErr(w, err)
		return
	}
	out := make([]WordStatusResponse, 0, len(statuses))
	for id, status := range statuses {
		out = append(out, WordStatusResponse{WordID: id, Status: string(status)})
	}
	writeJSON(w, http.StatusOK, out)
}

// EarnLife godoc
// @Summary Вернуть жизнь за практику
// @Description Нужно 8 верных из 10 последних ответов в повторении после прошлой такой жизни; не чаще раза в 30 минут.
// @Tags profile
// @Produce json
// @Security BearerAuth
// @Success 200 {object} StatsResponse
// @Failure 409 {object} ErrorResponse "lives_full или practice_needed"
// @Failure 429 {object} ErrorResponse "too_soon"
// @Router /me/lives/earn [post]
func (a *API) EarnLife(w http.ResponseWriter, r *http.Request) {
	userID, ok := UserID(r.Context())
	if !ok {
		writeErr(w, domain.ErrUnauthorized)
		return
	}
	stats, err := a.review.EarnLife(r.Context(), userID)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toStats(stats))
}

func toPractice(score domain.PracticeScore) PracticeResponse {
	return PracticeResponse{
		Correct: score.Correct, Total: score.Total,
		Needed: domain.PracticeNeeded, Window: domain.PracticeWindow,
		CanEarnLife: score.Earns(),
	}
}

// ReviewSummary godoc
// @Summary Сводка повторения: коробки памяти и последние фразы
// @Description shelves: new (ещё не отвечали), 1d, 3d, 7d, 14d — сколько фраз вернётся через столько дней. recent — последние фразы из уроков и словаря.
// @Tags review
// @Produce json
// @Security BearerAuth
// @Success 200 {object} ReviewSummaryResponse
// @Router /review/summary [get]
func (a *API) ReviewSummary(w http.ResponseWriter, r *http.Request) {
	userID, ok := UserID(r.Context())
	if !ok {
		writeErr(w, domain.ErrUnauthorized)
		return
	}
	view, err := a.review.Summary(r.Context(), userID)
	if err != nil {
		writeErr(w, err)
		return
	}
	out := ReviewSummaryResponse{
		Total:   view.Total,
		Shelves: make([]ReviewShelfResponse, 0, len(view.Shelves)),
		Recent:  make([]ReviewLineResponse, 0, len(view.Recent)),
	}
	for _, shelf := range view.Shelves {
		out.Shelves = append(out.Shelves, ReviewShelfResponse{Key: shelf.Key, Count: shelf.Count})
	}
	for _, line := range view.Recent {
		out.Recent = append(out.Recent, ReviewLineResponse{
			ItemID: line.Item.ID, Source: string(line.Item.Source), Box: line.Item.Box,
			DueAt: line.Item.DueAt, Kazakh: line.Gloss.Kazakh, Russian: line.Gloss.Russian,
		})
	}
	writeJSON(w, http.StatusOK, out)
}
