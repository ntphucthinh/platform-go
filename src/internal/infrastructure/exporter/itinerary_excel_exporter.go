package exporter

import (
	"bytes"
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/cockroachdb/errors"
	"github.com/xuri/excelize/v2"

	"platform-go/internal/infrastructure/exporter/itineraries"
	"platform-go/internal/infrastructure/qsdto"
	itineraryexporter "platform-go/internal/usecases/itineraries/exporter"
)

const (
	exportSheetName        = "Export"
	dayTemplateSheetName   = "_DayTemplate"
	itineraryMaxCols       = 8
	itineraryDayStartRow   = 9
	itineraryTemplateEnd   = 35
	itineraryDaySpacerPt   = 10.0
	itineraryDayTmplRows   = 5
	itineraryActivityRowNo = 5
)

var _ itineraryexporter.ItineraryExporter = (*ItineraryExcelExporter)(nil)

// ItineraryExcelExporter renders itinerary details into an Excel (.xlsx) workbook
// using the embedded itinerary template.
type ItineraryExcelExporter struct{}

func NewItineraryExcelExporter() *ItineraryExcelExporter {
	return &ItineraryExcelExporter{}
}

func (e *ItineraryExcelExporter) ExportXLSX(_ context.Context, itinerary *qsdto.ItineraryDetailDto) ([]byte, error) {
	if itinerary == nil {
		return nil, errors.New("itinerary is nil")
	}

	tmplBytes, err := itineraries.FS.ReadFile(itineraries.ItineraryExportTemplatePath)
	if err != nil {
		return nil, errors.Wrap(err, "failed to read itinerary export template")
	}

	f, err := excelize.OpenReader(bytes.NewReader(tmplBytes))
	if err != nil {
		return nil, errors.Wrap(err, "failed to open itinerary export template")
	}
	defer func() {
		_ = f.Close()
	}()

	if err := fillItineraryHeader(f, itinerary); err != nil {
		return nil, err
	}

	if err := clearExistingDayRows(f); err != nil {
		return nil, err
	}

	dayTemplate, err := loadDayTemplate(f)
	if err != nil {
		return nil, err
	}

	currentRow := itineraryDayStartRow
	for idx, day := range itinerary.Days {
		nextRow, err := writeDayBlock(f, dayTemplate, currentRow, day)
		if err != nil {
			return nil, err
		}
		currentRow = nextRow

		if idx < len(itinerary.Days)-1 {
			if err := f.SetRowHeight(exportSheetName, currentRow, itineraryDaySpacerPt); err != nil {
				return nil, errors.Wrap(err, "failed to set day spacer row height")
			}
			currentRow++
		}
	}

	if err := f.DeleteSheet(dayTemplateSheetName); err != nil {
		return nil, errors.Wrap(err, "failed to remove day template sheet")
	}

	buf, err := f.WriteToBuffer()
	if err != nil {
		return nil, errors.Wrap(err, "failed to write itinerary workbook to buffer")
	}

	return buf.Bytes(), nil
}

type dayBlockTemplate struct {
	rowHeights [itineraryDayTmplRows]float64
	styles     [itineraryDayTmplRows][itineraryMaxCols]int
	values     [itineraryDayTmplRows][itineraryMaxCols]string
}

func loadDayTemplate(f *excelize.File) (*dayBlockTemplate, error) {
	tmpl := &dayBlockTemplate{}
	for r := 1; r <= itineraryDayTmplRows; r++ {
		ht, err := f.GetRowHeight(dayTemplateSheetName, r)
		if err != nil {
			return nil, errors.Wrapf(err, "failed to read template row %d height", r)
		}
		tmpl.rowHeights[r-1] = ht

		for c := 1; c <= itineraryMaxCols; c++ {
			cell, err := excelize.CoordinatesToCellName(c, r)
			if err != nil {
				return nil, errors.Wrap(err, "failed to convert template coordinates")
			}

			styleID, err := f.GetCellStyle(dayTemplateSheetName, cell)
			if err != nil {
				return nil, errors.Wrapf(err, "failed to read template style at %s", cell)
			}
			tmpl.styles[r-1][c-1] = styleID

			val, err := f.GetCellValue(dayTemplateSheetName, cell)
			if err != nil {
				return nil, errors.Wrapf(err, "failed to read template value at %s", cell)
			}
			tmpl.values[r-1][c-1] = val
		}
	}

	return tmpl, nil
}

