package commands

import (
	"time"

	"github.com/pkg/errors"
	"github.com/urfave/cli/v2"

	"github.com/Code0716/stock-price-repository/usecase"
)

// create_technical_signals_v1
type CreateTechnicalSignalsV1Command struct {
	createTechnicalSignalsInteractor usecase.CreateTechnicalSignalsInteractor
}

func NewCreateTechnicalSignalsV1Command(createTechnicalSignalsInteractor usecase.CreateTechnicalSignalsInteractor) *CreateTechnicalSignalsV1Command {
	return &CreateTechnicalSignalsV1Command{createTechnicalSignalsInteractor}
}

func (c *CreateTechnicalSignalsV1Command) Command() *Command {
	return &Command{
		Name:   "create_technical_signals_v1",
		Usage:  "当日の日足取得後、終値で新たに成立したテクニカルシグナルを主要市場の全銘柄について判定し保存する。",
		Action: c.Action,
	}
}

func (c *CreateTechnicalSignalsV1Command) Action(ctx *cli.Context) error {
	if err := c.createTechnicalSignalsInteractor.CreateTechnicalSignals(ctx.Context, time.Now()); err != nil {
		return errors.Wrap(err, "Action error")
	}
	return nil
}
