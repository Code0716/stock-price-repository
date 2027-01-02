package handler

import (
	"net/http"
	"time"

	"go.uber.org/zap"

	"github.com/Code0716/stock-price-repository/usecase"
)

type TechnicalSignalsHandler struct {
	usecase usecase.TechnicalSignalsInteractor
	logger  *zap.Logger
}

func NewTechnicalSignalsHandler(u usecase.TechnicalSignalsInteractor, l *zap.Logger) *TechnicalSignalsHandler {
	return &TechnicalSignalsHandler{usecase: u, logger: l}
}

// GetTechnicalSignals GET /technical-signals
// 最新営業日のシグナル一覧を返す。その日の分が未作成なら updated=false と空の stocks を返す。
func (h *TechnicalSignalsHandler) GetTechnicalSignals(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	list, err := h.usecase.GetTechnicalSignals(r.Context(), time.Now())
	if err != nil {
		writeError(w, h.logger, "technical signals get failed", err)
		return
	}
	respondJSON(w, h.logger, list)
}
