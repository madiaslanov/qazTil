package httpapi

import "time"

type ErrorResponse struct {
	Error string `json:"error" example:"не найдено"`
	Code  string `json:"code,omitempty" example:"no_lives"`
} // @name ErrorResponse

type CategoryRequest struct {
	NameKK      string `json:"name_kk" example:"Сәлемдесу"`
	NameRU      string `json:"name_ru" example:"Приветствия"`
	Description string `json:"description" example:"Короткие фразы"`
} // @name CategoryRequest

type CategoryResponse struct {
	ID          int64  `json:"id" example:"1"`
	NameKK      string `json:"name_kk" example:"Сәлемдесу"`
	NameRU      string `json:"name_ru" example:"Приветствия"`
	Description string `json:"description" example:"Короткие фразы"`
} // @name CategoryResponse

type WordRequest struct {
	CategoryID    int64  `json:"category_id" example:"1"`
	Kazakh        string `json:"kazakh" example:"Сәлем"`
	Russian       string `json:"russian" example:"Привет"`
	Transcription string `json:"transcription" example:"sälem"`
	ExampleKK     string `json:"example_kk" example:"Сәлем!"`
	ExampleRU     string `json:"example_ru" example:"Привет!"`
} // @name WordRequest

type WordResponse struct {
	ID            int64  `json:"id" example:"1"`
	CategoryID    int64  `json:"category_id" example:"1"`
	Kazakh        string `json:"kazakh" example:"Сәлем"`
	Russian       string `json:"russian" example:"Привет"`
	Transcription string `json:"transcription" example:"sälem"`
	ExampleKK     string `json:"example_kk" example:"Сәлем!"`
	ExampleRU     string `json:"example_ru" example:"Привет!"`
} // @name WordResponse

type StartQuizRequest struct {
	CategoryID int64 `json:"category_id" example:"1"`
	Size       int   `json:"size" example:"5"`
} // @name StartQuizRequest

type AnswerRequest struct {
	QuestionID    int64 `json:"question_id" example:"1"`
	SelectedIndex int   `json:"selected_index" example:"0"`
} // @name AnswerRequest

type QuestionResponse struct {
	ID            int64    `json:"id" example:"1"`
	Prompt        string   `json:"prompt" example:"Привет"`
	Options       []string `json:"options"`
	SelectedIndex *int     `json:"selected_index,omitempty"`
	Correct       *bool    `json:"correct,omitempty"`
	CorrectIndex  *int     `json:"correct_index,omitempty"`
} // @name QuestionResponse

type ScoreResponse struct {
	Correct int `json:"correct" example:"1"`
	Total   int `json:"total" example:"5"`
} // @name ScoreResponse

type QuizResponse struct {
	ID         int64              `json:"id" example:"1"`
	CategoryID int64              `json:"category_id" example:"1"`
	CreatedAt  time.Time          `json:"created_at"`
	FinishedAt *time.Time         `json:"finished_at,omitempty"`
	Score      ScoreResponse      `json:"score"`
	Questions  []QuestionResponse `json:"questions"`
} // @name QuizResponse

type AnswerResponse struct {
	Correct      bool         `json:"correct" example:"true"`
	CorrectIndex int          `json:"correct_index" example:"2"`
	Quiz         QuizResponse `json:"quiz"`
} // @name AnswerResponse

type SituationResponse struct {
	ID          int64  `json:"id" example:"1"`
	Slug        string `json:"slug" example:"cafe"`
	TitleKK     string `json:"title_kk" example:"Дәмхана"`
	TitleRU     string `json:"title_ru" example:"В кафе"`
	Description string `json:"description" example:"Заказ и счёт"`
	Position    int    `json:"position" example:"1"`
	WordCount   int    `json:"word_count" example:"5"`
} // @name SituationResponse

type SituationWordResponse struct {
	ID            int64  `json:"id" example:"1"`
	SituationID   int64  `json:"situation_id" example:"1"`
	Kazakh        string `json:"kazakh" example:"Рақмет"`
	Russian       string `json:"russian" example:"Спасибо"`
	Transcription string `json:"transcription" example:"raqmet"`
	Position      int    `json:"position" example:"1"`
} // @name SituationWordResponse

type SituationDetailResponse struct {
	SituationResponse
	Words []SituationWordResponse `json:"words"`
} // @name SituationDetailResponse