func fillItineraryHeader(f *excelize.File, itinerary *qsdto.ItineraryDetailDto) error {
	themeNames := make([]string, 0, len(itinerary.Themes))
	for _, th := range itinerary.Themes {
		if name := strings.TrimSpace(th.Name); name != "" {
			themeNames = append(themeNames, name)
		}
	}

	replacements := map[string]string{
		"{{itinerary.itinerary_name}}": itinerary.ItineraryName,
		"{{itinerary.location_name}}":  derefString(itinerary.LocationName),
		"{{itinerary.duration}}":       itinerary.Duration,
		"{{itinerary.suitable_for}}":   derefString(itinerary.SuitableFor),
		"{{itinerary.theme_names}}":    strings.Join(themeNames, ", "),
		"{{itinerary.description}}":    derefString(itinerary.Description),
	}

	for r := 1; r < itineraryDayStartRow; r++ {
		for c := 1; c <= itineraryMaxCols; c++ {
			cell, err := excelize.CoordinatesToCellName(c, r)
			if err != nil {
				return errors.Wrap(err, "failed to convert header coordinates")
			}
			val, err := f.GetCellValue(exportSheetName, cell)
			if err != nil {
				return errors.Wrapf(err, "failed to read header cell %s", cell)
			}
			if !strings.Contains(val, "{{") {
				continue
			}

			updated := replacePlaceholders(val, replacements)
			if err := f.SetCellValue(exportSheetName, cell, updated); err != nil {
				return errors.Wrapf(err, "failed to write header cell %s", cell)
			}
		}
	}

	return nil
}

func clearExistingDayRows(f *excelize.File) error {
	for r := itineraryTemplateEnd; r >= itineraryDayStartRow; r-- {
		if err := f.RemoveRow(exportSheetName, r); err != nil {
			return errors.Wrapf(err, "failed to clear template row %d", r)
		}
	}
	return nil
}

func writeDayBlock(f *excelize.File, tmpl *dayBlockTemplate, startRow int, day qsdto.ItineraryDayDto) (int, error) {
	dayReplacements := map[string]string{
		"{{day.day_number}}": strconv.Itoa(day.DayNumber),
		"{{day.title}}":      day.Title,
		"{{day.summary}}":    derefString(day.Summary),
		"{{day.note}}":       formatDayTips(day.DayTips),
	}

	// Rows 1..4 of _DayTemplate: day banner, summary, note, and activities table header.
	for tmplRow := 1; tmplRow <= 4; tmplRow++ {
		targetRow := startRow + tmplRow - 1
		if err := copyRowStyling(f, tmpl, tmplRow, targetRow); err != nil {
			return 0, err
		}

		for c := 1; c <= itineraryMaxCols; c++ {
			val := tmpl.values[tmplRow-1][c-1]
			if val == "" {
				continue
			}
			cell, err := excelize.CoordinatesToCellName(c, targetRow)
			if err != nil {
				return 0, errors.Wrap(err, "failed to convert day cell coordinates")
			}
			updated := replacePlaceholders(val, dayReplacements)
			if err := f.SetCellValue(exportSheetName, cell, updated); err != nil {
				return 0, errors.Wrapf(err, "failed to set day cell %s", cell)
			}
		}
	}

	// Re-apply merged cells for rows 1..3 of the day block.
	dayMerges := [][2]string{
		{fmt.Sprintf("A%d", startRow), fmt.Sprintf("H%d", startRow)},
		{fmt.Sprintf("B%d", startRow+1), fmt.Sprintf("H%d", startRow+1)},
		{fmt.Sprintf("B%d", startRow+2), fmt.Sprintf("H%d", startRow+2)},
	}
	for _, m := range dayMerges {
		if err := f.MergeCell(exportSheetName, m[0], m[1]); err != nil {
			return 0, errors.Wrapf(err, "failed to merge day cells %s:%s", m[0], m[1])
		}
	}

	nextRow := startRow + 4
	for idx, act := range day.Activities {
		if err := copyRowStyling(f, tmpl, itineraryActivityRowNo, nextRow); err != nil {
			return 0, err
		}

		rowValues := []any{
			idx + 1,
			formatStartTime(act.StartTime),
			act.Title,
			formatActivityCategory(act.ActivityCategory),
			formatDurationMinutes(act.DurationMinutes),
			derefString(act.Location),
			formatExperienceNote(act.Description, act.Notes),
			derefString(act.GoogleMapsURL),
		}

		for c, val := range rowValues {
			cell, err := excelize.CoordinatesToCellName(c+1, nextRow)
			if err != nil {
				return 0, errors.Wrap(err, "failed to convert activity coordinates")
			}
			if err := f.SetCellValue(exportSheetName, cell, val); err != nil {
				return 0, errors.Wrapf(err, "failed to set activity cell %s", cell)
			}
		}

		if url := strings.TrimSpace(derefString(act.GoogleMapsURL)); url != "" {
			linkCell := fmt.Sprintf("H%d", nextRow)
			if err := f.SetCellHyperLink(exportSheetName, linkCell, url, "External"); err != nil {
				return 0, errors.Wrapf(err, "failed to set hyperlink at %s", linkCell)
			}
		}

		nextRow++
	}

	return nextRow, nil
}

