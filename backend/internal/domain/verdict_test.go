package domain

import (
	"encoding/json"
	"reflect"
	"testing"
)

func assembleExercise(t *testing.T, words []string) Exercise {
	t.Helper()
	tiles := make([]ExerciseItem, 0, len(words))
	order := make([]string, 0, len(words))
	for i, word := range words {
		id := string(rune('a' + i))
		tiles = append(tiles, ExerciseItem{ID: id, Text: word})
		order = append(order, id)
	}
	payload, _ := json.Marshal(ExercisePayload{Tiles: tiles})
	key, _ := json.Marshal(order)
	return Exercise{Kind: ExerciseAssemble, Answer: string(key), Payload: payload}
}

func TestJudgeTranslate(t *testing.T) {
	ex := Exercise{Kind: ExerciseTranslate, Answer: "Қарным ашты"}
	cases := []struct {
		answer string
		want   Verdict
	}{
		{"қарным  ашты", VerdictCorrect},
		{"Карным ашты", VerdictNear}, // к вместо қ
		{"Қарным ашт", VerdictNear},  // одна опечатка
		{"Қарным ашты!", VerdictNear},
		{"Рақмет", VerdictWrong},
	}
	for _, tc := range cases {
		got, err := Judge(ex, ExerciseAnswer{Text: tc.answer})
		if err != nil {
			t.Fatal(err)
		}
		if got.Verdict != tc.want {
			t.Errorf("%q: verdict %s, want %s", tc.answer, got.Verdict, tc.want)
		}
		if tc.want != VerdictCorrect && len(got.Diff) == 0 {
			t.Errorf("%q: diff is empty", tc.answer)
		}
	}
	// Короткое слово с опечаткой — уже другое слово.
	short := Exercise{Kind: ExerciseTranslate, Answer: "Су"}
	if got, _ := Judge(short, ExerciseAnswer{Text: "Ет"}); got.Verdict != VerdictWrong {
		t.Fatalf("short word: %s", got.Verdict)
	}
}

func TestJudgeAssembleSwapIsNear(t *testing.T) {
	ex := assembleExercise(t, []string{"мен", "шай", "ішкім", "келеді"})
	got, err := Judge(ex, ExerciseAnswer{TileIDs: []string{"a", "c", "b", "d"}})
	if err != nil {
		t.Fatal(err)
	}
	if got.Verdict != VerdictNear || got.Expected != "мен шай ішкім келеді" {
		t.Fatalf("judgement = %+v", got)
	}
	wrong, _ := Judge(ex, ExerciseAnswer{TileIDs: []string{"d", "c", "b", "a"}})
	if wrong.Verdict != VerdictWrong {
		t.Fatalf("reversed line: %s", wrong.Verdict)
	}
	right, _ := Judge(ex, ExerciseAnswer{TileIDs: []string{"a", "b", "c", "d"}})
	if right.Verdict != VerdictCorrect || right.Diff != nil {
		t.Fatalf("right line: %+v", right)
	}
}

func TestDiffRuns(t *testing.T) {
	got := diff(splitRunes("карным"), splitRunes("қарным"), "")
	want := []DiffPart{{DiffExtra, "к"}, {DiffMissing, "қ"}, {DiffSame, "арным"}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("diff = %+v", got)
	}
}

func TestHintFor(t *testing.T) {
	ex := assembleExercise(t, []string{"мен", "шай"})
	if hint, err := HintFor(ex); err != nil || hint.FirstTileID != "a" {
		t.Fatalf("assemble hint = %+v err=%v", hint, err)
	}
	payload, _ := json.Marshal(ExercisePayload{Options: []ExerciseItem{{ID: "o1", Text: "a"}, {ID: "o2", Text: "b"}}})
	choice := Exercise{Kind: ExerciseChoice, Answer: "o1", Payload: payload}
	if hint, err := HintFor(choice); err != nil || hint.RemoveOptionID != "o2" {
		t.Fatalf("choice hint = %+v err=%v", hint, err)
	}
	if _, err := HintFor(Exercise{Kind: ExerciseMatch}); err == nil {
		t.Fatal("match must have no hint")
	}
}