type UnitResponse struct {
	ID          int64  `json:"id" example:"1"`
	SituationID int64  `json:"situation_id" example:"1"`
	TitleKK     string `json:"title_kk" example:"Дәмхана"`
	TitleRU     string `json:"title_ru" example:"В кафе"`
	Description string `json:"description" example:"Заказ и счёт"`
	Position    int    `json:"position" example:"1"`
	LessonCount int    `json:"lesson_count" example:"2"`
} // @name UnitResponse

type LessonResponse struct {
	ID          int64  `json:"id" example:"1"`
	UnitID      int64  `json:"unit_id" example:"1"`
	TitleKK     string `json:"title_kk" example:"Тапсырыс"`
	TitleRU     string `json:"title_ru" example:"Заказ"`
	Description string `json:"description" example:"Как попросить меню"`
	Position    int    `json:"position" example:"1"`
} // @name LessonResponse

type UnitDetailResponse struct {
	UnitResponse
	Lessons []LessonResponse `json:"lessons"`
} // @name UnitDetailResponse

// ExerciseItemResponse is one labelled piece: an option, a column entry or a
// tile. The id is local to the exercise, not a database key.
type ExerciseItemResponse struct {
	ID   string `json:"id" example:"o1"`
	Text string `json:"text" example:"Рақмет"`
} // @name ExerciseItemResponse

// ExerciseResponse never carries the answer key. Only the fields belonging to
// the exercise's own kind are filled.
type ExerciseResponse struct {
	ID       int64  `json:"id" example:"1"`
	LessonID int64  `json:"lesson_id" example:"1"`
	Kind     string `json:"kind" example:"choice" enums:"choice,translate,match,assemble,dialogue,listen_choice,listen_assemble"`
	Position int    `json:"position" example:"1"`
	// Audio is the Kazakh line a listening exercise plays via GET /tts; the
	// client keeps it hidden until the learner taps «Показать текст».
	Audio  string `json:"audio,omitempty" example:"Мәзір беріңізші"`
	Prompt string `json:"prompt,omitempty" example:"Спасибо"`
	// Speaker and Hint belong to a dialogue: the prompt is the other speaker's
	// line, the hint is its Russian meaning.
	Speaker string `json:"speaker,omitempty" example:"Даяшы"`
	Hint    string `json:"hint,omitempty" example:"Здравствуйте, что желаете?"`
	// Goal says what to say, Help is an optional nudge for a harder turn.
	Goal string `json:"goal,omitempty" example:"Закажи чай и самсу"`
	Help string `json:"help,omitempty" example:"шай — чай, өтінемін — пожалуйста"`
	// Options belong to a choice exercise.
	Options []ExerciseItemResponse `json:"options,omitempty"`
	// PairsLeft and PairsRight belong to a match exercise.
	PairsLeft  []ExerciseItemResponse `json:"pairs_left,omitempty"`
	PairsRight []ExerciseItemResponse `json:"pairs_right,omitempty"`
	// Tiles belong to an assemble or dialogue exercise.
	Tiles []ExerciseItemResponse `json:"tiles,omitempty"`
	// LegacyOptions serves the choice exercises seeded before payload existed.
	LegacyOptions []string `json:"legacy_options,omitempty"`
} // @name ExerciseResponse

type LessonDetailResponse struct {
	LessonResponse
	Exercises []ExerciseResponse `json:"exercises"`
	// State is completed or current. A locked lesson is answered with 403.
	State string `json:"state" example:"current" enums:"completed,current,open"`
	// ResumePosition is the 0-based index of the first unanswered exercise.
	// A completed lesson resumes at zero: it starts over.
	ResumePosition int `json:"resume_position" example:"2"`
	Correct        int `json:"correct" example:"3"`
	Total          int `json:"total" example:"5"`
	Lives          int `json:"lives" example:"4"`
	MaxLives       int `json:"max_lives" example:"5"`
} // @name LessonDetailResponse

// ExerciseAnswerRequest carries the answer in the shape the exercise kind
// calls for. Only the fields of that kind are read.
type ExerciseAnswerRequest struct {
	// Kind is optional: it only documents what the client meant to send.
	Kind string `json:"kind,omitempty" example:"choice" enums:"choice,translate,match,assemble,dialogue,listen_choice,listen_assemble"`
	// Answer is the typed line of a translate exercise.
	Answer string `json:"answer,omitempty" example:"Рақмет"`
	// OptionID is the picked option of a choice exercise.
	OptionID string `json:"option_id,omitempty" example:"o1"`
	// Pairs are the connections of a match exercise, as [left, right].
	Pairs [][2]string `json:"pairs,omitempty"`
	// TileIDs are the tiles of an assemble exercise, in the learner's order.
	TileIDs []string `json:"tile_ids,omitempty"`
	// HintUsed: the learner opened a hint; a right answer then earns half XP.
	HintUsed bool `json:"hint_used,omitempty" example:"false"`
} // @name ExerciseAnswerRequest

