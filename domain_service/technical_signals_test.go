package domain_service

import (
	"testing"
	"time"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Code0716/stock-price-repository/models"
)

var signalBaseDate = time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

// signalBars 高値=安値=終値の日足を作る。
func signalBars(closes []float64) []*models.StockBrandDailyPrice {
	bars := make([]*models.StockBrandDailyPrice, 0, len(closes))
	for i, c := range closes {
		d := decimal.NewFromFloat(c)
		bars = append(bars, &models.StockBrandDailyPrice{
			Date: signalBaseDate.AddDate(0, 0, i), High: d, Low: d, Close: d, Volume: 1000,
		})
	}
	return bars
}

func repeatClose(v float64, n int) []float64 {
	out := make([]float64, n)
	for i := range out {
		out[i] = v
	}
	return out
}

func rampCloses(start, step float64, n int) []float64 {
	out := make([]float64, n)
	for i := range out {
		out[i] = start + step*float64(i)
	}
	return out
}

// detectAt index 日を当日として判定する。
func detectAt(bars []*models.StockBrandDailyPrice, index int) *models.TechnicalSignalDetection {
	return DetectTechnicalSignals(bars, bars[index].Date, bars[index-1].Date)
}

func TestDetectTechnicalSignals_EachSignal(t *testing.T) {
	jumpUp := append(repeatClose(100, 90), 110)
	jumpDown := append(repeatClose(100, 90), 90)
	// 26本の中にだけ安値（高値）を置き、転換線と基準線に差を付けて最終日に抜ける。
	sanyakuUp := append(repeatClose(100, 90), 110)
	sanyakuUp[75] = 90
	sanyakuDown := append(repeatClose(100, 90), 90)
	sanyakuDown[75] = 110
	falling := rampCloses(200, -1, 90)
	rising := rampCloses(100, 1, 90)

	tests := []struct {
		signalType string
		side       string
		closes     []float64 // 末尾が成立日
	}{
		{models.SignalTypeSMA5x25, models.SignalSideBuy, jumpUp},
		{models.SignalTypeSMA5x25, models.SignalSideSell, jumpDown},
		{models.SignalTypeSMA25x75, models.SignalSideBuy, jumpUp},
		{models.SignalTypeSMA25x75, models.SignalSideSell, jumpDown},
		{models.SignalTypeMACD, models.SignalSideBuy, jumpUp},
		{models.SignalTypeMACD, models.SignalSideSell, jumpDown},
		{models.SignalTypeRSI, models.SignalSideBuy, append(falling[:90:90], falling[89]+20)},
		{models.SignalTypeRSI, models.SignalSideSell, append(rising[:90:90], rising[89]-20)},
		{models.SignalTypeBollinger, models.SignalSideBuy, jumpUp},
		{models.SignalTypeBollinger, models.SignalSideSell, jumpDown},
		{models.SignalTypeStochastics, models.SignalSideBuy, append(falling[:90:90], falling[89]+1)},
		{models.SignalTypeStochastics, models.SignalSideSell, append(rising[:90:90], rising[89]-1)},
		{models.SignalTypeIchimokuSanyaku, models.SignalSideBuy, sanyakuUp},
		{models.SignalTypeIchimokuSanyaku, models.SignalSideSell, sanyakuDown},
	}

	for _, tt := range tests {
		t.Run(tt.signalType+"_"+tt.side, func(t *testing.T) {
			want := models.TechnicalSignalHit{Type: tt.signalType, Side: tt.side}
			day := len(tt.closes) - 1
			// 翌日は同じ終値のまま（状態は続くが、新たな成立ではない）。
			next := append(append([]float64{}, tt.closes...), tt.closes[day])
			bars := signalBars(next)

			got := detectAt(bars, day)
			require.NotNil(t, got)
			assert.Contains(t, got.Hits, want, "成立した日")

			after := detectAt(bars, day+1)
			require.NotNil(t, after)
			assert.NotContains(t, after.Hits, want, "翌日")

			before := detectAt(bars, day-1)
			require.NotNil(t, before)
			assert.NotContains(t, before.Hits, want, "成立しない日（前日）")

			// 未来の日足に極端な値動きがあっても当日の判定は変わらない。
			future := append(append([]float64{}, tt.closes...), 1, 100000, 1, 100000, 50)
			assert.Equal(t, got, detectAt(signalBars(future), day), "未来の日足の影響")
		})
	}
}

