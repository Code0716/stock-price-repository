package models

import (
	"time"

	"github.com/shopspring/decimal"
)

// テクニカルシグナルの種類。
const (
	SignalTypeSMA5x25         = "sma_5_25"
	SignalTypeSMA25x75        = "sma_25_75"
	SignalTypeMACD            = "macd"
	SignalTypeRSI             = "rsi_14"
	SignalTypeBollinger       = "bollinger_20_2"
	SignalTypeStochastics     = "stochastics_14_3"
	SignalTypeIchimokuSanyaku = "ichimoku_sanyaku"
	SignalSideBuy             = "buy"
	SignalSideSell            = "sell"
)

// TechnicalSignalHit 成立したシグナル1件（種類と側）。
type TechnicalSignalHit struct {
	Type string `json:"type"`
	Side string `json:"side"`
}

// TechnicalSignalDetection 1銘柄の判定結果。
type TechnicalSignalDetection struct {
	Close              decimal.Decimal
	PrevClose          decimal.Decimal
	AvgTradingValue20d decimal.Decimal
	Hits               []TechnicalSignalHit
}

// TechnicalSignal 保存する1行（1銘柄×1シグナル種類）。
type TechnicalSignal struct {
	AsOfDate           time.Time
	StockBrandID       string
	TickerSymbol       string
	SignalType         string
	Side               string
	ClosePrice         decimal.Decimal
	PrevClosePrice     decimal.Decimal
	AvgTradingValue20d decimal.Decimal
}

// TechnicalSignalStock 一覧の1銘柄。
type TechnicalSignalStock struct {
	TickerSymbol       string               `json:"tickerSymbol"`
	Name               string               `json:"name"`
	MarketCode         string               `json:"marketCode"`
	MarketName         string               `json:"marketName"`
	Close              decimal.Decimal      `json:"close"`
	PrevClose          decimal.Decimal      `json:"prevClose"`
	ChangeRate         decimal.Decimal      `json:"changeRate"`
	AvgTradingValue20d decimal.Decimal      `json:"avgTradingValue20d"`
	Signals            []TechnicalSignalHit `json:"signals"`
}

// TechnicalSignalList 最新営業日のシグナル一覧。
type TechnicalSignalList struct {
	AsOfDate string                  `json:"asOfDate"`
	Updated  bool                    `json:"updated"`
	Stocks   []*TechnicalSignalStock `json:"stocks"`
}