type ExerciseAnswerResponse struct {
	// Correct is true for a right and for a near answer: both keep the life.
	Correct bool `json:"correct" example:"true"`
	// Verdict: correct, near (case, a simplified Kazakh letter, one typo or
	// two neighbouring words swapped) or wrong.
	Verdict  string `json:"verdict" example:"near" enums:"correct,near,wrong"`
	Expected string `json:"expected" example:"Рақмет"`
	// Diff compares the learner's answer with Expected piece by piece; empty
	// for a picked option or matched pairs.
	Diff []DiffPartResponse `json:"diff"`
	// Lives left after this answer. A wrong first attempt spends one.
	Lives    int `json:"lives" example:"4"`
	MaxLives int `json:"max_lives" example:"5"`
	// LessonFailed is true when the last life went on this answer: the lesson
	// stops and has to be started again.
	LessonFailed bool `json:"lesson_failed" example:"false"`
	// LessonCompleted is true once every exercise of the lesson has an answer.
	LessonCompleted bool `json:"lesson_completed" example:"false"`
	// XPEarned is what this single answer added, not the running total.
	XPEarned int `json:"xp_earned" example:"5"`
	Streak   int `json:"streak" example:"4"`
	// StreakIncreased is false when a lesson was already finished today.
	StreakIncreased bool `json:"streak_increased" example:"false"`
	// NextLessonID is the lesson that opened up, null at the end of the path.
	NextLessonID *int64 `json:"next_lesson_id"`
} // @name ExerciseAnswerResponse

type LessonProgressResponse struct {
	LessonID  int64 `json:"lesson_id" example:"5"`
	Completed bool  `json:"completed" example:"true"`
	Correct   int   `json:"correct" example:"6"`
	Total     int   `json:"total" example:"7"`
} // @name LessonProgressResponse

type UnitProgressResponse struct {
	UnitID           int64 `json:"unit_id" example:"1"`
	CompletedLessons int   `json:"completed_lessons" example:"4"`
	TotalLessons     int   `json:"total_lessons" example:"5"`
} // @name UnitProgressResponse

type ProgressResponse struct {
	Lessons []LessonProgressResponse `json:"lessons"`
	Units   []UnitProgressResponse   `json:"units"`
} // @name ProgressResponse

type PathLessonResponse struct {
	ID          int64  `json:"id" example:"1"`
	UnitID      int64  `json:"unit_id" example:"1"`
	TitleKK     string `json:"title_kk" example:"Тапсырыс"`
	TitleRU     string `json:"title_ru" example:"Заказ"`
	Description string `json:"description" example:"Как попросить меню"`
	Position    int    `json:"position" example:"1"`
	// State: open is an optional intro lesson that does not block the path.
	State string `json:"state" example:"current" enums:"completed,current,locked,open"`
} // @name PathLessonResponse

type PathUnitResponse struct {
	ID          int64  `json:"id" example:"1"`
	SituationID int64  `json:"situation_id" example:"1"`
	TitleKK     string `json:"title_kk" example:"Дәмхана"`
	TitleRU     string `json:"title_ru" example:"В кафе"`
	Description string `json:"description" example:"Заказ и счёт"`
	Position    int    `json:"position" example:"1"`
	LessonCount int    `json:"lesson_count" example:"2"`
	// Intro is the starting module: letters and greetings.
	Intro bool `json:"intro" example:"false"`
	// Level is the path section: A0 · A1 · A2.
	Level   string               `json:"level" example:"A1" enums:"A0,A1,A2,B1,B2"`
	Lessons []PathLessonResponse `json:"lessons"`
} // @name PathUnitResponse

type PathResponse struct {
	Units           []PathUnitResponse `json:"units"`
	CurrentLessonID *int64             `json:"current_lesson_id"`
} // @name PathResponse

type StatsResponse struct {
	XP           int        `json:"xp" example:"120"`
	Lives        int        `json:"lives" example:"4"`
	MaxLives     int        `json:"max_lives" example:"5"`
	NextLifeAt   *time.Time `json:"next_life_at"`
	Streak       int        `json:"streak" example:"3"`
	LastLessonOn *string    `json:"last_lesson_on" example:"2026-10-10"`
	// Today is progress against the daily goal, counted in the learner's own
	// day rather than the server's.
	Today DailyResponse `json:"today"`
} // @name StatsResponse

