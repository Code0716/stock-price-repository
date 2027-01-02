package handler

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/pkg/errors"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
	"go.uber.org/zap"

	mock_usecase "github.com/Code0716/stock-price-repository/mock/usecase"
	"github.com/Code0716/stock-price-repository/models"
)

func TestTechnicalSignalsHandler_GetTechnicalSignals(t *testing.T) {
	tests := []struct {
		name       string
		method     string
		setup      func(m *mock_usecase.MockTechnicalSignalsInteractor)
		wantStatus int
		wantBody   string
	}{
		{
			name:   "未更新は updated=false と空配列",
			method: http.MethodGet,
			setup: func(m *mock_usecase.MockTechnicalSignalsInteractor) {
				m.EXPECT().GetTechnicalSignals(gomock.Any(), gomock.Any()).DoAndReturn(
					func(_ context.Context, now time.Time) (*models.TechnicalSignalList, error) {
						assert.WithinDuration(t, time.Now(), now, time.Minute)
						return &models.TechnicalSignalList{AsOfDate: "2026-12-30", Stocks: []*models.TechnicalSignalStock{}}, nil
					})
			},
			wantStatus: http.StatusOK,
			wantBody:   `{"asOfDate":"2026-12-30","updated":false,"stocks":[]}`,
		},
		{
			name:   "usecase のエラーは 500",
			method: http.MethodGet,
			setup: func(m *mock_usecase.MockTechnicalSignalsInteractor) {
				m.EXPECT().GetTechnicalSignals(gomock.Any(), gomock.Any()).Return(nil, errors.New("error"))
			},
			wantStatus: http.StatusInternalServerError,
		},
		{name: "GET 以外は 405", method: http.MethodPost, wantStatus: http.StatusMethodNotAllowed},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			u := mock_usecase.NewMockTechnicalSignalsInteractor(ctrl)
			if tt.setup != nil {
				tt.setup(u)
			}
			w := httptest.NewRecorder()
			NewTechnicalSignalsHandler(u, zap.NewNop()).
				GetTechnicalSignals(w, httptest.NewRequest(tt.method, "/technical-signals", nil))
			assert.Equal(t, tt.wantStatus, w.Code)
			if tt.wantBody != "" {
				assert.JSONEq(t, tt.wantBody, w.Body.String())
			}
		})
	}
}
