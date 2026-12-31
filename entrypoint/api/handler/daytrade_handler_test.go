package handler

import (
	"bytes"
	"context"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/pkg/errors"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
	"go.uber.org/zap"

	"github.com/Code0716/stock-price-repository/driver"
	mock_usecase "github.com/Code0716/stock-price-repository/mock/usecase"
	"github.com/Code0716/stock-price-repository/models"
	"github.com/Code0716/stock-price-repository/usecase/daytrade"
)

type daytradeHandlerCase struct {
	name       string
	query      string
	body       string
	expect     func(m *mock_usecase.MockDaytradeInteractor)
	wantStatus int
	wantBody   string
}

func runDaytradeHandlerCases(t *testing.T, method func(*DaytradeHandler) http.HandlerFunc, cases []daytradeHandlerCase) {
	t.Helper()
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			m := mock_usecase.NewMockDaytradeInteractor(ctrl)
			if tt.expect != nil {
				tt.expect(m)
			}
			h := NewDaytradeHandler(m, driver.NewHTTPServer(), zap.NewNop())
			w := httptest.NewRecorder()
			method(h)(w, httptest.NewRequest(http.MethodGet, "/daytrade?"+tt.query, strings.NewReader(tt.body)))
			assert.Equal(t, tt.wantStatus, w.Code)
			assert.Contains(t, w.Body.String(), tt.wantBody)
		})
	}
}

func daytradeDate(day int) *time.Time {
	d := time.Date(2026, 9, day, 0, 0, 0, 0, time.Local)
	return &d
}

// rangeCases from / to を受け取る GET ハンドラー共通のケース
func rangeCases(expect func(m *mock_usecase.MockDaytradeInteractor, err error)) []daytradeHandlerCase {
	const query = "from=2026-09-01&to=2026-09-30"
	return []daytradeHandlerCase{
		{name: "正常系", query: query, wantStatus: http.StatusOK,
			expect: func(m *mock_usecase.MockDaytradeInteractor) { expect(m, nil) }},
		{name: "異常系: 日付形式が不正", query: "from=x", wantStatus: http.StatusBadRequest},
		{name: "異常系: usecase エラー", query: query, wantStatus: http.StatusInternalServerError,
			expect: func(m *mock_usecase.MockDaytradeInteractor) { expect(m, errors.New("db error")) }},
	}
}

func TestDaytradeHandler_ImportSBICsv(t *testing.T) {
	tests := []struct {
		name       string
		field      string
		result     error
		wantStatus int
	}{
		{name: "正常系", field: "file", wantStatus: http.StatusOK},
		{name: "異常系: fileフィールドなし", field: "other", wantStatus: http.StatusBadRequest},
		{name: "異常系: CSVの解析エラー", field: "file", result: errors.Wrap(daytrade.ErrParse, "line 1"), wantStatus: http.StatusUnprocessableEntity},
		{name: "異常系: usecase エラー", field: "file", result: errors.New("db error"), wantStatus: http.StatusInternalServerError},
		{name: "異常系: マルチパートでない", wantStatus: http.StatusBadRequest},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			m := mock_usecase.NewMockDaytradeInteractor(ctrl)
			body := &bytes.Buffer{}
			contentType := "text/plain"
			if tt.field != "" {
				mw := multipart.NewWriter(body)
				part, err := mw.CreateFormFile(tt.field, "a.csv")
				require.NoError(t, err)
				_, err = part.Write([]byte("csv"))
				require.NoError(t, err)
				require.NoError(t, mw.Close())
				contentType = mw.FormDataContentType()
			}
			if tt.field == "file" {
				m.EXPECT().ImportSBICsv(gomock.Any(), gomock.Any()).DoAndReturn(
					func(_ context.Context, r io.Reader) (*models.DaytradeImportResult, error) {
						got, err := io.ReadAll(r)
						assert.NoError(t, err)
						assert.Equal(t, "csv", string(got))
						return &models.DaytradeImportResult{}, tt.result
					})
			}
			h := NewDaytradeHandler(m, driver.NewHTTPServer(), zap.NewNop())
			req := httptest.NewRequest(http.MethodPost, "/daytrade/import", body)
			req.Header.Set("Content-Type", contentType)
			w := httptest.NewRecorder()
			h.ImportSBICsv(w, req)
			assert.Equal(t, tt.wantStatus, w.Code)
		})
	}
}