// DailyResponse is how far the learner got today against the goal they set.
type DailyResponse struct {
	Date     string `json:"date" example:"2026-11-16"`
	XPEarned int    `json:"xp_earned" example:"10"`
	GoalXP   int    `json:"goal_xp" example:"10"`
	GoalMet  bool   `json:"goal_met" example:"true"`
} // @name DailyResponse

type RegisterRequest struct {
	Email       string  `json:"email" example:"aidana@example.com"`
	Password    string  `json:"password" example:"qazaqtili2026"`
	DisplayName string  `json:"display_name" example:"Айдана"`
	DailyGoal   *int    `json:"daily_goal,omitempty" example:"10"`
	Level       *string `json:"level,omitempty" example:"A0" enums:"A0,A1,A2"`
	Motivation  *string `json:"motivation,omitempty" example:"life" enums:"work,study,life"`
} // @name RegisterRequest

type LoginRequest struct {
	Email    string `json:"email" example:"aidana@example.com"`
	Password string `json:"password" example:"qazaqtili2026"`
} // @name LoginRequest

type UserResponse struct {
	ID          int64     `json:"id" example:"1"`
	Email       string    `json:"email" example:"aidana@example.com"`
	DisplayName string    `json:"display_name" example:"Айдана"`
	CreatedAt   time.Time `json:"created_at"`
} // @name UserResponse

type SessionResponse struct {
	Token     string       `json:"token" example:"eyJhbGciOiJIUzI1NiJ9..."`
	ExpiresAt time.Time    `json:"expires_at"`
	User      UserResponse `json:"user"`
} // @name SessionResponse

type ProfileResponse struct {
	ID           int64      `json:"id" example:"1"`
	Email        string     `json:"email" example:"aidana@example.com"`
	DisplayName  string     `json:"display_name" example:"Айдана"`
	CreatedAt    time.Time  `json:"created_at"`
	DailyGoal    int        `json:"daily_goal" example:"10"`
	Level        string     `json:"level" example:"A0" enums:"A0,A1,A2"`
	Motivation   string     `json:"motivation" example:"life" enums:"work,study,life"`
	XP           int        `json:"xp" example:"120"`
	Lives        int        `json:"lives" example:"4"`
	MaxLives     int        `json:"max_lives" example:"5"`
	NextLifeAt   *time.Time `json:"next_life_at"`
	Streak       int        `json:"streak" example:"3"`
	LastLessonOn *string    `json:"last_lesson_on" example:"2026-10-10"`
	// Onboarded is false while the prefs are only the defaults: send the
	// learner to the setup screen.
	Onboarded bool `json:"onboarded" example:"true"`
	// Timezone is the IANA zone the learner's day is measured in.
	Timezone string `json:"timezone" example:"Asia/Almaty"`
	// Voice reads Kazakh phrases aloud in lessons.
	Voice string `json:"voice" example:"amira" enums:"madi,amira"`
	// SpeechRate is how fast phrases are read: 1 or 0.75.
	SpeechRate float64 `json:"speech_rate" example:"1" enums:"1,0.75"`
	// Autoplay reads an exercise prompt aloud when it opens.
	Autoplay bool `json:"autoplay" example:"false"`
	// UISounds plays short sounds for right and wrong answers.
	UISounds bool `json:"ui_sounds" example:"true"`
	// Today is progress against the daily goal. The app reads the profile and
	// nothing else, so the goal has to travel with it.
	Today DailyResponse `json:"today"`
} // @name ProfileResponse

type ProfileUpdateRequest struct {
	DisplayName *string  `json:"display_name,omitempty" example:"Айдана"`
	DailyGoal   *int     `json:"daily_goal,omitempty" example:"15"`
	Level       *string  `json:"level,omitempty" example:"A1" enums:"A0,A1,A2"`
	Motivation  *string  `json:"motivation,omitempty" example:"work" enums:"work,study,life"`
	Voice       *string  `json:"voice,omitempty" example:"madi" enums:"madi,amira"`
	SpeechRate  *float64 `json:"speech_rate,omitempty" example:"0.75" enums:"1,0.75"`
	Autoplay    *bool    `json:"autoplay,omitempty" example:"true"`
	UISounds    *bool    `json:"ui_sounds,omitempty" example:"false"`
} // @name ProfileUpdateRequest

// DiffPartResponse is one run of the comparison: same, missing (only in the
// expected answer) or extra (only in the learner's).
type DiffPartResponse struct {
	Op   string `json:"op" example:"missing" enums:"same,missing,extra"`
	Text string `json:"text" example:"қ"`
} // @name DiffPart

