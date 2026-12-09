package exporter

import (
	"context"

	"platform-go/internal/infrastructure/qsdto"
)

// ItineraryExporter generates an exportable file from an itinerary detail DTO.
type ItineraryExporter interface {
	ExportXLSX(ctx context.Context, itinerary *qsdto.ItineraryDetailDto) ([]byte, error)
}
