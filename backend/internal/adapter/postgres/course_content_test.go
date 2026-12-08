package postgres

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/madiaslanov/qazTil/internal/domain"
)

// Тест читает сид так, как его отдаст API, и проверяет то, что в тексте
// легко испортить руками: ключи ответов, дубли и порядок плиток.
func TestCourseContentIsConsistent(t *testing.T) {
	for _, situation := range courseStarter {
		if len(situation.lessons) < 3 {
			t.Errorf("%s: уроков %d, ждали не меньше трёх", situation.slug, len(situation.lessons))
		}
		last := situation.lessons[len(situation.lessons)-1]
		for _, exercise := range last.exercises {
			if exercise.kind != "dialogue" {
				t.Errorf("%s: последний урок %q должен быть диалогом, а в нём %s", situation.slug, last.titleRU, exercise.kind)
			}
		}

		for _, lesson := range situation.lessons {
			// До восьми своих упражнений и до двух на слух в конце.
			if n := len(lesson.exercises); n < 5 || n > 10 {
				t.Errorf("%s/%s: упражнений %d, ждали от 5 до 10", situation.slug, lesson.titleRU, n)
			}
			seen := map[string]bool{}
			for _, exercise := range lesson.exercises {
				id := lesson.titleRU + " | " + exercise.kind + " | " + exercise.prompt
				if seen[id] {
					t.Errorf("повтор в уроке: %s", id)
				}
				seen[id] = true
				checkExercise(t, id, exercise)
			}
		}
	}
}

func checkExercise(t *testing.T, id string, e courseExercise) {
	t.Helper()
	switch e.kind {
	case "translate":
		t.Errorf("%s: печатать перевод больше не нужно", id)
	case "choice", "listen_choice":
		count := 0
		for _, option := range e.options {
			if option == e.answer {
				count++
			}
		}
		if count != 1 {
			t.Errorf("%s: верный вариант встречается %d раз", id, count)
		}
		if len(e.options) < 3 {
			t.Errorf("%s: вариантов %d, ждали не меньше трёх", id, len(e.options))
		}
		unique := map[string]bool{}
		for _, option := range e.options {
			if unique[option] {
				t.Errorf("%s: вариант %q повторён", id, option)
			}
			unique[option] = true
		}
	case "assemble", "listen_assemble":
		checkAssembleKey(t, id, e)
	case "dialogue":
		checkDialogueKey(t, id, e)
	case "match":
		if len(e.pairs) != len(e.pairsLeft) || len(e.pairsLeft) != len(e.pairsRight) {
			t.Errorf("%s: колонки и ключ разной длины", id)
		}
		right := map[string]string{}
		for _, item := range e.pairsRight {
			right[item.id] = item.text
		}
		left := map[string]string{}
		for _, item := range e.pairsLeft {
			left[item.id] = item.text
		}
		for _, p := range e.pairs {
			if left[p[0]] == "" || right[p[1]] == "" {
				t.Errorf("%s: ключ ссылается на несуществующую пару %v", id, p)
			}
		}
		// Правая колонка не должна стоять напротив своих пар.
		same := 0
		for i := range e.pairsLeft {
			if e.pairsRight[i].id == strings.Replace(e.pairsLeft[i].id, "l", "r", 1) {
				same++
			}
		}
		if same == len(e.pairsLeft) {
			t.Errorf("%s: пары стоят друг напротив друга", id)
		}
	default:
		t.Errorf("%s: неизвестный тип %q", id, e.kind)
	}
}

// tilesOf разбирает плитки упражнения из того, что уйдёт клиенту.
func tilesOf(t *testing.T, id string, e courseExercise) (map[string]string, []string) {
	t.Helper()
	payload, _, err := e.payload()
	if err != nil {
		t.Fatalf("%s: %v", id, err)
	}
	var decoded struct {
		Tiles []map[string]string `json:"tiles"`
	}
	if err := json.Unmarshal([]byte(payload), &decoded); err != nil {
		t.Fatalf("%s: %v", id, err)
	}
	text := map[string]string{}
	bank := make([]string, 0, len(decoded.Tiles))
	for _, item := range decoded.Tiles {
		text[item["id"]] = item["text"]
		bank = append(bank, item["text"])
	}
	return text, bank
}