func TestDetectTechnicalSignals_FlatHasNoSignal(t *testing.T) {
	bars := signalBars(repeatClose(100, 100))
	got := detectAt(bars, 99)
	require.NotNil(t, got)
	assert.Empty(t, got.Hits)
}

func TestDetectTechnicalSignals_Values(t *testing.T) {
	bars := signalBars(append(repeatClose(100, 20), 110))
	got := detectAt(bars, 20)
	require.NotNil(t, got)
	assert.Equal(t, "110", got.Close.String())
	assert.Equal(t, "100", got.PrevClose.String())
	// (100*1000*19 + 110*1000) / 20
	assert.Equal(t, "100500", got.AvgTradingValue20d.String())
}

func TestDetectTechnicalSignals_NotEvaluable(t *testing.T) {
	bars := signalBars(repeatClose(100, 30))

	assert.Nil(t, detectAt(bars, 19), "21本未満")
	assert.NotNil(t, detectAt(bars, 20), "21本ちょうど")
	assert.Nil(t, DetectTechnicalSignals(bars, bars[29].Date.AddDate(0, 0, 1), bars[29].Date), "当日の日足が無い")
	assert.Nil(t, DetectTechnicalSignals(bars, bars[29].Date, bars[27].Date), "前営業日の日足が無い")
	assert.Nil(t, DetectTechnicalSignals(nil, signalBaseDate, signalBaseDate), "日足なし")
}

func TestDetectTechnicalSignals_ShortHistory(t *testing.T) {
	// 30本では SMA75・MACD・一目は判定できず、0 からの見かけのクロスも出ない。
	bars := signalBars(append(repeatClose(100, 29), 110))
	got := detectAt(bars, 29)
	require.NotNil(t, got)
	types := make([]string, 0, len(got.Hits))
	for _, h := range got.Hits {
		types = append(types, h.Type)
	}
	assert.Equal(t, []string{models.SignalTypeSMA5x25, models.SignalTypeBollinger}, types)
}

// stochasticsBars 高値200・安値100で固定し、終値だけを指定する。
func stochasticsBars(prevClose, lastClose float64) []*models.StockBrandDailyPrice {
	bars := signalBars(append(repeatClose(prevClose, 30), lastClose))
	for _, b := range bars {
		b.High, b.Low = decimal.NewFromInt(200), decimal.NewFromInt(100)
	}
	return bars
}

func TestDetectTechnicalSignals_StochasticsThreshold(t *testing.T) {
	buy := models.TechnicalSignalHit{Type: models.SignalTypeStochastics, Side: models.SignalSideBuy}
	sell := models.TechnicalSignalHit{Type: models.SignalTypeStochastics, Side: models.SignalSideSell}

	assert.Contains(t, detectAt(stochasticsBars(100, 120), 30).Hits, buy, "%K=20 は含む")
	assert.NotContains(t, detectAt(stochasticsBars(100, 120.1), 30).Hits, buy, "%K が 20 超は含まない")
	assert.Contains(t, detectAt(stochasticsBars(200, 180), 30).Hits, sell, "%K=80 は含む")
	assert.NotContains(t, detectAt(stochasticsBars(200, 179.9), 30).Hits, sell, "%K が 80 未満は含まない")
}

func TestCrossed(t *testing.T) {
	d := decimal.NewFromInt
	assert.True(t, crossedAbove(d(30), d(30), d(31), d(30)), "前日同値から上抜け")
	assert.False(t, crossedAbove(d(29), d(30), d(30), d(30)), "当日同値は上抜けでない")
	assert.False(t, crossedAbove(d(31), d(30), d(32), d(30)), "前日から上")
	assert.True(t, crossedBelow(d(70), d(70), d(69), d(70)), "前日同値から下抜け")
	assert.False(t, crossedBelow(d(71), d(70), d(70), d(70)), "当日同値は下抜けでない")
	assert.False(t, crossedBelow(d(69), d(70), d(68), d(70)), "前日から下")
}

// rangeBars 高値・安値を固定し、終値だけを指定する。
func rangeBars(high, low float64, closes []float64) []*models.StockBrandDailyPrice {
	bars := signalBars(closes)
	for _, b := range bars {
		b.High, b.Low = decimal.NewFromFloat(high), decimal.NewFromFloat(low)
	}
	return bars
}

