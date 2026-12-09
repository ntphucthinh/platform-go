package itineraries

import "embed"

//go:embed templates/itinerary_template.xlsx
var FS embed.FS

const ItineraryExportTemplatePath = "templates/itinerary_template.xlsx"