func checkAssembleKey(t *testing.T, id string, e courseExercise) {
	t.Helper()
	text, bank := tilesOf(t, id, e)
	_, key, _ := e.payload()
	var order []string
	if err := json.Unmarshal([]byte(key), &order); err != nil {
		t.Fatalf("%s: %v", id, err)
	}
	words := make([]string, 0, len(order))
	for _, tileID := range order {
		word, ok := text[tileID]
		if !ok {
			t.Fatalf("%s: в ключе плитка %s, которой нет", id, tileID)
		}
		words = append(words, word)
	}
	if len(text) <= len(order) {
		t.Errorf("%s: в банке нет лишнего слова", id)
	}
	if inOrder(bank, words) {
		t.Errorf("%s: слова уже стоят по порядку (%s)", id, strings.Join(words, " "))
	}
}

func checkDialogueKey(t *testing.T, id string, e courseExercise) {
	t.Helper()
	if e.speaker == "" || e.hint == "" || e.goal == "" {
		t.Errorf("%s: у реплики нет говорящего, подсказки к реплике или цели", id)
	}
	text, bank := tilesOf(t, id, e)
	_, key, _ := e.payload()
	var variants [][]string
	if err := json.Unmarshal([]byte(key), &variants); err != nil {
		t.Fatalf("%s: ключ диалога должен быть списком ответов: %v", id, err)
	}
	if len(variants) != len(e.replies) {
		t.Fatalf("%s: ответов в ключе %d, а в сиде %d", id, len(variants), len(e.replies))
	}
	longest := 0
	for n, variant := range variants {
		words := make([]string, 0, len(variant))
		for _, tileID := range variant {
			word, ok := text[tileID]
			if !ok {
				t.Fatalf("%s: в ответе %d плитка %s, которой нет", id, n+1, tileID)
			}
			words = append(words, word)
		}
		// Ответ из плиток читается как тот, что написан в сиде.
		want := strings.ToLower(strings.Join(replyWords(e.replies[n]), " "))
		if got := strings.ToLower(strings.Join(words, " ")); got != want {
			t.Errorf("%s: ответ %d собрался как %q, ждали %q", id, n+1, got, want)
		}
		if len(variant) > longest {
			longest = len(variant)
		}
	}
	if len(bank) <= longest {
		t.Errorf("%s: в банке нет лишних слов", id)
	}
	first := replyWords(e.replies[0])
	lower := make([]string, len(bank))
	for i, word := range bank {
		lower[i] = strings.ToLower(word)
	}
	firstLower := make([]string, len(first))
	for i, word := range first {
		firstLower[i] = strings.ToLower(word)
	}
	// У ответа из одного слова нет порядка, который можно перепутать.
	if len(first) > 1 && inOrder(lower, firstLower) {
		t.Errorf("%s: первый ответ уже лежит в банке по порядку", id)
	}
}

func TestListeningExercisesFollowEachLesson(t *testing.T) {
	for _, situation := range courseStarter {
		for _, lesson := range situation.lessons {
			dialogue, listening := false, 0
			for _, e := range lesson.exercises {
				if e.kind == "dialogue" {
					dialogue = true
				}
				if e.kind == "listen_choice" || e.kind == "listen_assemble" {
					listening++
					if e.audio == "" {
						t.Errorf("%s/%s: %s без аудио", situation.slug, lesson.titleKK, e.kind)
					}
				}
			}
			if dialogue && listening > 0 {
				t.Errorf("%s/%s: аудио в диалоговом уроке", situation.slug, lesson.titleKK)
			}
			if !dialogue && listening == 0 {
				t.Errorf("%s/%s: нет упражнения на слух", situation.slug, lesson.titleKK)
			}
		}
	}
}

func TestListeningKeysAreRight(t *testing.T) {
	for _, situation := range courseStarter {
		for _, lesson := range situation.lessons {
			for _, e := range lesson.exercises {
				if e.kind != "listen_choice" && e.kind != "listen_assemble" {
					continue
				}
				payload, key, err := e.payload()
				if err != nil {
					t.Fatal(err)
				}
				exercise := domain.Exercise{Kind: e.kind, Answer: key, Payload: []byte(payload)}
				answer := domain.ExerciseAnswer{OptionID: key}
				if e.kind == "listen_assemble" {
					answer = domain.ExerciseAnswer{TileIDs: e.order}
				}
				ok, _, err := domain.CheckAnswer(exercise, answer)
				if err != nil || !ok {
					t.Errorf("%s/%s: ключ %s не сходится: %v", situation.slug, lesson.titleKK, e.kind, err)
				}
			}
		}
	}
}

func TestListeningOnlyOnSpeakablePhrases(t *testing.T) {
	for _, situation := range courseStarter {
		for _, lesson := range situation.lessons {
			for _, e := range lesson.exercises {
				if e.audio != "" && !domain.Speakable(e.audio) {
					t.Errorf("%s/%s: %q слишком коротко для озвучки", situation.slug, lesson.titleKK, e.audio)
				}
			}
		}
	}
}