func TestDaytradeHandler_GetSummary(t *testing.T) {
	cases := rangeCases(func(m *mock_usecase.MockDaytradeInteractor, err error) {
		m.EXPECT().GetSummary(gomock.Any(), gomock.Eq(daytradeDate(1)), gomock.Eq(daytradeDate(30)), gomock.Eq(models.DaytradeSummaryGranularity("daily"))).Return(nil, err)
	})
	cases[0].wantBody = `"from":"2026-09-01","to":"2026-09-30"`
	cases = append(cases, daytradeHandlerCase{name: "異常系: granularityが不正", query: "granularity=weekly", wantStatus: http.StatusBadRequest})
	runDaytradeHandlerCases(t, func(h *DaytradeHandler) http.HandlerFunc { return h.GetSummary }, cases)
}

func TestDaytradeHandler_GetExecutionsByDate(t *testing.T) {
	runDaytradeHandlerCases(t, func(h *DaytradeHandler) http.HandlerFunc { return h.GetExecutionsByDate }, []daytradeHandlerCase{
		{name: "正常系", query: "date=2026-09-01", wantStatus: http.StatusOK, wantBody: `"date":"2026-09-01"`,
			expect: func(m *mock_usecase.MockDaytradeInteractor) {
				m.EXPECT().GetExecutionsByDate(gomock.Any(), gomock.Eq(*daytradeDate(1))).Return(nil, nil)
			}},
		{name: "異常系: dateなし", wantStatus: http.StatusBadRequest},
		{name: "異常系: dateの形式が不正", query: "date=x", wantStatus: http.StatusBadRequest},
		{name: "異常系: usecase エラー", query: "date=2026-09-01", wantStatus: http.StatusInternalServerError,
			expect: func(m *mock_usecase.MockDaytradeInteractor) {
				m.EXPECT().GetExecutionsByDate(gomock.Any(), gomock.Eq(*daytradeDate(1))).Return(nil, errors.New("db error"))
			}},
	})
}

func TestDaytradeHandler_GetSummaryByTickerSymbol(t *testing.T) {
	cases := rangeCases(func(m *mock_usecase.MockDaytradeInteractor, err error) {
		m.EXPECT().GetSummaryByTickerSymbol(gomock.Any(), gomock.Eq(daytradeDate(1)), gomock.Eq(daytradeDate(30))).Return(nil, err)
	})
	cases[0].wantBody = `"from":"2026-09-01","to":"2026-09-30"`
	runDaytradeHandlerCases(t, func(h *DaytradeHandler) http.HandlerFunc { return h.GetSummaryByTickerSymbol }, cases)
}

func TestDaytradeHandler_GetStats(t *testing.T) {
	runDaytradeHandlerCases(t, func(h *DaytradeHandler) http.HandlerFunc { return h.GetStats },
		rangeCases(func(m *mock_usecase.MockDaytradeInteractor, err error) {
			m.EXPECT().GetPeriodStats(gomock.Any(), gomock.Eq(daytradeDate(1)), gomock.Eq(daytradeDate(30))).Return(&models.DaytradePeriodStats{}, err)
		}))
}

func TestDaytradeHandler_GetInsights(t *testing.T) {
	runDaytradeHandlerCases(t, func(h *DaytradeHandler) http.HandlerFunc { return h.GetInsights },
		rangeCases(func(m *mock_usecase.MockDaytradeInteractor, err error) {
			m.EXPECT().GetInsights(gomock.Any(), gomock.Eq(daytradeDate(1)), gomock.Eq(daytradeDate(30))).Return(&models.DaytradeInsights{}, err)
		}))
}

