package usecase

import (
	"context"
	"time"

	"github.com/madiaslanov/qazTil/internal/domain"
)

// DefaultReviewSession is how many cards one review session serves.
const DefaultReviewSession = 10

// ReviewService runs spaced repetition: lesson mistakes and dictionary words
// come back in Leitner boxes, without lives and without XP.
type ReviewService struct {
	reviews domain.ReviewRepository
	course  domain.CourseRepository
	words   domain.WordRepository
	now     func() time.Time
}

func NewReviewService(reviews domain.ReviewRepository, course domain.CourseRepository, words domain.WordRepository) *ReviewService {
	return &ReviewService{
		reviews: reviews, course: course, words: words,
		now: func() time.Time { return time.Now().UTC() },
	}
}

// ReviewSession is what is due now.
type ReviewSession struct {
	Cards    []domain.ReviewCard
	DueCount int
	Practice domain.PracticeScore
}

// Due returns up to limit cards whose time has come.
func (s *ReviewService) Due(ctx context.Context, userID int64, limit int) (ReviewSession, error) {
	if userID <= 0 {
		return ReviewSession{}, domain.ErrInvalid
	}
	if limit <= 0 || limit > 50 {
		limit = DefaultReviewSession
	}
	now := s.now()
	items, err := s.reviews.Due(ctx, userID, now, limit)
	if err != nil {
		return ReviewSession{}, err
	}
	cards := make([]domain.ReviewCard, 0, len(items))
	for _, item := range items {
		exercise, err := s.cardExercise(ctx, item)
		if err != nil {
			return ReviewSession{}, err
		}
		cards = append(cards, domain.ReviewCard{Item: item, Exercise: exercise})
	}
	count, err := s.reviews.CountDue(ctx, userID, now)
	if err != nil {
		return ReviewSession{}, err
	}
	score, err := s.reviews.Practice(ctx, userID)
	if err != nil {
		return ReviewSession{}, err
	}
	return ReviewSession{Cards: cards, DueCount: count, Practice: score}, nil
}

func (s *ReviewService) cardExercise(ctx context.Context, item domain.ReviewItem) (domain.Exercise, error) {
	if item.ExerciseID != nil {
		return s.course.GetExercise(ctx, *item.ExerciseID)
	}
	if item.WordID == nil {
		return domain.Exercise{}, domain.ErrInvalid
	}
	word, err := s.words.Get(ctx, *item.WordID)
	if err != nil {
		return domain.Exercise{}, err
	}
	others, err := s.words.List(ctx, &word.CategoryID)
	if err != nil {
		return domain.Exercise{}, err
	}
	return domain.WordCard(item, word, others), nil
}

// ReviewResult is the outcome of one review answer.
type ReviewResult struct {
	Judgement domain.Judgement
	Item      domain.ReviewItem
	Practice  domain.PracticeScore
}

// Answer checks a review answer and moves the item between boxes. A near
// answer counts as right, as in lessons.
func (s *ReviewService) Answer(ctx context.Context, userID, itemID int64, answer domain.ExerciseAnswer) (ReviewResult, error) {
	if userID <= 0 || itemID <= 0 {
		return ReviewResult{}, domain.ErrInvalid
	}
	item, err := s.reviews.Get(ctx, userID, itemID)
	if err != nil {
		return ReviewResult{}, err
	}
	exercise, err := s.cardExercise(ctx, item)
	if err != nil {
		return ReviewResult{}, err
	}
	judgement, err := domain.Judge(exercise, answer)
	if err != nil {
		return ReviewResult{}, err
	}
	now := s.now()
	accepted := judgement.Verdict.Accepted()
	item = item.Answered(accepted, now)
	if err := s.reviews.Answer(ctx, item, accepted, now); err != nil {
		return ReviewResult{}, err
	}
	score, err := s.reviews.Practice(ctx, userID)
	if err != nil {
		return ReviewResult{}, err
	}
	return ReviewResult{Judgement: judgement, Item: item, Practice: score}, nil
}

