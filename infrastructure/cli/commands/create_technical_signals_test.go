package commands

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/urfave/cli/v2"
	"go.uber.org/mock/gomock"

	mock_usecase "github.com/Code0716/stock-price-repository/mock/usecase"
)

func TestCreateTechnicalSignalsV1Command_Action(t *testing.T) {
	for _, tt := range []struct {
		name string
		err  error
	}{{name: "正常系"}, {name: "異常系: usecase のエラーを返す", err: errors.New("boom")}} {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			m := mock_usecase.NewMockCreateTechnicalSignalsInteractor(ctrl)
			m.EXPECT().CreateTechnicalSignals(gomock.Any(), gomock.Any()).DoAndReturn(
				func(_ context.Context, now time.Time) error {
					assert.WithinDuration(t, time.Now(), now, time.Minute)
					return tt.err
				})

			app := cli.NewApp()
			app.Commands = []*cli.Command{NewCreateTechnicalSignalsV1Command(m).Command().CliCommand()}
			err := app.RunContext(context.Background(), []string{"spr", "create_technical_signals_v1"})
			assert.Equal(t, tt.err != nil, err != nil)
		})
	}
}
