//go:build wireinject

package di

import (
	"context"
	"net/http"

	"github.com/Code0716/stock-price-repository/driver"
	"github.com/Code0716/stock-price-repository/entrypoint/api/handler"
	"github.com/Code0716/stock-price-repository/entrypoint/api/router"
	"github.com/Code0716/stock-price-repository/entrypoint/grpc/server"
	"github.com/Code0716/stock-price-repository/infrastructure/cli"
	"github.com/Code0716/stock-price-repository/infrastructure/cli/commands"
	"github.com/Code0716/stock-price-repository/infrastructure/database"
	"github.com/Code0716/stock-price-repository/infrastructure/gateway"
	"github.com/Code0716/stock-price-repository/usecase"
	"go.uber.org/zap"

	"github.com/google/wire"
)

var usecaseSet = wire.NewSet(
	usecase.NewStockBrandInteractor,
	usecase.NewIndexInteractor,
	usecase.NewStockBrandsDailyPriceInteractor,
	usecase.NewAdjustHistoricalDataForStockSplit,
	usecase.NewAdjustHistoricalDataForStockConsolidation,
	usecase.NewDaytradeInteractor,
	usecase.NewReturnAnalysisInteractor,
	usecase.NewBacktestInteractor,
	usecase.NewValuationInteractor,
	usecase.NewTechnicalIndicatorsInteractor,
	usecase.NewSectorPerformanceInteractor,
	usecase.NewCreateQuizDailyUniverseInteractor,
	usecase.NewGradeQuizAnswersInteractor,
	usecase.NewQuizInteractor,
	usecase.NewNotificationHistoryInteractor,
	usecase.NewSyncMarketCalendarInteractor,
	usecase.NewMarketCalendarInteractor,
	usecase.NewCreateTechnicalSignalsInteractor,
	usecase.NewTechnicalSignalsInteractor,
)

var driverSet = wire.NewSet(
	driver.NewGorm,
	driver.NewDBConn,
	driver.NewHTTPRequest,
	driver.NewHTTPServer,
	driver.NewSlackAPIClient,
	gateway.NewRecordingSlackAPIClient,
	driver.OpenRedis,
	driver.NewStockAPIClient,
	driver.NewEconomicCalendarClient,
	driver.NewMySQLDumpClient,
	driver.NewBoxAPIClient,
	driver.NewLogger,
)

var cliSet = wire.NewSet(
	cli.NewRunner,
	commands.NewHealthCheckCommand,
	commands.NewUpdateStockBrandsV1Command,
	commands.NewCreateHistoricalDailyStockPricesV1Command,
	commands.NewRebuildAnalyzeDailyPricesV1Command,
	commands.NewCreateDailyStockPriceV1Command,
	commands.NewCreateNikkeiAndDjiHistoricalDataV1Command,
	commands.NewAdjustHistoricalDataForStockSplitCommand,
	commands.NewAdjustHistoricalDataForStockConsolidationCommand,
	commands.NewExportYearlyDataCommand,
	commands.NewExportMasterDataCommand,
	commands.NewSyncFinAnnouncementsCommand,
	commands.NewSyncFinStatementsCommand,
	commands.NewSyncFinStatementsAllStocksCommand,
	commands.NewGradeQuizAnswersV1Command,
	commands.NewCreateQuizDailyUniverseV1Command,
	commands.NewSyncMarketCalendarCommand,
	commands.NewCreateTechnicalSignalsV1Command,
)

var databaseSet = wire.NewSet(
	database.NewTransaction,
	database.NewStockBrandRepositoryImpl,
	database.NewNikkeiRepositoryImpl,
	database.NewDjiRepositoryImpl,
	database.NewTopixRepositoryImpl,
	database.NewStockBrandsDailyPriceRepositoryImpl,
	database.NewAnalyzeStockBrandPriceHistoryRepositoryImpl,
	database.NewStockBrandsDailyPriceForAnalyzeRepositoryImpl,
	database.NewAdjustedDailyPriceRepositoryImpl,
	database.NewHighVolumeStockBrandRepositoryImpl,
	database.NewAppliedStockSplitsHistoryRepositoryImpl,
	database.NewAppliedStockConsolidationsHistoryRepositoryImpl,
	database.NewFinAnnouncementRepositoryImpl,
	database.NewFinStatementRepositoryImpl,
	database.NewDaytradeExecutionRepositoryImpl,
	database.NewDaytradeTradeNoteRepositoryImpl,
	database.NewSector33AverageDailyPriceRepositoryImpl,
	database.NewSector17AverageDailyPriceRepositoryImpl,
	database.NewQuizDailyUniverseRepositoryImpl,
	database.NewQuizAnswerRepositoryImpl,
	database.NewNotificationHistoryRepositoryImpl,
	database.NewMarketCalendarRepositoryImpl,
	database.NewTechnicalSignalRepositoryImpl,
)

func InitializeCli(ctx context.Context) (*cli.Runner, func(), error) {
	wire.Build(
		cliSet,
		usecaseSet,
		databaseSet,
		driverSet,
	)
	return nil, nil, nil
}

var apiSet = wire.NewSet(
	handler.NewStockPriceHandler,
	handler.NewStockBrandHandler,
	handler.NewFinAnnouncementHandler,
	handler.NewFinStatementHandler,
	handler.NewDaytradeHandler,
	handler.NewReturnAnalysisHandler,
	handler.NewBacktestHandler,
	handler.NewValuationHandler,
	handler.NewTechnicalIndicatorsHandler,
	handler.NewSectorPerformanceHandler,
	handler.NewQuizHandler,
	handler.NewNotificationHandler,
	handler.NewMarketCalendarHandler,
	handler.NewTechnicalSignalsHandler,
	router.NewRouter,
)

func InitializeApiServer(ctx context.Context) (*http.ServeMux, func(), error) {
	wire.Build(
		apiSet,
		usecaseSet,
		databaseSet,
		driverSet,
	)
	return nil, nil, nil
}

var grpcSet = wire.NewSet(
	server.NewStockServiceServer,
	usecase.NewGetHighVolumeStockBrandsUseCase,
	wire.Struct(new(GrpcServerComponents), "*"),
)

type GrpcServerComponents struct {
	Server *server.StockServiceServer
	Logger *zap.Logger
}

var grpcDriverSet = wire.NewSet(
	driver.NewGorm,
	driver.NewDBConn,
	driver.NewHTTPRequest,
	driver.NewHTTPServer,
	driver.NewSlackAPIClient,
	gateway.NewRecordingSlackAPIClient,
	driver.OpenRedis,
	driver.NewStockAPIClient,
	driver.NewMySQLDumpClient,
	driver.NewLogger,
)

func InitializeStockServiceServer(ctx context.Context) (*GrpcServerComponents, func(), error) {
	wire.Build(
		grpcSet,
		databaseSet,
		grpcDriverSet,
	)
	return nil, nil, nil
}
