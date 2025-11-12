package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/ThroughTheThornsToTheStarss/qa_service/internal/models"
	"github.com/ThroughTheThornsToTheStarss/qa_service/internal/store"
	"github.com/gorilla/mux"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func setupTest(t *testing.T) (*Handler, func()) {
	t.Helper()
	db, err := gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{})
	require.NoError(t, err)

	// миграция моделей для тестовой БД
	require.NoError(t, db.AutoMigrate(&models.Question{}, &models.Answer{}))

	s := store.New(db)
	h := New(s)

	//закрывает sql.DB
	teardown := func() {
		sqlDB, _ := db.DB()
		_ = sqlDB.Close()
	}
	return h, teardown
}

func TestCreateQuestionAndAddAnswer(t *testing.T) {
	h, teardown := setupTest(t)
	defer teardown()

	qPayload := map[string]string{"text": "What is Go?"}
	qb, _ := json.Marshal(qPayload)
	req := httptest.NewRequest(http.MethodPost, "/questions", bytes.NewReader(qb))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.CreateQuestion(w, req)
	res := w.Result()
	defer res.Body.Close()

	require.Equal(t, http.StatusCreated, res.StatusCode)

	var qResp models.Question
	require.NoError(t, json.NewDecoder(res.Body).Decode(&qResp))
	require.NotZero(t, qResp.ID)
	require.Equal(t, "What is Go?", qResp.Text)

	aPayload := map[string]string{"user_id": "11111111-1111-1111-1111-111111111111", "text": "test"}
	ab, _ := json.Marshal(aPayload)
	req2 := httptest.NewRequest(http.MethodPost, "/questions/1/answers", bytes.NewReader(ab))
	req2.Header.Set("Content-Type", "application/json")
	// set mux vars so handler can get id
	req2 = mux.SetURLVars(req2, map[string]string{"id": "1"})
	w2 := httptest.NewRecorder()
	h.AddAnswer(w2, req2)
	res2 := w2.Result()
	defer res2.Body.Close()

	require.Equal(t, http.StatusCreated, res2.StatusCode)

	var aResp models.Answer
	require.NoError(t, json.NewDecoder(res2.Body).Decode(&aResp))
	require.NotZero(t, aResp.ID)
	require.Equal(t, 1, aResp.QuestionID)
	require.Equal(t, "test", aResp.Text)
}

func TestCreateAnswerToNonExistentQuestion(t *testing.T) {
	h, teardown := setupTest(t)
	defer teardown()

	aPayload := map[string]string{"user_id": "22222222-2222-2222-2222-222222222222", "text": "Answer"}
	ab, _ := json.Marshal(aPayload)
	req := httptest.NewRequest(http.MethodPost, "/questions/999/answers", bytes.NewReader(ab))
	req.Header.Set("Content-Type", "application/json")
	req = mux.SetURLVars(req, map[string]string{"id": "999"})
	w := httptest.NewRecorder()
	h.AddAnswer(w, req)
	res := w.Result()
	defer res.Body.Close()

	require.Equal(t, http.StatusBadRequest, res.StatusCode)
}

func TestDeleteQuestionCascadesAnswers(t *testing.T) {
	h, teardown := setupTest(t)
	defer teardown()

	qPayload := map[string]string{"text": "Question A"}
	qb, _ := json.Marshal(qPayload)
	req := httptest.NewRequest(http.MethodPost, "/questions", bytes.NewReader(qb))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.CreateQuestion(w, req)
	res := w.Result()
	defer res.Body.Close()
	require.Equal(t, http.StatusCreated, res.StatusCode)

	aPayload := map[string]string{"user_id": "33333333-3333-3333-3333-333333333333", "text": "Answer2"}
	ab, _ := json.Marshal(aPayload)
	req2 := httptest.NewRequest(http.MethodPost, "/questions/1/answers", bytes.NewReader(ab))
	req2.Header.Set("Content-Type", "application/json")
	req2 = mux.SetURLVars(req2, map[string]string{"id": "1"})
	w2 := httptest.NewRecorder()
	h.AddAnswer(w2, req2)
	res2 := w2.Result()
	defer res2.Body.Close()
	require.Equal(t, http.StatusCreated, res2.StatusCode)

	reqDel := httptest.NewRequest(http.MethodDelete, "/questions/1", nil)
	reqDel = mux.SetURLVars(reqDel, map[string]string{"id": "1"})
	wDel := httptest.NewRecorder()
	h.DeleteQuestion(wDel, reqDel)
	resDel := wDel.Result()
	defer resDel.Body.Close()
	require.Equal(t, http.StatusNoContent, resDel.StatusCode)

	reqGet := httptest.NewRequest(http.MethodGet, "/answers/1", nil)
	reqGet = mux.SetURLVars(reqGet, map[string]string{"id": "1"})
	wGet := httptest.NewRecorder()
	h.GetAnswer(wGet, reqGet)
	resGet := wGet.Result()
	defer resGet.Body.Close()

	require.Equal(t, http.StatusNotFound, resGet.StatusCode)
}