// %K が割り切れない値でも、%K と %D が数学的に同じなら同値として扱う。
func TestDetectTechnicalSignals_StochasticsEqualKD(t *testing.T) {
	// 前日は %K=%D=150/11、当日に上抜け。
	buyBars := rangeBars(111, 100, append(repeatClose(102, 30), 102, 101, 101.5, 102))
	assert.Contains(t, detectAt(buyBars, len(buyBars)-1).Hits,
		models.TechnicalSignalHit{Type: models.SignalTypeStochastics, Side: models.SignalSideBuy})

	// 当日は %K=%D=250/3 なので下抜けではない。
	sellBars := rangeBars(106, 100, append(repeatClose(106, 30), 106, 104, 106, 105))
	assert.NotContains(t, detectAt(sellBars, len(sellBars)-1).Hits,
		models.TechnicalSignalHit{Type: models.SignalTypeStochastics, Side: models.SignalSideSell})
}

// 丸め誤差で 70 をわずかに下回る値は、70 として扱う。
func TestRoundIndicator(t *testing.T) {
	seven, three := decimal.NewFromInt(7), decimal.NewFromInt(3)
	hundred, one := decimal.NewFromInt(100), decimal.NewFromInt(1)
	rsi := hundred.Sub(hundred.Div(one.Add(seven.Div(three))))
	require.NotEqual(t, "70", rsi.String(), "丸め誤差が出る前提")
	assert.Equal(t, "70", roundIndicator(rsi).String())
}

// 値幅ゼロが続いた銘柄が下げた日に、代用値の %K=0 から買いを出さない。
func TestDetectTechnicalSignals_StochasticsFlatRange(t *testing.T) {
	bars := signalBars(append(repeatClose(100, 30), 95.5))
	bars[30].High, bars[30].Low = decimal.NewFromInt(100), decimal.NewFromInt(95)

	got := detectAt(bars, 30)
	require.NotNil(t, got)
	assert.NotContains(t, got.Hits,
		models.TechnicalSignalHit{Type: models.SignalTypeStochastics, Side: models.SignalSideBuy})
}

// 値動きが無かった銘柄が下げた日に、代用値の RSI=100 から売りを出さない。
func TestDetectTechnicalSignals_RSIFlatHistory(t *testing.T) {
	got := detectAt(signalBars(append(repeatClose(100, 30), 99)), 30)
	require.NotNil(t, got)
	assert.NotContains(t, got.Hits,
		models.TechnicalSignalHit{Type: models.SignalTypeRSI, Side: models.SignalSideSell})
}

func TestAllEqual(t *testing.T) {
	assert.True(t, allEqual(ExtractClosePrices(signalBars(repeatClose(1, 3)))))
	assert.False(t, allEqual(ExtractClosePrices(signalBars([]float64{1, 1, 2}))))
}

func TestFlatRange(t *testing.T) {
	assert.True(t, flatRange(signalBars(repeatClose(1, 3))))
	assert.False(t, flatRange(signalBars([]float64{1, 1, 2})))
}

func TestTechnicalSignalTypeOrder(t *testing.T) {
	assert.Equal(t, 0, TechnicalSignalTypeOrder(models.SignalTypeSMA5x25))
	assert.Equal(t, 6, TechnicalSignalTypeOrder(models.SignalTypeIchimokuSanyaku))
	assert.Equal(t, 7, TechnicalSignalTypeOrder("unknown"), "未知の種類は末尾")
}

// 終値がちょうど +2σ の日は、平方根の丸め誤差があっても上抜けではない。
func TestDetectTechnicalSignals_BollingerExactBand(t *testing.T) {
	// 直近20本は 100 が16本、100.7 が4本（当日を含む）→ +2σ = 100.7。
	closes := repeatClose(100, 40)
	closes[25], closes[30], closes[35], closes[39] = 100.7, 100.7, 100.7, 100.7

	got := detectAt(signalBars(closes), 39)
	require.NotNil(t, got)
	assert.NotContains(t, got.Hits,
		models.TechnicalSignalHit{Type: models.SignalTypeBollinger, Side: models.SignalSideBuy})
}
