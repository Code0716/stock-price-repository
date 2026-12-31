package handler

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/pkg/errors"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
	"go.uber.org/zap"

	"github.com/Code0716/stock-price-repository/driver"
	mock_usecase "github.com/Code0716/stock-price-repository/mock/usecase"
	"github.com/Code0716/stock-price-repository/models"
)

func Test_toFinStatementResponse(t *testing.T) {
	end := time.Date(2026, 3, 31, 0, 0, 0, 0, time.UTC)
	v := decimal.NewFromInt(10)
	got := toFinStatementResponse(&models.FinStatement{
		ID: "1", TickerSymbol: "7203", DisclosedDate: end, FiscalYearEnd: &end,
		NetSales: &v, OperatingProfit: &v, OrdinaryProfit: &v, Profit: &v,
		EarningsPerShare: &v, BookValuePerShare: &v, ForecastNetSales: &v,
		ForecastOperatingProfit: &v, ForecastProfit: &v, ForecastEPS: &v,
		ForecastDividendPerShareAnnual: &v,
	})
	date, num := "2026-03-31", "10"
	assert.Equal(t, &FinStatementResponse{
		ID: "1", TickerSymbol: "7203", DisclosedDate: date, FiscalYearEnd: &date,
		NetSales: &num, OperatingProfit: &num, OrdinaryProfit: &num, Profit: &num,
		EarningsPerShare: &num, BookValuePerShare: &num, ForecastNetSales: &num,
		ForecastOperatingProfit: &num, ForecastProfit: &num, ForecastEPS: &num,
		ForecastDividendPerShareAnnual: &num,
	}, got)
}

func TestFinStatementHandler_GetFinStatements(t *testing.T) {
	expect := func(err error) func(m *mock_usecase.MockStockBrandInteractor) {
		return func(m *mock_usecase.MockStockBrandInteractor) {
			m.EXPECT().GetFinStatements(gomock.Any(), gomock.Eq(&models.FinStatementFilter{TickerSymbol: "7203", Limit: 8})).
				Return([]*models.FinStatement{{ID: "1"}}, err)
		}
	}
	tests := []struct {
		name       string
		query      string
		expect     func(m *mock_usecase.MockStockBrandInteractor)
		wantStatus int
	}{
		{name: "正常系", query: "symbol=7203", expect: expect(nil), wantStatus: http.StatusOK},
		{name: "異常系: symbolなし", wantStatus: http.StatusBadRequest},
		{name: "異常系: symbolが長すぎる", query: "symbol=12345678901", wantStatus: http.StatusBadRequest},
		{name: "異常系: limitが上限超え", query: "symbol=7203&limit=21", wantStatus: http.StatusBadRequest},
		{name: "異常系: usecase エラー", query: "symbol=7203", expect: expect(errors.New("db error")), wantStatus: http.StatusInternalServerError},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			m := mock_usecase.NewMockStockBrandInteractor(ctrl)
			if tt.expect != nil {
				tt.expect(m)
			}
			h := NewFinStatementHandler(m, driver.NewHTTPServer(), zap.NewNop())
			w := httptest.NewRecorder()
			h.GetFinStatements(w, httptest.NewRequest(http.MethodGet, "/fin-statements?"+tt.query, nil))
			assert.Equal(t, tt.wantStatus, w.Code)
		})
	}
}
