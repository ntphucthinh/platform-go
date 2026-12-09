package usecase

import (
	"context"
	"fmt"

	itineraryexporter "platform-go/internal/usecases/itineraries/exporter"
	itineraryqueryservice "platform-go/internal/usecases/itineraries/queryservice"
)

const itineraryExportContentType = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"

type ExportItineraryResult struct {
	Filename    string
	ContentType string
	Content     []byte
}

type ExportItineraryUseCase struct {
	queryService itineraryqueryservice.ItineraryQueryService
	exporter     itineraryexporter.ItineraryExporter
}

func NewExportItineraryUseCase(
	queryService itineraryqueryservice.ItineraryQueryService,
	exporter itineraryexporter.ItineraryExporter,
) *ExportItineraryUseCase {
	return &ExportItineraryUseCase{
		queryService: queryService,
		exporter:     exporter,
	}
}

func (uc *ExportItineraryUseCase) Execute(ctx context.Context, id int64) (*ExportItineraryResult, error) {
	it, err := uc.queryService.FetchItineraryByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if it == nil {
		return nil, ErrItineraryNotFound
	}

	content, err := uc.exporter.ExportXLSX(ctx, it)
	if err != nil {
		return nil, err
	}

	return &ExportItineraryResult{
		Filename:    fmt.Sprintf("itinerary-%d.xlsx", it.ID),
		ContentType: itineraryExportContentType,
		Content:     content,
	}, nil
}
