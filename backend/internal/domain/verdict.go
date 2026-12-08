package domain

import (
	"encoding/json"
	"strings"
	"unicode/utf8"
)

// Verdict is how close an answer came.
type Verdict string

const (
	VerdictCorrect Verdict = "correct"
	// VerdictNear is counted as right — no life is lost and XP is earned — but
	// the learner is shown what differed: case, a simplified Kazakh letter,
	// one typo, or two neighbouring words swapped.
	VerdictNear  Verdict = "near"
	VerdictWrong Verdict = "wrong"
)

// Accepted reports whether the verdict counts as a right answer.
func (v Verdict) Accepted() bool {
	return v == VerdictCorrect || v == VerdictNear
}

// Diff ops: Same is shared by both lines, Missing is in the expected line
// only, Extra is in the learner's line only.
const (
	DiffSame    = "same"
	DiffMissing = "missing"
	DiffExtra   = "extra"
)

// DiffPart is one run of the comparison between the learner's answer and the
// expected one: characters for typed text, words for tiles.
type DiffPart struct {
	Op   string `json:"op"`
	Text string `json:"text"`
}

// Judgement is the full result of checking one answer.
type Judgement struct {
	Verdict  Verdict
	Expected string
	// Diff is filled when the answer can be compared piece by piece (typed
	// text, tiles); it is empty for a picked option or matched pairs.
	Diff []DiffPart
}

// Judge checks an answer and grades how close it came.
func Judge(exercise Exercise, answer ExerciseAnswer) (Judgement, error) {
	correct, expected, err := CheckAnswer(exercise, answer)
	if err != nil {
		return Judgement{}, err
	}
	out := Judgement{Verdict: VerdictWrong, Expected: expected}
	if correct {
		out.Verdict = VerdictCorrect
	}
	switch exercise.Kind {
	case ExerciseTranslate:
		got := normalizeLine(answer.Text)
		want := normalizeLine(exercise.Answer)
		if !correct && nearText(got, want) {
			out.Verdict = VerdictNear
		}
		if out.Verdict != VerdictCorrect {
			out.Diff = diff(splitRunes(got), splitRunes(want), "")
		}
	case ExerciseAssemble, ExerciseListenAssemble, ExerciseDialogue:
		got := tileWords(exercise, answer.TileIDs)
		want, ok := closestVariant(exercise, got)
		if !ok {
			break
		}
		if !correct && oneSwapApart(got, want) {
			out.Verdict = VerdictNear
			out.Expected = strings.Join(want, " ")
		}
		if out.Verdict != VerdictCorrect {
			out.Diff = diff(got, want, " ")
		}
	}
	return out, nil
}

// kazakhFold maps letters a Russian keyboard user often types instead.
var kazakhFold = strings.NewReplacer(
	"ә", "а", "ғ", "г", "қ", "к", "ң", "н", "ө", "о",
	"ұ", "у", "ү", "у", "һ", "х", "і", "и", "ё", "е",
)

func foldLine(line string) string {
	line = strings.ToLower(line)
	line = strings.Map(func(r rune) rune {
		switch r {
		case ',', '.', '!', '?', ';', ':', '«', '»', '"', '—', '-':
			return -1
		}
		return r
	}, line)
	return kazakhFold.Replace(strings.Join(strings.Fields(line), " "))
}

// nearText: equal once folded, or one edit apart in a line long enough for
// one edit to be a typo rather than a different word.
func nearText(got, want string) bool {
	if got == "" || want == "" {
		return false
	}
	a, b := foldLine(got), foldLine(want)
	if a == b {
		return true
	}
	return utf8.RuneCountInString(b) >= 4 && editDistance([]rune(a), []rune(b)) <= 1
}