func copyRowStyling(f *excelize.File, tmpl *dayBlockTemplate, tmplRow, targetRow int) error {
	if ht := tmpl.rowHeights[tmplRow-1]; ht > 0 {
		if err := f.SetRowHeight(exportSheetName, targetRow, ht); err != nil {
			return errors.Wrapf(err, "failed to set row %d height", targetRow)
		}
	}

	for c := 1; c <= itineraryMaxCols; c++ {
		cell, err := excelize.CoordinatesToCellName(c, targetRow)
		if err != nil {
			return errors.Wrap(err, "failed to convert coordinates for style copy")
		}
		if err := f.SetCellStyle(exportSheetName, cell, cell, tmpl.styles[tmplRow-1][c-1]); err != nil {
			return errors.Wrapf(err, "failed to set style at %s", cell)
		}
	}

	return nil
}

func replacePlaceholders(input string, replacements map[string]string) string {
	out := input
	for k, v := range replacements {
		out = strings.ReplaceAll(out, k, v)
	}
	return out
}

func derefString(s *string) string {
	if s == nil {
		return ""
	}
	return strings.TrimSpace(*s)
}

func formatDayTips(tips []string) string {
	cleaned := make([]string, 0, len(tips))
	for _, tip := range tips {
		if trimmed := strings.TrimSpace(tip); trimmed != "" {
			cleaned = append(cleaned, trimmed)
		}
	}
	if len(cleaned) == 0 {
		return ""
	}
	if len(cleaned) == 1 {
		return cleaned[0]
	}
	for i, tip := range cleaned {
		cleaned[i] = "• " + tip
	}
	return strings.Join(cleaned, "\n")
}

func formatStartTime(startTime string) string {
	trimmed := strings.TrimSpace(startTime)
	if len(trimmed) >= 5 && trimmed[2] == ':' {
		return trimmed[:5]
	}
	return trimmed
}

func formatActivityCategory(category *string) string {
	if category == nil {
		return ""
	}
	switch strings.TrimSpace(*category) {
	case "dining":
		return "Ẩm thực"
	case "sightseeing":
		return "Tham quan"
	case "nature":
		return "Thiên nhiên"
	case "cafe":
		return "Cà phê"
	case "shopping":
		return "Mua sắm"
	case "rest":
		return "Nghỉ ngơi"
	case "other":
		return "Khác"
	default:
		return strings.TrimSpace(*category)
	}
}

func formatDurationMinutes(minutes *int) string {
	if minutes == nil || *minutes <= 0 {
		return ""
	}
	total := *minutes
	hours := total / 60
	mins := total % 60
	switch {
	case hours > 0 && mins > 0:
		return fmt.Sprintf("%d giờ %d phút", hours, mins)
	case hours > 0:
		return fmt.Sprintf("%d giờ", hours)
	default:
		return fmt.Sprintf("%d phút", mins)
	}
}

func formatExperienceNote(description, notes *string) string {
	desc := derefString(description)
	note := derefString(notes)
	switch {
	case desc != "" && note != "":
		return fmt.Sprintf("%s\nLưu ý: %s", desc, note)
	case desc != "":
		return desc
	default:
		return note
	}
}
