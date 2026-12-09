//go:build wireinject
// +build wireinject

package di

import (
	"testing"

	"github.com/google/wire"
	"gorm.io/gorm"

	infraexporter "platform-go/internal/infrastructure/exporter"
	"platform-go/internal/infrastructure/queryservice"
	"platform-go/internal/infrastructure/repository"
	"platform-go/internal/interfaces/controller"
	"platform-go/internal/usecases"
	financequeryservice "platform-go/internal/usecases/finance/queryservice"
	financeusecase "platform-go/internal/usecases/finance/usecase"
	homestayqueryservice "platform-go/internal/usecases/homestays/queryservice"
	homestayusecase "platform-go/internal/usecases/homestays/usecase"
	itineraryexporter "platform-go/internal/usecases/itineraries/exporter"
	itineraryqueryservice "platform-go/internal/usecases/itineraries/queryservice"
	itineraryusecase "platform-go/internal/usecases/itineraries/usecase"
	selectionqueryservice "platform-go/internal/usecases/selections/queryservice"
	selectionusecase "platform-go/internal/usecases/selections/usecase"
	travellocationqueryservice "platform-go/internal/usecases/travel_locations/queryservice"
	travellocationusecase "platform-go/internal/usecases/travel_locations/usecase"
	travelmemoryqueryservice "platform-go/internal/usecases/travel_memories/queryservice"
	travelmemoryusecase "platform-go/internal/usecases/travel_memories/usecase"
)

type TestHandlerSet struct {
	Handler               *controller.UserController
	HomestayHandler       controller.HomestayController
	TravelLocationHandler controller.TravelLocationController
	TravelMemoryHandler   controller.TravelMemoryController
	SelectionHandler      controller.SelectionController
	ItineraryHandler      controller.ItineraryController
	FinanceHandler        controller.FinanceController
	HealthHandler         controller.HealthController
	DB                    *gorm.DB
}

func TestInitializeControllers(t *testing.T, db *gorm.DB) (*TestHandlerSet, error) {
	wire.Build(
		repository.NewSchemaDB,
		repository.NewMySQLUserRepository,
		repository.NewHomestayRepository,
		repository.NewHomestayRoomRepository,
		repository.NewHomestayImageRepository,
		repository.NewTravelLocationRepository,
		repository.NewTravelMemoryRepository,
		repository.NewTravelMemoryDayRepository,
		repository.NewTravelMemoryPhotoRepository,
		repository.NewItineraryRepository,
		repository.NewItineraryThemeRepository,
		repository.NewItineraryDayRepository,
		repository.NewItineraryActivityRepository,
		repository.NewFinanceTransactionRepository,
		repository.NewFinanceBudgetRepository,
		queryservice.NewUserQueryService,
		queryservice.NewHomestayQueryService,
		queryservice.NewTravelLocationQueryService,
		queryservice.NewTravelMemoryQueryService,
		queryservice.NewSelectionQueryService,
		queryservice.NewItineraryQueryService,
		queryservice.NewFinanceQueryService,
		infraexporter.NewItineraryExcelExporter,
		wire.Bind(new(itineraryexporter.ItineraryExporter), new(*infraexporter.ItineraryExcelExporter)),
		wire.Bind(new(homestayqueryservice.HomestayQueryService), new(*queryservice.HomestayQueryService)),
		wire.Bind(new(travellocationqueryservice.TravelLocationQueryService), new(*queryservice.TravelLocationQueryService)),
		wire.Bind(new(travelmemoryqueryservice.TravelMemoryQueryService), new(*queryservice.TravelMemoryQueryService)),
		wire.Bind(new(selectionqueryservice.SelectionQueryService), new(*queryservice.SelectionQueryService)),
		wire.Bind(new(itineraryqueryservice.ItineraryQueryService), new(*queryservice.ItineraryQueryService)),
		wire.Bind(new(financequeryservice.FinanceQueryService), new(*queryservice.FinanceQueryService)),
		usecases.NewUserUsecase,
		homestayusecase.NewFetchHomestaysUseCase,
		homestayusecase.NewCreateHomestayUsecase,
		homestayusecase.NewFetchHomestayByIDUseCase,
		homestayusecase.NewUpdateHomestayUsecase,
		homestayusecase.NewDeleteHomestayUsecase,
		travellocationusecase.NewFetchTravelLocationsUsecase,
		travellocationusecase.NewCreateTravelLocationUsecase,
		travellocationusecase.NewFetchTravelLocationByIDUsecase,
		travellocationusecase.NewUpdateTravelLocationUsecase,
		travellocationusecase.NewDeleteTravelLocationUsecase,
		travelmemoryusecase.NewFetchTravelMemoriesUseCase,
		travelmemoryusecase.NewCreateTravelMemoryUseCase,
		travelmemoryusecase.NewFetchTravelMemoryByIDUseCase,
		travelmemoryusecase.NewUpdateTravelMemoryUseCase,
		travelmemoryusecase.NewDeleteTravelMemoryUseCase,
		selectionusecase.NewFetchSelectionTravelLocationsUseCase,
		selectionusecase.NewFetchSelectionTravelThemesUseCase,
		selectionusecase.NewFetchSelectionFinanceMembersUseCase,
		itineraryusecase.NewFetchItinerariesUseCase,
		itineraryusecase.NewFetchItineraryByIDUseCase,
		itineraryusecase.NewCreateItineraryUseCase,
		itineraryusecase.NewUpdateItineraryUseCase,
		itineraryusecase.NewDeleteItineraryUseCase,
		itineraryusecase.NewExportItineraryUseCase,
		financeusecase.NewFetchFinanceOverviewUseCase,
		financeusecase.NewFetchFinanceTransactionsUseCase,
		financeusecase.NewCreateFinanceTransactionUseCase,
		financeusecase.NewUpdateFinanceTransactionUseCase,
		financeusecase.NewDeleteFinanceTransactionUseCase,
		financeusecase.NewFetchFinanceBudgetsUseCase,
		financeusecase.NewCreateFinanceBudgetUseCase,
		financeusecase.NewUpdateFinanceBudgetUseCase,
		financeusecase.NewDeleteFinanceBudgetUseCase,
		controller.NewUserController,
		controller.NewHomestayController,
		controller.NewTravelLocationController,
		controller.NewTravelMemoryController,
		controller.NewSelectionController,
		controller.NewItineraryController,
		controller.NewFinanceController,
		controller.NewHealthController,
		wire.Struct(new(TestHandlerSet), "*"),
	)
	return nil, nil
}
