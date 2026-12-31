package handler

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/pkg/errors"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
	"go.uber.org/zap"

	"github.com/Code0716/stock-price-repository/driver"
	mock_usecase "github.com/Code0716/stock-price-repository/mock/usecase"
	"github.com/Code0716/stock-price-repository/models"
	"github.com/Code0716/stock-price-repository/repositories"
	"github.com/Code0716/stock-price-repository/usecase"
)

type quizHandlerCase struct {
	name       string
	query      string
	body       string
	expect     func(m *mock_usecase.MockQuizInteractor)
	wantStatus int
}

func runQuizHandlerCases(t *testing.T, method func(*QuizHandler) http.HandlerFunc, cases []quizHandlerCase) {
	t.Helper()
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			m := mock_usecase.NewMockQuizInteractor(ctrl)
			if tt.expect != nil {
				tt.expect(m)
			}
			h := NewQuizHandler(m, driver.NewHTTPServer(), zap.NewNop())
			w := httptest.NewRecorder()
			method(h)(w, httptest.NewRequest(http.MethodGet, "/quiz?"+tt.query, strings.NewReader(tt.body)))
			assert.Equal(t, tt.wantStatus, w.Code)
		})
	}
}

var quizTestDate = time.Date(2026, 9, 1, 0, 0, 0, 0, time.Local)

func TestQuizHandler_parseQuizDateParam(t *testing.T) {
	h := NewQuizHandler(nil, driver.NewHTTPServer(), zap.NewNop())
	got, err := h.parseQuizDateParam(httptest.NewRequest(http.MethodGet, "/quiz?date=2026-09-01", nil), "date")
	assert.NoError(t, err)
	assert.Equal(t, &quizTestDate, got)
	_, err = h.parseQuizDateParam(httptest.NewRequest(http.MethodGet, "/quiz?date=x", nil), "date")
	assert.Error(t, err)
}

func TestQuizHandler_GetQuestions(t *testing.T) {
	runQuizHandlerCases(t, func(h *QuizHandler) http.HandlerFunc { return h.GetQuestions }, []quizHandlerCase{
		{name: "正常系", query: "date=2026-09-01", wantStatus: http.StatusOK,
			expect: func(m *mock_usecase.MockQuizInteractor) {
				m.EXPECT().GetQuestions(gomock.Any(), gomock.Eq(&quizTestDate)).Return(&models.QuizQuestionSet{}, nil)
			}},
		{name: "異常系: 日付が不正", query: "date=x", wantStatus: http.StatusBadRequest},
		{name: "異常系: usecase エラー", wantStatus: http.StatusInternalServerError,
			expect: func(m *mock_usecase.MockQuizInteractor) {
				m.EXPECT().GetQuestions(gomock.Any(), gomock.Nil()).Return(nil, errors.New("db error"))
			}},
	})
}

func TestQuizHandler_GetChart(t *testing.T) {
	const query = "quiz_date=2026-09-01&stock_brand_id=b1&reveal=true"
	expect := func(err error) func(m *mock_usecase.MockQuizInteractor) {
		return func(m *mock_usecase.MockQuizInteractor) {
			m.EXPECT().GetChart(gomock.Any(), gomock.Eq(quizTestDate), gomock.Eq("b1"), gomock.Eq(true)).Return(&models.QuizChart{}, err)
		}
	}
	runQuizHandlerCases(t, func(h *QuizHandler) http.HandlerFunc { return h.GetChart }, []quizHandlerCase{
		{name: "正常系", query: query, wantStatus: http.StatusOK, expect: expect(nil)},
		{name: "異常系: quiz_dateなし", wantStatus: http.StatusBadRequest},
		{name: "異常系: stock_brand_idなし", query: "quiz_date=2026-09-01", wantStatus: http.StatusBadRequest},
		{name: "異常系: 設問なし", query: query, wantStatus: http.StatusNotFound, expect: expect(usecase.ErrQuizQuestionNotFound)},
		{name: "異常系: usecase エラー", query: query, wantStatus: http.StatusInternalServerError, expect: expect(errors.New("db error"))},
	})
}

func TestQuizHandler_SubmitAnswer(t *testing.T) {
	const valid = `{"quizDate":"2026-09-01","stockBrandId":"b1","prediction":"up"}`
	expect := func(err error) func(m *mock_usecase.MockQuizInteractor) {
		return func(m *mock_usecase.MockQuizInteractor) {
			m.EXPECT().SubmitAnswer(gomock.Any(), gomock.Eq(quizTestDate), gomock.Eq("b1"), gomock.Eq(models.QuizPrediction("up"))).Return(&models.QuizAnswerReveal{}, err)
		}
	}
	runQuizHandlerCases(t, func(h *QuizHandler) http.HandlerFunc { return h.SubmitAnswer }, []quizHandlerCase{
		{name: "正常系", body: valid, wantStatus: http.StatusCreated, expect: expect(nil)},
		{name: "異常系: JSONが不正", body: "{", wantStatus: http.StatusBadRequest},
		{name: "異常系: 必須項目なし", body: "{}", wantStatus: http.StatusBadRequest},
		{name: "異常系: predictionが不正", body: `{"quizDate":"2026-09-01","stockBrandId":"b1","prediction":"x"}`, wantStatus: http.StatusBadRequest},
		{name: "異常系: 日付が不正", body: `{"quizDate":"x","stockBrandId":"b1","prediction":"up"}`, wantStatus: http.StatusBadRequest},
		{name: "異常系: 設問なし", body: valid, wantStatus: http.StatusNotFound, expect: expect(usecase.ErrQuizQuestionNotFound)},
		{name: "異常系: 回答済み", body: valid, wantStatus: http.StatusConflict, expect: expect(repositories.ErrQuizAnswerAlreadyExists)},
		{name: "異常系: usecase エラー", body: valid, wantStatus: http.StatusInternalServerError, expect: expect(errors.New("db error"))},
	})
}

func TestQuizHandler_GetResults(t *testing.T) {
	expect := func(err error) func(m *mock_usecase.MockQuizInteractor) {
		return func(m *mock_usecase.MockQuizInteractor) {
			m.EXPECT().GetResults(gomock.Any(), gomock.Eq(quizTestDate)).Return(&models.QuizResults{}, err)
		}
	}
	runQuizHandlerCases(t, func(h *QuizHandler) http.HandlerFunc { return h.GetResults }, []quizHandlerCase{
		{name: "正常系", query: "date=2026-09-01", wantStatus: http.StatusOK, expect: expect(nil)},
		{name: "異常系: dateなし", wantStatus: http.StatusBadRequest},
		{name: "異常系: usecase エラー", query: "date=2026-09-01", wantStatus: http.StatusInternalServerError, expect: expect(errors.New("db error"))},
	})
}

func TestQuizHandler_GetStats(t *testing.T) {
	runQuizHandlerCases(t, func(h *QuizHandler) http.HandlerFunc { return h.GetStats }, []quizHandlerCase{
		{name: "正常系", wantStatus: http.StatusOK,
			expect: func(m *mock_usecase.MockQuizInteractor) {
				m.EXPECT().GetStats(gomock.Any()).Return(&models.QuizStats{}, nil)
			}},
		{name: "異常系: usecase エラー", wantStatus: http.StatusInternalServerError,
			expect: func(m *mock_usecase.MockQuizInteractor) {
				m.EXPECT().GetStats(gomock.Any()).Return(nil, errors.New("db error"))
			}},
	})
}