func editDistance(a, b []rune) int {
	prev := make([]int, len(b)+1)
	cur := make([]int, len(b)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(a); i++ {
		cur[0] = i
		for j := 1; j <= len(b); j++ {
			cost := 1
			if a[i-1] == b[j-1] {
				cost = 0
			}
			cur[j] = min(prev[j]+1, cur[j-1]+1, prev[j-1]+cost)
		}
		prev, cur = cur, prev
	}
	return prev[len(b)]
}

func tileWords(exercise Exercise, ids []string) []string {
	payload, err := exercise.DecodePayload()
	if err != nil {
		return nil
	}
	text := itemText(payload.Tiles)
	out := make([]string, 0, len(ids))
	for _, id := range ids {
		out = append(out, text[id])
	}
	return out
}

// closestVariant returns the accepted line nearest to the learner's: the only
// one for assemble, the best of several for a dialogue.
func closestVariant(exercise Exercise, got []string) ([]string, bool) {
	var variants [][]string
	switch exercise.Kind {
	case ExerciseAssemble, ExerciseListenAssemble:
		var order []string
		if err := json.Unmarshal([]byte(exercise.Answer), &order); err != nil {
			return nil, false
		}
		variants = [][]string{order}
	case ExerciseDialogue:
		if err := json.Unmarshal([]byte(exercise.Answer), &variants); err != nil {
			return nil, false
		}
	}
	best, bestScore := []string(nil), -1
	for _, ids := range variants {
		words := tileWords(exercise, ids)
		score := len(lcs(got, words))
		if score > bestScore {
			best, bestScore = words, score
		}
	}
	return best, best != nil
}

// oneSwapApart: the same words with exactly two neighbours swapped.
func oneSwapApart(got, want []string) bool {
	if len(got) != len(want) || len(got) < 2 {
		return false
	}
	first := -1
	for i := range got {
		if !strings.EqualFold(got[i], want[i]) {
			first = i
			break
		}
	}
	if first < 0 || first+1 >= len(got) {
		return false
	}
	if !strings.EqualFold(got[first], want[first+1]) || !strings.EqualFold(got[first+1], want[first]) {
		return false
	}
	for i := first + 2; i < len(got); i++ {
		if !strings.EqualFold(got[i], want[i]) {
			return false
		}
	}
	return true
}

func splitRunes(line string) []string {
	out := make([]string, 0, len(line))
	for _, r := range line {
		out = append(out, string(r))
	}
	return out
}

// lcs returns index pairs of the longest common subsequence (case-insensitive).
func lcs(a, b []string) [][2]int {
	n, m := len(a), len(b)
	dp := make([][]int, n+1)
	for i := range dp {
		dp[i] = make([]int, m+1)
	}
	for i := n - 1; i >= 0; i-- {
		for j := m - 1; j >= 0; j-- {
			if strings.EqualFold(a[i], b[j]) {
				dp[i][j] = dp[i+1][j+1] + 1
			} else {
				dp[i][j] = max(dp[i+1][j], dp[i][j+1])
			}
		}
	}
	var out [][2]int
	for i, j := 0, 0; i < n && j < m; {
		switch {
		case strings.EqualFold(a[i], b[j]):
			out = append(out, [2]int{i, j})
			i++
			j++
		case dp[i+1][j] >= dp[i][j+1]:
			i++
		default:
			j++
		}
	}
	return out
}

// diff lists the learner's pieces (got) against the expected ones (want),
// merging neighbouring pieces with the same op; sep joins pieces in a run.
func diff(got, want []string, sep string) []DiffPart {
	var parts []DiffPart
	push := func(op, text string) {
		if n := len(parts); n > 0 && parts[n-1].Op == op {
			parts[n-1].Text += sep + text
			return
		}
		parts = append(parts, DiffPart{Op: op, Text: text})
	}
	i, j := 0, 0
	for _, pair := range lcs(got, want) {
		for ; i < pair[0]; i++ {
			push(DiffExtra, got[i])
		}
		for ; j < pair[1]; j++ {
			push(DiffMissing, want[j])
		}
		push(DiffSame, want[j])
		i, j = i+1, j+1
	}
	for ; i < len(got); i++ {
		push(DiffExtra, got[i])
	}
	for ; j < len(want); j++ {
		push(DiffMissing, want[j])
	}
	return parts
}

// Hint reveals one small piece of the answer: a wrong option to drop for a
// choice, the first tile for tiles, the first letter for typed text. Taking
// it halves the XP of a right answer (hint_used).
type Hint struct {
	// RemoveOptionID is a wrong option the client may grey out.
	RemoveOptionID string
	// FirstTileID is the tile the answer starts with.
	FirstTileID string
	// FirstLetter starts a typed answer.
	FirstLetter string
}

// HintFor picks the hint for an exercise. Match exercises have none.
func HintFor(exercise Exercise) (Hint, error) {
	switch exercise.Kind {
	case ExerciseChoice, ExerciseListenChoice:
		payload, err := exercise.DecodePayload()
		if err != nil {
			return Hint{}, err
		}
		for _, option := range payload.Options {
			if option.ID != exercise.Answer {
				return Hint{RemoveOptionID: option.ID}, nil
			}
		}
	case ExerciseAssemble, ExerciseListenAssemble:
		var order []string
		if err := json.Unmarshal([]byte(exercise.Answer), &order); err == nil && len(order) > 0 {
			return Hint{FirstTileID: order[0]}, nil
		}
	case ExerciseDialogue:
		var variants [][]string
		if err := json.Unmarshal([]byte(exercise.Answer), &variants); err == nil && len(variants) > 0 && len(variants[0]) > 0 {
			return Hint{FirstTileID: variants[0][0]}, nil
		}
	case ExerciseTranslate:
		if runes := []rune(strings.TrimSpace(exercise.Answer)); len(runes) > 0 {
			return Hint{FirstLetter: string(runes[0])}, nil
		}
	}
	return Hint{}, ErrInvalid
}