func TestDaytradeHandler_GetTrades(t *testing.T) {
	runDaytradeHandlerCases(t, func(h *DaytradeHandler) http.HandlerFunc { return h.GetTrades },
		rangeCases(func(m *mock_usecase.MockDaytradeInteractor, err error) {
			m.EXPECT().GetTrades(gomock.Any(), gomock.Eq(daytradeDate(1)), gomock.Eq(daytradeDate(30))).Return(nil, err)
		}))
}

func TestDaytradeHandler_GetFeeReport(t *testing.T) {
	runDaytradeHandlerCases(t, func(h *DaytradeHandler) http.HandlerFunc { return h.GetFeeReport },
		rangeCases(func(m *mock_usecase.MockDaytradeInteractor, err error) {
			m.EXPECT().GetFeeReport(gomock.Any(), gomock.Eq(daytradeDate(1)), gomock.Eq(daytradeDate(30))).Return(&models.DaytradeFeeReport{}, err)
		}))
}

func TestDaytradeHandler_GetTagStats(t *testing.T) {
	runDaytradeHandlerCases(t, func(h *DaytradeHandler) http.HandlerFunc { return h.GetTagStats },
		rangeCases(func(m *mock_usecase.MockDaytradeInteractor, err error) {
			m.EXPECT().GetTagStats(gomock.Any(), gomock.Eq(daytradeDate(1)), gomock.Eq(daytradeDate(30))).Return(nil, err)
		}))
}

func TestDaytradeHandler_GetCoveredRange(t *testing.T) {
	runDaytradeHandlerCases(t, func(h *DaytradeHandler) http.HandlerFunc { return h.GetCoveredRange }, []daytradeHandlerCase{
		{name: "正常系", wantStatus: http.StatusOK, wantBody: `"min":"2026-09-01","max":"2026-09-30"`,
			expect: func(m *mock_usecase.MockDaytradeInteractor) {
				m.EXPECT().GetCoveredRange(gomock.Any()).Return(daytradeDate(1), daytradeDate(30), nil)
			}},
		{name: "異常系: usecase エラー", wantStatus: http.StatusInternalServerError,
			expect: func(m *mock_usecase.MockDaytradeInteractor) {
				m.EXPECT().GetCoveredRange(gomock.Any()).Return(nil, nil, errors.New("db error"))
			}},
	})
}

func TestDaytradeHandler_UpsertTradeNote(t *testing.T) {
	const valid = `{"tickerSymbol":"7203","executedOn":"2026-09-01","direction":"long","memo":"m","tags":["a"],"declaredStopPrice":"100.5"}`
	stop := decimal.RequireFromString("100.5")
	record := &models.DaytradeTradeNoteRecord{
		TickerSymbol: "7203", ExecutedOn: time.Date(2026, 9, 1, 0, 0, 0, 0, time.UTC),
		Direction: "long", Memo: "m", Tags: []string{"a"}, DeclaredStopPrice: &stop,
	}
	runDaytradeHandlerCases(t, func(h *DaytradeHandler) http.HandlerFunc { return h.UpsertTradeNote }, []daytradeHandlerCase{
		{name: "正常系", body: valid, wantStatus: http.StatusNoContent,
			expect: func(m *mock_usecase.MockDaytradeInteractor) {
				m.EXPECT().UpsertTradeNote(gomock.Any(), gomock.Eq(record)).Return(nil)
			}},
		{name: "異常系: JSONが不正", body: "{", wantStatus: http.StatusBadRequest},
		{name: "異常系: 必須項目なし", body: "{}", wantStatus: http.StatusBadRequest},
		{name: "異常系: 日付が不正", body: `{"tickerSymbol":"7203","executedOn":"x","direction":"long"}`, wantStatus: http.StatusBadRequest},
		{name: "異常系: 損切り価格が不正", body: `{"tickerSymbol":"7203","executedOn":"2026-09-01","direction":"long","declaredStopPrice":"x"}`, wantStatus: http.StatusBadRequest},
		{name: "異常系: usecase エラー", body: valid, wantStatus: http.StatusInternalServerError,
			expect: func(m *mock_usecase.MockDaytradeInteractor) {
				m.EXPECT().UpsertTradeNote(gomock.Any(), gomock.Eq(record)).Return(errors.New("db error"))
			}},
	})
}
