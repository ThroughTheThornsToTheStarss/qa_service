package store

import (
	"errors"

	"github.com/ThroughTheThornsToTheStarss/qa_service/internal/models"
	"gorm.io/gorm"
)

type Store struct {
	db *gorm.DB
}

func New(db *gorm.DB) *Store {
	return &Store{db: db}
}

var ErrNotFound = errors.New("not found")

func (s *Store) CreateQuestion(q *models.Question) error {
	return s.db.Create(q).Error
}

func (s *Store) ListQuestions() ([]models.Question, error) {
	var qs []models.Question
	err := s.db.Order("id desc").Find(&qs).Error
	if err != nil {
		return nil, err
	}
	return qs, nil
}

func (s *Store) GetQuestion(id int) (*models.Question, error) {
	var q models.Question
	if err := s.db.Preload("Answers").First(&q, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &q, nil
}
func (s *Store) DeleteQuestion(id int) error {

	return s.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("question_id = ?", id).Delete(&models.Answer{}).Error; err != nil {
			return err
		}
		if err := tx.Delete(&models.Question{}, id).Error; err != nil {
			return err
		}
		return nil
	})
}

func (s *Store) CreateAnswer(a *models.Answer) error {
	var q models.Question
	if err := s.db.First(&q, a.QuestionID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrNotFound
		}
		return err
	}
	return s.db.Create(a).Error
}

func (s *Store) GetAnswer(id int) (*models.Answer, error) {
	var a models.Answer
	if err := s.db.First(&a, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &a, nil
}
func (s *Store) DeleteAnswer(id int) error {
	return s.db.Delete(&models.Answer{}, id).Error
}
