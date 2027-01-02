package helper

import (
	"github.com/Code0716/stock-price-repository/infrastructure/cli"
	"github.com/Code0716/stock-price-repository/infrastructure/cli/commands"
	"github.com/Code0716/stock-price-repository/infrastructure/gateway"
	"github.com/Code0716/stock-price-repository/usecase"
)

type TestRunnerOptions struct {
	HealthCheckCommand                               *commands.HealthCheckCommand
	UpdateStockBrandsV1Command                       *commands.UpdateStockBrandsV1Command
	CreateHistoricalDailyStockPricesV1Command        *commands.CreateHistoricalDailyStockPricesV1Command
	CreateDailyStockPriceV1Command                   *commands.CreateDailyStockPriceV1Command
	RebuildAnalyzeDailyPricesV1Command               *commands.RebuildAnalyzeDailyPricesV1Command
	CreateNikkeiAndDjiHistoricalDataV1Command        *commands.CreateNikkeiAndDjiHistoricalDataV1Command
	AdjustHistoricalDataForStockSplitCommand         *commands.AdjustHistoricalDataForStockSplitCommand
	AdjustHistoricalDataForStockConsolidationCommand *commands.AdjustHistoricalDataForStockConsolidationCommand
	ExportYearlyDataCommand                          *commands.ExportYearlyDataCommand
	ExportMasterDataCommand                          *commands.ExportMasterDataCommand
	SyncFinAnnouncementsCommand                      *commands.SyncFinAnnouncementsCommand
	SyncFinStatementsCommand                         *commands.SyncFinStatementsCommand
	SyncFinStatementsAllStocksCommand                *commands.SyncFinStatementsAllStocksCommand
	GradeQuizAnswersV1Command                        *commands.GradeQuizAnswersV1Command
	CreateQuizDailyUniverseV1Command                 *commands.CreateQuizDailyUniverseV1Command
	SyncMarketCalendarCommand                        *commands.SyncMarketCalendarCommand
	CreateTechnicalSignalsV1Command                  *commands.CreateTechnicalSignalsV1Command
	IndexInteractor                                  usecase.IndexInteractor
	SlackAPIClient                                   gateway.SlackAPIClient
	MySQLDumpClient                                  gateway.MySQLDumpClient
	BoxClient                                        gateway.BoxClient
}

func NewTestRunner(opts TestRunnerOptions) *cli.Runner {
	if opts.HealthCheckCommand == nil {
		opts.HealthCheckCommand = commands.NewHealthCheckCommand(nil)
	}
	if opts.UpdateStockBrandsV1Command == nil {
		opts.UpdateStockBrandsV1Command = commands.NewUpdateStockBrandsV1Command(nil)
	}
	if opts.CreateHistoricalDailyStockPricesV1Command == nil {
		opts.CreateHistoricalDailyStockPricesV1Command = commands.NewCreateHistoricalDailyStockPricesV1Command(nil)
	}
	if opts.CreateDailyStockPriceV1Command == nil {
		opts.CreateDailyStockPriceV1Command = commands.NewCreateDailyStockPriceV1Command(nil)
	}
	if opts.RebuildAnalyzeDailyPricesV1Command == nil {
		opts.RebuildAnalyzeDailyPricesV1Command = commands.NewRebuildAnalyzeDailyPricesV1Command(nil)
	}
	if opts.CreateNikkeiAndDjiHistoricalDataV1Command == nil {
		opts.CreateNikkeiAndDjiHistoricalDataV1Command = commands.NewCreateNikkeiAndDjiHistoricalDataV1Command(nil)
	}
	if opts.AdjustHistoricalDataForStockSplitCommand == nil {
		opts.AdjustHistoricalDataForStockSplitCommand = commands.NewAdjustHistoricalDataForStockSplitCommand(nil)
	}
	if opts.AdjustHistoricalDataForStockConsolidationCommand == nil {
		opts.AdjustHistoricalDataForStockConsolidationCommand = commands.NewAdjustHistoricalDataForStockConsolidationCommand(nil)
	}
	if opts.ExportYearlyDataCommand == nil {
		opts.ExportYearlyDataCommand = commands.NewExportYearlyDataCommand(opts.MySQLDumpClient, opts.BoxClient)
	}
	if opts.ExportMasterDataCommand == nil {
		opts.ExportMasterDataCommand = commands.NewExportMasterDataCommand(opts.MySQLDumpClient, opts.BoxClient)
	}
	if opts.SyncFinAnnouncementsCommand == nil {
		opts.SyncFinAnnouncementsCommand = commands.NewSyncFinAnnouncementsCommand(nil)
	}
	if opts.SyncFinStatementsCommand == nil {
		opts.SyncFinStatementsCommand = commands.NewSyncFinStatementsCommand(nil)
	}
	if opts.SyncFinStatementsAllStocksCommand == nil {
		opts.SyncFinStatementsAllStocksCommand = commands.NewSyncFinStatementsAllStocksCommand(nil)
	}
	applyQuizCommandDefaults(&opts)

	return cli.NewRunner(
		opts.HealthCheckCommand,
		opts.UpdateStockBrandsV1Command,
		opts.CreateHistoricalDailyStockPricesV1Command,
		opts.CreateDailyStockPriceV1Command,
		opts.RebuildAnalyzeDailyPricesV1Command,
		opts.CreateNikkeiAndDjiHistoricalDataV1Command,
		opts.AdjustHistoricalDataForStockSplitCommand,
		opts.AdjustHistoricalDataForStockConsolidationCommand,
		opts.ExportYearlyDataCommand,
		opts.ExportMasterDataCommand,
		opts.SyncFinAnnouncementsCommand,
		opts.SyncFinStatementsCommand,
		opts.SyncFinStatementsAllStocksCommand,
		opts.GradeQuizAnswersV1Command,
		opts.CreateQuizDailyUniverseV1Command,
		opts.SyncMarketCalendarCommand,
		opts.CreateTechnicalSignalsV1Command,
		opts.IndexInteractor,
		opts.SlackAPIClient,
	)
}

func applyQuizCommandDefaults(opts *TestRunnerOptions) {
	if opts.GradeQuizAnswersV1Command == nil {
		opts.GradeQuizAnswersV1Command = commands.NewGradeQuizAnswersV1Command(nil)
	}
	if opts.CreateQuizDailyUniverseV1Command == nil {
		opts.CreateQuizDailyUniverseV1Command = commands.NewCreateQuizDailyUniverseV1Command(nil)
	}
	if opts.SyncMarketCalendarCommand == nil {
		opts.SyncMarketCalendarCommand = commands.NewSyncMarketCalendarCommand(nil)
	}
	if opts.CreateTechnicalSignalsV1Command == nil {
		opts.CreateTechnicalSignalsV1Command = commands.NewCreateTechnicalSignalsV1Command(nil)
	}
}
