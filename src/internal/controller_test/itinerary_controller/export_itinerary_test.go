package itinerary_controller_test

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/xuri/excelize/v2"

	"platform-go/internal/controller_test/shared"
	"platform-go/tests/factory"
)

func TestItineraryController_ExportItinerary(t *testing.T) {
	t.Run("Normal_ExportItineraryXLSX", func(t *testing.T) {
		shared.SetupTestEnvironment(t)
		admin := shared.CreateLoginUser()

		loc := factory.NewTravelLocationFactory().
			WithLocationName("Lâm Đồng").
			WithCountryCode("VN").
			MustInsert(shared.TestDB)

		theme1 := factory.NewTravelThemeFactory().
			WithName("Thiên nhiên").
			MustInsert(shared.TestDB)

		theme2 := factory.NewTravelThemeFactory().
			WithName("Ẩm thực").
			MustInsert(shared.TestDB)

		itinerary := factory.NewItineraryFactory().
			WithLocationID(&loc.ID).
			WithName("Khám phá Đà Lạt").
			WithSuitableFor("Cặp đôi, nhóm bạn").
			WithDescription("Hành trình nhẹ nhàng tại Đà Lạt.").
			MustInsert(shared.TestDB)

		factory.NewItineraryThemeFactory().
			WithItineraryID(itinerary.ID).
			WithThemeID(theme1.ID).
			MustInsert(shared.TestDB)
		factory.NewItineraryThemeFactory().
			WithItineraryID(itinerary.ID).
			WithThemeID(theme2.ID).
			MustInsert(shared.TestDB)

		day1 := factory.NewItineraryDayFactory().
			WithItineraryID(itinerary.ID).
			WithDayNumber(1).
			WithTitle("Khám phá trung tâm").
			WithSummary("Cảm nhận không khí mát lành.").
			WithDayTips(`["Mang theo áo khoác nhẹ.", "Nên mang giày thể thao."]`).
			MustInsert(shared.TestDB)

		factory.NewItineraryDayFactory().
			WithItineraryID(itinerary.ID).
			WithDayNumber(2).
			WithTitle("Thiên nhiên và ngoại ô").
			WithSummary("Tham quan đồi chè.").
			WithDayTips(`["Đi sớm để săn mây."]`).
			MustInsert(shared.TestDB)

		factory.NewItineraryActivityFactory().
			WithItineraryDayID(day1.ID).
			WithStartTime("07:30:00").
			WithTitle("Ăn sáng tại chợ Đà Lạt").
			WithCategory("dining").
			WithDurationMinutes(90).
			WithLocation("Chợ Đà Lạt").
			WithGoogleMapsURL("https://www.google.com/maps?q=11.9427,108.4373").
			WithDescription("Thưởng thức bánh căn.").
			WithNotes("Nên đi sớm trước 8h00.").
			MustInsert(shared.TestDB)

		factory.NewItineraryActivityFactory().
			WithItineraryDayID(day1.ID).
			WithStartTime("10:00:00").
			WithTitle("Uống cà phê ngắm hồ").
			WithCategory("cafe").
			WithDurationMinutes(60).
			WithLocation("Hồ Xuân Hương").
			WithGoogleMapsURL("").
			WithDescription("").
			WithNotes("Góc chụp ảnh đẹp.").
			MustInsert(shared.TestDB)

		req := shared.NewRequest(t, admin, http.MethodGet, fmt.Sprintf("/itineraries/%d/export", itinerary.ID), nil)
		w := httptest.NewRecorder()
		shared.TestRouter.ServeHTTP(w, req)

		require.Equal(t, http.StatusOK, w.Code, w.Body.String())
		assert.Equal(t, "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", w.Header().Get("Content-Type"))
		assert.Equal(t, fmt.Sprintf(`attachment; filename="itinerary-%d.xlsx"`, itinerary.ID), w.Header().Get("Content-Disposition"))

		workbook, err := excelize.OpenReader(bytes.NewReader(w.Body.Bytes()))
		require.NoError(t, err)
		defer func() {
			_ = workbook.Close()
		}()

		assert.Equal(t, []string{"Export"}, workbook.GetSheetList())

		assertCell := func(cell, expected string) {
			t.Helper()
			val, err := workbook.GetCellValue("Export", cell)
			require.NoError(t, err)
			assert.Equal(t, expected, val, "unexpected value at cell %s", cell)
		}

		// Header block
		assertCell("B2", "Khám phá Đà Lạt")
		assertCell("B3", "Lâm Đồng")
		assertCell("B4", "2 ngày 1 đêm")
		assertCell("B5", "Cặp đôi, nhóm bạn")
		assertCell("B6", "Thiên nhiên, Ẩm thực")
		assertCell("B7", "Hành trình nhẹ nhàng tại Đà Lạt.")

		// Day 1 block (rows 9..14)
		assertCell("A9", "NGÀY 1: Khám phá trung tâm")
		assertCell("B10", "Cảm nhận không khí mát lành.")
		assertCell("B11", "• Mang theo áo khoác nhẹ.\n• Nên mang giày thể thao.")
		assertCell("A12", "STT")
		assertCell("A13", "1")
		assertCell("B13", "07:30")
		assertCell("C13", "Ăn sáng tại chợ Đà Lạt")
		assertCell("D13", "Ẩm thực")
		assertCell("E13", "1 giờ 30 phút")
		assertCell("F13", "Chợ Đà Lạt")
		assertCell("G13", "Thưởng thức bánh căn.\nLưu ý: Nên đi sớm trước 8h00.")
		assertCell("H13", "https://www.google.com/maps?q=11.9427,108.4373")

		hasLink, target, err := workbook.GetCellHyperLink("Export", "H13")
		require.NoError(t, err)
		assert.True(t, hasLink)
		assert.Equal(t, "https://www.google.com/maps?q=11.9427,108.4373", target)

		assertCell("A14", "2")
		assertCell("B14", "10:00")
		assertCell("C14", "Uống cà phê ngắm hồ")
		assertCell("D14", "Cà phê")
		assertCell("E14", "1 giờ")
		assertCell("F14", "Hồ Xuân Hương")
		assertCell("G14", "Góc chụp ảnh đẹp.")
		assertCell("H14", "")

		// Day 2 block (rows 16..19 after row 15 spacer)
		assertCell("A16", "NGÀY 2: Thiên nhiên và ngoại ô")
		assertCell("B17", "Tham quan đồi chè.")
		assertCell("B18", "Đi sớm để săn mây.")
		assertCell("A19", "STT")

		// Ensure no unresolved placeholders remain anywhere in the sheet
		rows, err := workbook.GetRows("Export")
		require.NoError(t, err)
		for rIdx, row := range rows {
			for cIdx, cell := range row {
				assert.False(t, strings.Contains(cell, "{{"), "unresolved placeholder at row %d col %d: %s", rIdx+1, cIdx+1, cell)
			}
		}
	})

	t.Run("Error_NotFound", func(t *testing.T) {
		shared.SetupTestEnvironment(t)
		admin := shared.CreateLoginUser()

		req := shared.NewRequest(t, admin, http.MethodGet, "/itineraries/999999/export", nil)
		w := httptest.NewRecorder()
		shared.TestRouter.ServeHTTP(w, req)

		assert.Equal(t, http.StatusNotFound, w.Code, w.Body.String())
	})

	t.Run("Error_InvalidID", func(t *testing.T) {
		shared.SetupTestEnvironment(t)
		admin := shared.CreateLoginUser()

		req := shared.NewRequest(t, admin, http.MethodGet, "/itineraries/0/export", nil)
		w := httptest.NewRecorder()
		shared.TestRouter.ServeHTTP(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code, w.Body.String())
	})

	t.Run("Error_Unauthorized", func(t *testing.T) {
		shared.SetupTestEnvironment(t)

		req := shared.NewUnAuthRequest(t, http.MethodGet, "/itineraries/1/export", nil)
		w := httptest.NewRecorder()
		shared.TestRouter.ServeHTTP(w, req)

		assert.Equal(t, http.StatusUnauthorized, w.Code, w.Body.String())
	})
}
