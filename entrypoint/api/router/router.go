package router

import (
	"net/http"

	"github.com/Code0716/stock-price-repository/entrypoint/api/handler"
)

func NewRouter(
	stockPriceHandler *handler.StockPriceHandler,
	stockBrandHandler *handler.StockBrandHandler,
	finAnnouncementHandler *handler.FinAnnouncementHandler,
	finStatementHandler *handler.FinStatementHandler,
	daytradeHandler *handler.DaytradeHandler,
	returnAnalysisHandler *handler.ReturnAnalysisHandler,
	backtestHandler *handler.BacktestHandler,
	valuationHandler *handler.ValuationHandler,
	technicalIndicatorsHandler *handler.TechnicalIndicatorsHandler,
	sectorPerformanceHandler *handler.SectorPerformanceHandler,
	quizHandler *handler.QuizHandler,
	notificationHandler *handler.NotificationHandler,
	marketCalendarHandler *handler.MarketCalendarHandler,
	technicalSignalsHandler *handler.TechnicalSignalsHandler,
) *http.ServeMux {
	mux := http.NewServeMux()
	if stockPriceHandler != nil {
		mux.HandleFunc("/daily-prices", stockPriceHandler.GetDailyPrices)
		mux.HandleFunc("/daily-prices/chart", stockPriceHandler.GetDailyPriceChart)
	}
	if returnAnalysisHandler != nil {
		mux.HandleFunc("/return-analysis", returnAnalysisHandler.GetReturnAnalysis)
	}
	if backtestHandler != nil {
		mux.HandleFunc("/backtest", backtestHandler.GetBacktest)
	}
	if valuationHandler != nil {
		mux.HandleFunc("/valuation", valuationHandler.GetValuation)
	}
	if technicalIndicatorsHandler != nil {
		mux.HandleFunc("/technical-indicators", technicalIndicatorsHandler.GetTechnicalIndicators)
	}
	if stockBrandHandler != nil {
		mux.HandleFunc("/stock-brands", stockBrandHandler.GetStockBrands)
	}
	if finAnnouncementHandler != nil {
		mux.HandleFunc("/fin-announcements", finAnnouncementHandler.GetFinAnnouncements)
		mux.HandleFunc("/fin-announcements/next", finAnnouncementHandler.GetNextFinAnnouncement)
	}
	if finStatementHandler != nil {
		mux.HandleFunc("/fin-statements", finStatementHandler.GetFinStatements)
	}
	if sectorPerformanceHandler != nil {
		mux.HandleFunc("/sector-performance", sectorPerformanceHandler.GetSectorPerformance)
	}
	if notificationHandler != nil {
		mux.HandleFunc("/notifications", notificationHandler.GetNotificationHistories)
	}
	registerQuizRoutes(mux, quizHandler)
	registerDaytradeRoutes(mux, daytradeHandler)
	registerMarketCalendarRoutes(mux, marketCalendarHandler)
	if technicalSignalsHandler != nil {
		mux.HandleFunc("/technical-signals", technicalSignalsHandler.GetTechnicalSignals)
	}
	return mux
}

func registerMarketCalendarRoutes(mux *http.ServeMux, marketCalendarHandler *handler.MarketCalendarHandler) {
	if marketCalendarHandler == nil {
		return
	}
	mux.HandleFunc("/market/calendar", marketCalendarHandler.GetMarketCalendar)
}

func registerQuizRoutes(mux *http.ServeMux, quizHandler *handler.QuizHandler) {
	if quizHandler == nil {
		return
	}
	mux.HandleFunc("/quiz/questions", quizHandler.GetQuestions)
	mux.HandleFunc("/quiz/chart", quizHandler.GetChart)
	mux.HandleFunc("/quiz/answers", quizHandler.SubmitAnswer)
	mux.HandleFunc("/quiz/results", quizHandler.GetResults)
	mux.HandleFunc("/quiz/stats", quizHandler.GetStats)
}

func registerDaytradeRoutes(mux *http.ServeMux, daytradeHandler *handler.DaytradeHandler) {
	if daytradeHandler == nil {
		return
	}
	mux.HandleFunc("/daytrade/executions/import", daytradeHandler.ImportSBICsv)
	mux.HandleFunc("/daytrade/summary", daytradeHandler.GetSummary)
	mux.HandleFunc("/daytrade/summary-by-symbol", daytradeHandler.GetSummaryByTickerSymbol)
	mux.HandleFunc("/daytrade/executions", daytradeHandler.GetExecutionsByDate)
	mux.HandleFunc("/daytrade/range", daytradeHandler.GetCoveredRange)
	mux.HandleFunc("/daytrade/stats", daytradeHandler.GetStats)
	mux.HandleFunc("/daytrade/insights", daytradeHandler.GetInsights)
	mux.HandleFunc("/daytrade/trades", daytradeHandler.GetTrades)
	mux.HandleFunc("/daytrade/trades/note", daytradeHandler.UpsertTradeNote)
	mux.HandleFunc("/daytrade/tag-stats", daytradeHandler.GetTagStats)
	mux.HandleFunc("/daytrade/fees", daytradeHandler.GetFeeReport)
}