// AddWord puts a dictionary word in review, due at once.
func (s *ReviewService) AddWord(ctx context.Context, userID, wordID int64) (domain.ReviewItem, error) {
	if userID <= 0 || wordID <= 0 {
		return domain.ReviewItem{}, domain.ErrInvalid
	}
	if _, err := s.words.Get(ctx, wordID); err != nil {
		return domain.ReviewItem{}, err
	}
	return s.reviews.Add(ctx, domain.ReviewItem{
		UserID: userID, Source: domain.ReviewWord, WordID: &wordID,
		Box: domain.FirstBox, DueAt: s.now(),
	})
}

// WordStatuses tells the dictionary which words are being learned or known.
// Words missing from the map are new.
func (s *ReviewService) WordStatuses(ctx context.Context, userID int64) (map[int64]domain.WordStatus, error) {
	if userID <= 0 {
		return nil, domain.ErrInvalid
	}
	boxes, err := s.reviews.WordBoxes(ctx, userID)
	if err != nil {
		return nil, err
	}
	out := make(map[int64]domain.WordStatus, len(boxes))
	for id, box := range boxes {
		out[id] = domain.StatusOfBox(box)
	}
	return out, nil
}

// EarnLife trades good review practice for one life.
func (s *ReviewService) EarnLife(ctx context.Context, userID int64) (domain.LearnerStats, error) {
	if userID <= 0 {
		return domain.LearnerStats{}, domain.ErrInvalid
	}
	return s.reviews.EarnLife(ctx, userID, s.now())
}

// trackForReview sends a lesson answer that was not right to review: a wrong
// one is due at once, a near one the next day.
func trackForReview(ctx context.Context, reviews domain.ReviewRepository, userID, exerciseID int64, verdict domain.Verdict, now time.Time) error {
	if reviews == nil || verdict == domain.VerdictCorrect {
		return nil
	}
	item := domain.ReviewItem{
		UserID: userID, Source: domain.ReviewMistake, ExerciseID: &exerciseID,
		Box: domain.FirstBox, DueAt: now,
	}
	if verdict == domain.VerdictNear {
		item.Source = domain.ReviewNear
		item.DueAt = now.Add(24 * time.Hour)
	}
	_, err := reviews.Add(ctx, item)
	return err
}

// SummaryLine is one recent review item, ready to list.
type SummaryLine struct {
	Item  domain.ReviewItem
	Gloss domain.Gloss
}

// SummaryView is the review screen: shelves and the latest items as text.
type SummaryView struct {
	Total   int
	Shelves []domain.ReviewShelf
	Recent  []SummaryLine
}

// Summary backs the review screen. Items without a readable line (matching
// pairs) are left out of the list but still counted on the shelves.
func (s *ReviewService) Summary(ctx context.Context, userID int64) (SummaryView, error) {
	if userID <= 0 {
		return SummaryView{}, domain.ErrInvalid
	}
	summary, err := s.reviews.Summary(ctx, userID, 12)
	if err != nil {
		return SummaryView{}, err
	}
	out := SummaryView{Total: summary.Total, Shelves: summary.Shelves, Recent: []SummaryLine{}}
	for _, item := range summary.Recent {
		var gloss domain.Gloss
		var ok bool
		if item.WordID != nil {
			word, err := s.words.Get(ctx, *item.WordID)
			if err != nil {
				continue
			}
			gloss, ok = domain.Gloss{Kazakh: word.Kazakh, Russian: word.Russian}, true
		} else if item.ExerciseID != nil {
			exercise, err := s.course.GetExercise(ctx, *item.ExerciseID)
			if err != nil {
				continue
			}
			gloss, ok = domain.ExerciseGloss(exercise)
		}
		if ok && len(out.Recent) < 8 {
			out.Recent = append(out.Recent, SummaryLine{Item: item, Gloss: gloss})
		}
	}
	return out, nil
}
