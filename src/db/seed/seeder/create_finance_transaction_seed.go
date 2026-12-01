package seeder

import (
	"fmt"
	"time"

	"gorm.io/gorm"

	"platform-go/internal/infrastructure/dbmodel"
	"platform-go/internal/infrastructure/repository"
	"platform-go/tests/factory"
)

// CreateFinanceTransactions creates initial finance transaction seed data for ~15 days in the current month.
func CreateFinanceTransactions(db repository.DBInterface, members []dbmodel.FinanceMember) []dbmodel.FinanceTransaction {
	if len(members) == 0 {
		fmt.Println("No finance members provided. Skipping finance transaction seed.")
		return nil
	}

	var count int64
	if err := db.GetDB().Model(&dbmodel.FinanceTransaction{}).Count(&count).Error; err == nil && count > 0 {
		fmt.Println("Finance transaction data already exists. Skipping finance transaction seed.")
		var existing []dbmodel.FinanceTransaction
		db.GetDB().Find(&existing)
		return existing
	}

	now := time.Now()
	year, month := now.Year(), now.Month()
	dateForDay := func(day int) time.Time {
		return time.Date(year, month, day, 0, 0, 0, 0, time.Local)
	}

	firstMemberID := members[0].ID
	secondMemberID := firstMemberID
	if len(members) > 1 {
		secondMemberID = members[1].ID
	}

	type txSeed struct {
		memberID int64
		day      int
		txType   string
		amount   uint64
		category string
		note     string
	}

	// 15 days of transactions within the current month (days 1 to 15)
	seeds := []txSeed{
		// Day 1
		{firstMemberID, 1, "income", 20000000, "salary", "Lương tháng"},
		{secondMemberID, 1, "income", 25000000, "salary", "Lương tháng"},
		{firstMemberID, 1, "expense", 85000, "food", "Cà phê & ăn sáng"},
		// Day 2
		{firstMemberID, 2, "expense", 150000, "food", "Ăn trưa văn phòng"},
		{secondMemberID, 2, "expense", 200000, "transport", "Đổ xăng xe máy"},
		// Day 3
		{secondMemberID, 3, "expense", 1200000, "utilities", "Tiền điện nước tháng này"},
		{firstMemberID, 3, "expense", 350000, "shopping", "Mua đồ gia dụng"},
		// Day 4
		{firstMemberID, 4, "expense", 120000, "food", "Bún bò & trà sữa"},
		// Day 5
		{secondMemberID, 5, "income", 3000000, "bonus", "Thưởng dự án"},
		{secondMemberID, 5, "expense", 450000, "entertainment", "Xem phim & ăn tối cuối tuần"},
		// Day 6
		{firstMemberID, 6, "expense", 280000, "healthcare", "Mua vitamin & thuốc bổ"},
		// Day 7
		{secondMemberID, 7, "expense", 180000, "food", "Đi chợ cuối tuần"},
		{firstMemberID, 7, "expense", 500000, "shopping", "Mua quần áo"},
		// Day 8
		{firstMemberID, 8, "expense", 95000, "transport", "Đặt xe đi làm"},
		// Day 9
		{secondMemberID, 9, "expense", 320000, "utilities", "Cước internet & di động"},
		// Day 10
		{firstMemberID, 10, "income", 2500000, "investment", "Lãi đầu tư định kỳ"},
		{secondMemberID, 10, "expense", 240000, "food", "Ăn tối cùng gia đình"},
		// Day 11
		{firstMemberID, 11, "expense", 160000, "food", "Đồ ăn trưa & nước ép"},
		// Day 12
		{secondMemberID, 12, "expense", 600000, "shopping", "Mua sách & phụ kiện"},
		// Day 13
		{firstMemberID, 13, "expense", 380000, "entertainment", "Đi chơi & boardgame"},
		// Day 14
		{secondMemberID, 14, "expense", 210000, "other_expense", "Chi phí phát sinh khác"},
		// Day 15
		{firstMemberID, 15, "expense", 175000, "food", "Ăn trưa & cà phê"},
		{secondMemberID, 15, "income", 1500000, "other_income", "Thu nhập thêm"},
	}

	models := make([]dbmodel.FinanceTransaction, 0, len(seeds))
	for _, s := range seeds {
		models = append(models, *factory.NewFinanceTransactionFactory().
			WithMemberID(s.memberID).
			WithType(s.txType).
			WithAmount(s.amount).
			WithCategory(s.category).
			WithTransactionDate(dateForDay(s.day)).
			WithNote(s.note).
			Build())
	}

	if err := db.GetDB().Session(&gorm.Session{SkipHooks: true}).Create(&models).Error; err != nil {
		panic(fmt.Sprintf("Failed to create finance transaction seed data: %v", err))
	}

	fmt.Printf("Seeded %d finance transactions across 15 days in %d-%02d successfully.\n", len(models), year, month)
	return models
}
