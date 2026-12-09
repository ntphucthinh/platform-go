//go:build wireinject
// +build wireinject

package di

import (
	"github.com/google/wire"
	"gorm.io/gorm"

	"platform-go/internal/infrastructure/cloudinary"
	infraexporter "platform-go/internal/infrastructure/exporter"
	"platform-go/internal/infrastructure/queryservice"
	"platform-go/internal/infrastructure/repository"
	"platform-go/internal/infrastructure/security"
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
	"platform-go/internal/usecases/uploads"
)

// Application contains the HTTP endpoint controller and middleware dependencies.
// It is assembled by the application's composition root.
type Application struct {
	Controller  *controller.ServerController
	AuthUsecase *usecases.AuthUsecase
	DB          repository.DBInterface
}

func InitializeApplication(db *gorm.DB, jwtService *security.JWTService, secureCookies bool) *Application {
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
		cloudinary.NewClient,
		infraexporter.NewItineraryExcelExporter,
		wire.Bind(new(uploads.AssetClient), new(*cloudinary.Client)),
		wire.Bind(new(itineraryexporter.ItineraryExporter), new(*infraexporter.ItineraryExcelExporter)),
		wire.Bind(new(homestayqueryservice.HomestayQueryService), new(*queryservice.HomestayQueryService)),
		wire.Bind(new(travellocationqueryservice.TravelLocationQueryService), new(*queryservice.TravelLocationQueryService)),
		wire.Bind(new(travelmemoryqueryservice.TravelMemoryQueryService), new(*queryservice.TravelMemoryQueryService)),
		wire.Bind(new(selectionqueryservice.SelectionQueryService), new(*queryservice.SelectionQueryService)),
		wire.Bind(new(itineraryqueryservice.ItineraryQueryService), new(*queryservice.ItineraryQueryService)),
		wire.Bind(new(financequeryservice.FinanceQueryService), new(*queryservice.FinanceQueryService)),
		usecases.NewUserUsecase,
		usecases.NewAuthUsecase,
		uploads.NewUseCase,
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
		controller.NewAuthController,
		controller.NewHomestayController,
		controller.NewTravelLocationController,
		controller.NewTravelMemoryController,
		controller.NewSelectionController,
		controller.NewItineraryController,
		controller.NewFinanceController,
		controller.NewUploadController,
		controller.NewHealthController,
		controller.NewServerController,
		wire.Struct(new(Application), "*"),
	)
	return nil
}