// PracticeResponse is the learner's review practice since the last earned life.
type PracticeResponse struct {
	Correct     int  `json:"correct" example:"7"`
	Total       int  `json:"total" example:"9"`
	Needed      int  `json:"needed" example:"8"`
	Window      int  `json:"window" example:"10"`
	CanEarnLife bool `json:"can_earn_life" example:"false"`
} // @name Practice

type ReviewCardResponse struct {
	ItemID int64 `json:"item_id" example:"12"`
	// Source: mistake and near come from lessons, word from the dictionary.
	Source string `json:"source" example:"mistake" enums:"mistake,near,word"`
	Box    int    `json:"box" example:"1"`
	// Exercise is shown like a lesson exercise and answered at /review/answers.
	Exercise ExerciseResponse `json:"exercise"`
} // @name ReviewCard

type ReviewDueResponse struct {
	// DueCount is everything due now, more than one session may hold.
	DueCount int                  `json:"due_count" example:"14"`
	Cards    []ReviewCardResponse `json:"cards"`
	Practice PracticeResponse     `json:"practice"`
} // @name ReviewDue

type ReviewAnswerRequest struct {
	ItemID   int64       `json:"item_id" example:"12"`
	Answer   string      `json:"answer,omitempty"`
	OptionID string      `json:"option_id,omitempty" example:"w3"`
	Pairs    [][2]string `json:"pairs,omitempty"`
	TileIDs  []string    `json:"tile_ids,omitempty"`
} // @name ReviewAnswerRequest

type ReviewAnswerResponse struct {
	Correct  bool               `json:"correct" example:"true"`
	Verdict  string             `json:"verdict" example:"correct" enums:"correct,near,wrong"`
	Expected string             `json:"expected" example:"Рақмет"`
	Diff     []DiffPartResponse `json:"diff"`
	// Box and DueAt are where the card went after this answer.
	Box      int              `json:"box" example:"2"`
	DueAt    time.Time        `json:"due_at"`
	Practice PracticeResponse `json:"practice"`
} // @name ReviewAnswer

type ReviewWordRequest struct {
	WordID int64 `json:"word_id" example:"3"`
} // @name ReviewWordRequest

type ReviewItemResponse struct {
	ItemID int64     `json:"item_id" example:"12"`
	WordID int64     `json:"word_id" example:"3"`
	Box    int       `json:"box" example:"1"`
	Status string    `json:"status" example:"learning" enums:"learning,known"`
	DueAt  time.Time `json:"due_at"`
} // @name ReviewItem

type WordStatusResponse struct {
	WordID int64  `json:"word_id" example:"3"`
	Status string `json:"status" example:"learning" enums:"learning,known"`
} // @name WordStatus

type DayActivityResponse struct {
	Date    string `json:"date" example:"2026-12-09"`
	XP      int    `json:"xp" example:"15"`
	Lessons int    `json:"lessons" example:"1"`
} // @name DayActivity

type ActivityResponse struct {
	Days          []DayActivityResponse `json:"days"`
	GoalXP        int                   `json:"goal_xp" example:"10"`
	CurrentStreak int                   `json:"current_streak" example:"3"`
	BestStreak    int                   `json:"best_streak" example:"7"`
} // @name Activity

// HintResponse carries one of the fields, by exercise kind.
type HintResponse struct {
	RemoveOptionID string `json:"remove_option_id,omitempty" example:"o2"`
	FirstTileID    string `json:"first_tile_id,omitempty" example:"t3"`
	FirstLetter    string `json:"first_letter,omitempty" example:"Р"`
} // @name Hint

type ReviewShelfResponse struct {
	Key   string `json:"key" example:"3d" enums:"new,1d,3d,7d,14d"`
	Count int    `json:"count" example:"8"`
} // @name ReviewShelf

type ReviewLineResponse struct {
	ItemID  int64     `json:"item_id" example:"12"`
	Source  string    `json:"source" example:"mistake" enums:"mistake,near,word"`
	Box     int       `json:"box" example:"1"`
	DueAt   time.Time `json:"due_at"`
	Kazakh  string    `json:"kazakh" example:"Бір шай, өтінемін"`
	Russian string    `json:"russian" example:"Один чай, пожалуйста"`
} // @name ReviewLine

type ReviewSummaryResponse struct {
	Total   int                   `json:"total" example:"42"`
	Shelves []ReviewShelfResponse `json:"shelves"`
	Recent  []ReviewLineResponse  `json:"recent"`
} // @name ReviewSummary
