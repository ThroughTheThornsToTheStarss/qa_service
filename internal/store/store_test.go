package store

import (
	"testing"

	"github.com/ThroughTheThornsToTheStarss/qa_service/internal/models"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// setupTestStore creates an in-memory sqlite DB, runs automigrate and returns Store and teardown function.
func setupTestStore(t *testing.T) (*Store, func()) {
	t.Helper()
	db, err := gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{})
	require.NoError(t, err)

	// Auto migrate models
	require.NoError(t, db.AutoMigrate(&models.Question{}, &models.Answer{}))

	s := New(db)

	teardown := func() {
		sqlDB, _ := db.DB()
		_ = sqlDB.Close()
	}
	return s, teardown
}

func TestCreateGetDeleteQuestion(t *testing.T) {
	s, teardown := setupTestStore(t)
	defer teardown()

	q := &models.Question{Text: "Test question"}
	err := s.CreateQuestion(q)
	require.NoError(t, err)
	require.NotZero(t, q.ID)

	got, err := s.GetQuestion(q.ID)
	require.NoError(t, err)
	require.Equal(t, q.Text, got.Text)

	qs, err := s.ListQuestions()
	require.NoError(t, err)
	require.GreaterOrEqual(t, len(qs), 1)

	// delete and ensure not found
	err = s.DeleteQuestion(q.ID)
	require.NoError(t, err)
	_, err = s.GetQuestion(q.ID)
	require.Equal(t, ErrNotFound, err)
}

func TestCreateAnswerAndGet(t *testing.T) {
	s, teardown := setupTestStore(t)
	defer teardown()

	q := &models.Question{Text: "Q for answer"}
	require.NoError(t, s.CreateQuestion(q))

	a := &models.Answer{QuestionID: q.ID, UserID: "u-1", Text: "Answer text"}
	err := s.CreateAnswer(a)
	require.NoError(t, err)
	require.NotZero(t, a.ID)

	got, err := s.GetAnswer(a.ID)
	require.NoError(t, err)
	require.Equal(t, a.Text, got.Text)
	require.Equal(t, a.QuestionID, got.QuestionID)
}

func TestCreateAnswerToNonexistentQuestion(t *testing.T) {
	s, teardown := setupTestStore(t)
	defer teardown()

	a := &models.Answer{QuestionID: 9999, UserID: "u-2", Text: "No Q"}
	err := s.CreateAnswer(a)
	require.Equal(t, ErrNotFound, err)
}

func TestDeleteQuestionCascadesAnswers(t *testing.T) {
	s, teardown := setupTestStore(t)
	defer teardown()

	q := &models.Question{Text: "Parent Q"}
	require.NoError(t, s.CreateQuestion(q))

	a := &models.Answer{QuestionID: q.ID, UserID: "u-3", Text: "To be deleted"}
	require.NoError(t, s.CreateAnswer(a))

	// Delete question
	require.NoError(t, s.DeleteQuestion(q.ID))

	// Answer should be gone
	_, err := s.GetAnswer(a.ID)
	require.Equal(t, ErrNotFound, err)
}
