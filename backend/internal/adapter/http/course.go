package httpapi

import (
	"net/http"

	"github.com/madiaslanov/qazTil/internal/domain"
)

// ListUnits godoc
// @Summary Список юнитов
// @Tags course
// @Produce json
// @Success 200 {array} UnitResponse
// @Failure 500 {object} ErrorResponse
// @Router /units [get]
func (a *API) ListUnits(w http.ResponseWriter, r *http.Request) {
	items, err := a.course.ListUnits(r.Context())
	if err != nil {
		writeErr(w, err)
		return
	}
	out := make([]UnitResponse, 0, len(items))
	for _, item := range items {
		out = append(out, toUnit(item))
	}
	writeJSON(w, http.StatusOK, out)
}

// GetUnit godoc
// @Summary Юнит и его уроки
// @Tags course
// @Produce json
// @Param id path int true "ID"
// @Success 200 {object} UnitDetailResponse
// @Failure 400 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Router /units/{id} [get]
func (a *API) GetUnit(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	item, lessons, err := a.course.OpenUnit(r.Context(), id)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, UnitDetailResponse{
		UnitResponse: toUnit(item),
		Lessons:      toLessons(lessons),
	})
}

// ListLessons godoc
// @Summary Уроки юнита
// @Tags course
// @Produce json
// @Param id path int true "ID юнита"
// @Success 200 {array} LessonResponse
// @Failure 400 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Router /units/{id}/lessons [get]
func (a *API) ListLessons(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	lessons, err := a.course.Lessons(r.Context(), id)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toLessons(lessons))
}

// GetLesson godoc
// @Summary Урок и его упражнения
// @Description Правильный ответ в упражнение не входит. Его возвращает проверка.
// @Tags course
// @Produce json
// @Param id path int true "ID"
// @Success 200 {object} LessonDetailResponse
// @Failure 400 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Router /lessons/{id} [get]
func (a *API) GetLesson(w http.ResponseWriter, r *http.Request) {
	userID, ok := UserID(r.Context())
	if !ok {
		writeErr(w, domain.ErrUnauthorized)
		return
	}
	id, err := pathID(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	view, err := a.path.Lesson(r.Context(), userID, id)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, LessonDetailResponse{
		LessonResponse: toLesson(view.Lesson),
		Exercises:      toExercises(view.Exercises),
		State:          view.State,
		ResumePosition: view.ResumePosition,
		Correct:        view.Correct,
		Total:          view.Total,
		Lives:          view.Lives,
		MaxLives:       view.MaxLives,
	})
}

// ListExercises godoc
// @Summary Упражнения урока
// @Tags course
// @Produce json
// @Param id path int true "ID урока"
// @Success 200 {array} ExerciseResponse
// @Failure 400 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Router /lessons/{id}/exercises [get]
func (a *API) ListExercises(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	exercises, err := a.course.Exercises(r.Context(), id)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toExercises(exercises))
}

// AnswerExercise godoc
// @Summary Проверить ответ на упражнение
// @Tags course
// @Accept json
// @Produce json
// @Param id path int true "ID упражнения"
// @Param body body ExerciseAnswerRequest true "Ответ"
// @Security BearerAuth
// @Success 200 {object} ExerciseAnswerResponse
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 409 {object} ErrorResponse
// @Router /exercises/{id}/answers [post]
func (a *API) AnswerExercise(w http.ResponseWriter, r *http.Request) {
	userID, ok := UserID(r.Context())
	if !ok {
		writeErr(w, domain.ErrUnauthorized)
		return
	}
	id, err := pathID(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	var req ExerciseAnswerRequest
	if err := decode(w, r, &req); err != nil {
		writeErr(w, err)
		return
	}
	result, err := a.attempts.Answer(r.Context(), userID, id, domain.ExerciseAnswer{
		Text:     req.Answer,
		OptionID: req.OptionID,
		Pairs:    req.Pairs,
		TileIDs:  req.TileIDs,
	}, req.HintUsed)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, ExerciseAnswerResponse{
		Correct:         result.Correct,
		Verdict:         string(result.Verdict),
		Diff:            toDiff(result.Diff),
		Expected:        result.Expected,
		Lives:           result.Lives,
		MaxLives:        result.MaxLives,
		LessonFailed:    result.LessonFailed,
		LessonCompleted: result.LessonCompleted,
		XPEarned:        result.XPEarned,
		Streak:          result.Streak,
		StreakIncreased: result.StreakIncreased,
		NextLessonID:    result.NextLessonID,
	})
}

