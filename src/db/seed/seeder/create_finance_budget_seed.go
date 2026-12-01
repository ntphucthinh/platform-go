package seeder

import (
	"fmt"
	"time"

	"gorm.io/gorm"

	"platform-go/internal/infrastructure/dbmodel"
	"platform-go/internal/infrastructure/repository"
	"platform-go/tests/factory"
)

// CreateFinanceBudgets creates initial finance budget seed data (one budget for the current month).
func CreateFinanceBudgets(db repository.DBInterface, members []dbmodel.FinanceMember) []dbmodel.FinanceBudget {
	if len(members) == 0 {
		fmt.Println("No finance members provided. Skipping finance budget seed.")
		return nil
	}

	var count int64
	if err := db.GetDB().Model(&dbmodel.FinanceBudget{}).Count(&count).Error; err == nil && count > 0 {
		fmt.Println("Finance budget data already exists. Skipping finance budget seed.")
		var existing []dbmodel.FinanceBudget
		db.GetDB().Find(&existing)
		return existing
	}

	now := time.Now()
	currentMonth := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.Local)

	models := []dbmodel.FinanceBudget{
		*factory.NewFinanceBudgetFactory().
			WithMemberID(members[0].ID).
			WithBudgetMonth(currentMonth).
			WithMonthlyLimit(15000000).
			WithNote("Ngân sách chi tiêu tháng hiện tại").
			Build(),
	}

	if err := db.GetDB().Session(&gorm.Session{SkipHooks: true}).Create(&models).Error; err != nil {
		panic(fmt.Sprintf("Failed to create finance budget seed data: %v", err))
	}

	fmt.Printf("Seeded %d finance budget for %s successfully.\n", len(models), currentMonth.Format("2006-01"))
	return models
}
