package domain

import "encoding/json"

const (
	// ExerciseChoice asks the learner to pick the Kazakh line from options.
	ExerciseChoice = "choice"
	// ExerciseTranslate asks the learner to produce the Kazakh line.
	ExerciseTranslate = "translate"
	// ExerciseMatch asks the learner to connect Kazakh lines with their meaning.
	ExerciseMatch = "match"
	// ExerciseAssemble asks the learner to build a line out of word tiles.
	ExerciseAssemble = "assemble"
	// ExerciseDialogue puts the learner into a scene: the other speaker says a
	// line and the learner builds the reply from word tiles. It is checked
	// like an assemble exercise.
	ExerciseDialogue = "dialogue"
	// ExerciseListenChoice plays a Kazakh line aloud; the learner picks its
	// Russian meaning. The text stays hidden until the learner asks for it.
	ExerciseListenChoice = "listen_choice"
	// ExerciseListenAssemble plays a Kazakh line; the learner builds it from
	// tiles by ear. It is checked like an assemble exercise.
	ExerciseListenAssemble = "listen_assemble"
)

// IsListening reports whether the exercise is played aloud rather than read.
func IsListening(kind string) bool {
	return kind == ExerciseListenChoice || kind == ExerciseListenAssemble
}

// Unit is a course block built around one situation.
type Unit struct {
	ID          int64
	SituationID int64
	TitleKK     string
	TitleRU     string
	Description string
	Position    int
	LessonCount int
	// Intro marks the starting module (letters and greetings).
	Intro bool
	// Level is the CEFR band the module belongs to: the path is split into
	// A0 · A1 · A2 sections, and modules below the learner's level are optional.
	Level string
}

// LevelRank orders CEFR bands; unknown bands sort first.
func LevelRank(level string) int {
	switch level {
	case "A1":
		return 1
	case "A2":
		return 2
	case "B1":
		return 3
	case "B2":
		return 4
	}
	return 0
}

// Lesson is an ordered step inside a unit.
type Lesson struct {
	ID          int64
	UnitID      int64
	TitleKK     string
	TitleRU     string
	Description string
	Position    int
}

// Exercise is one prompt inside a lesson. Answer stays on the server until a check.
type Exercise struct {
	ID       int64
	LessonID int64
	Kind     string
	Prompt   string
	// Answer is the key: a plain line for choice and translate, JSON for the
	// kinds whose answer holds more than one value.
	Answer string
	// Payload is everything the client may see, shaped by Kind.
	Payload json.RawMessage
	// Options is the older flat list, kept for the choice exercises seeded
	// before payload existed.
	Options  []string
	Position int
}