func toUnit(item domain.Unit) UnitResponse {
	return UnitResponse{
		ID:          item.ID,
		SituationID: item.SituationID,
		TitleKK:     item.TitleKK,
		TitleRU:     item.TitleRU,
		Description: item.Description,
		Position:    item.Position,
		LessonCount: item.LessonCount,
	}
}

func toLessons(items []domain.Lesson) []LessonResponse {
	out := make([]LessonResponse, 0, len(items))
	for _, item := range items {
		out = append(out, toLesson(item))
	}
	return out
}

func toLesson(item domain.Lesson) LessonResponse {
	return LessonResponse{
		ID:          item.ID,
		UnitID:      item.UnitID,
		TitleKK:     item.TitleKK,
		TitleRU:     item.TitleRU,
		Description: item.Description,
		Position:    item.Position,
	}
}

func toExercises(items []domain.Exercise) []ExerciseResponse {
	out := make([]ExerciseResponse, 0, len(items))
	for _, item := range items {
		out = append(out, toExercise(item))
	}
	return out
}

// toExercise fills only the fields of the exercise's own kind. The answer key
// lives in domain.Exercise.Answer and has no field here, so it cannot leak.
func toExercise(item domain.Exercise) ExerciseResponse {
	out := ExerciseResponse{
		ID:       item.ID,
		LessonID: item.LessonID,
		Kind:     item.Kind,
		Prompt:   item.Prompt,
		Position: item.Position,
	}
	payload, err := item.DecodePayload()
	if err != nil {
		// A payload that cannot be read is served as an exercise without
		// pieces rather than failing the whole lesson.
		return out
	}
	switch item.Kind {
	case domain.ExerciseChoice:
		out.Options = toItems(payload.Options)
		if len(out.Options) == 0 && len(item.Options) > 0 {
			out.LegacyOptions = item.Options
		}
	case domain.ExerciseDialogue:
		out.Tiles = toItems(payload.Tiles)
		out.Speaker = payload.Speaker
		out.Hint = payload.Hint
		out.Goal = payload.Goal
		out.Help = payload.Help
	case domain.ExerciseMatch:
		out.PairsLeft = toItems(payload.PairsLeft)
		out.PairsRight = toItems(payload.PairsRight)
	case domain.ExerciseAssemble:
		out.Tiles = toItems(payload.Tiles)
	case domain.ExerciseListenChoice:
		out.Options = toItems(payload.Options)
		out.Audio = payload.Audio
	case domain.ExerciseListenAssemble:
		out.Tiles = toItems(payload.Tiles)
		out.Audio = payload.Audio
	}
	return out
}

func toItems(items []domain.ExerciseItem) []ExerciseItemResponse {
	if len(items) == 0 {
		return nil
	}
	out := make([]ExerciseItemResponse, 0, len(items))
	for _, item := range items {
		out = append(out, ExerciseItemResponse{ID: item.ID, Text: item.Text})
	}
	return out
}

func toDiff(parts []domain.DiffPart) []DiffPartResponse {
	out := make([]DiffPartResponse, 0, len(parts))
	for _, part := range parts {
		out = append(out, DiffPartResponse{Op: part.Op, Text: part.Text})
	}
	return out
}

// ExerciseHint godoc
// @Summary Подсказка к упражнению
// @Description Убрать один неверный вариант (choice), первая плитка (сборка, диалог) или первая буква (translate). Ответ с подсказкой отправляют с hint_used: true — он даёт половину XP.
// @Tags course
// @Produce json
// @Security BearerAuth
// @Param id path int true "ID упражнения"
// @Success 200 {object} HintResponse
// @Failure 400 {object} ErrorResponse "у типа нет подсказки"
// @Failure 404 {object} ErrorResponse
// @Router /exercises/{id}/hint [get]
func (a *API) ExerciseHint(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	hint, err := a.attempts.Hint(r.Context(), id)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, HintResponse{
		RemoveOptionID: hint.RemoveOptionID,
		FirstTileID:    hint.FirstTileID,
		FirstLetter:    hint.FirstLetter,
	})
}
