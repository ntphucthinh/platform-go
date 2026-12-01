package seeder

import (
	"fmt"

	"gorm.io/gorm"

	"platform-go/internal/infrastructure/dbmodel"
	"platform-go/internal/infrastructure/repository"
	"platform-go/tests/factory"
)

// CreateFinanceMembers creates initial finance member master data ("Hảo" and "Thịnh").
func CreateFinanceMembers(db repository.DBInterface) []dbmodel.FinanceMember {
	memberNames := []string{
		"Hảo",
		"Thịnh",
	}

	var existingMembers []dbmodel.FinanceMember
	if err := db.GetDB().Find(&existingMembers).Error; err != nil {
		fmt.Printf("Failed to query existing finance members: %v\n", err)
		return nil
	}

	existingMap := make(map[string]bool, len(existingMembers))
	for _, m := range existingMembers {
		existingMap[m.Name] = true
	}

	var models []dbmodel.FinanceMember
	for _, name := range memberNames {
		if existingMap[name] {
			continue
		}
		models = append(models, *factory.NewFinanceMemberFactory().
			WithName(name).
			Build())
	}

	if len(models) == 0 {
		fmt.Printf("All %d finance member master data records already exist. Skipping seed.\n", len(memberNames))
		return existingMembers
	}

	if err := db.GetDB().Session(&gorm.Session{SkipHooks: true}).Create(&models).Error; err != nil {
		fmt.Printf("Failed to create finance member seed data: %v\n", err)
		return existingMembers
	}

	fmt.Printf("Seeded %d finance members successfully.\n", len(models))

	var allMembers []dbmodel.FinanceMember
	if err := db.GetDB().Find(&allMembers).Error; err != nil {
		return models
	}
	return allMembers
}
