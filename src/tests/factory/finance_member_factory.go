package factory

import (
	"gorm.io/gorm"

	"platform-go/internal/infrastructure/dbmodel"
)

// FinanceMemberFactory generates FinanceMember dbmodel instances for seeders and tests.
type FinanceMemberFactory struct {
	name string
}

func NewFinanceMemberFactory() *FinanceMemberFactory {
	return &FinanceMemberFactory{
		name: "Hảo",
	}
}

func (f *FinanceMemberFactory) WithName(name string) *FinanceMemberFactory {
	f.name = name
	return f
}

func (f *FinanceMemberFactory) Build() *dbmodel.FinanceMember {
	return &dbmodel.FinanceMember{
		Name: f.name,
	}
}

func (f *FinanceMemberFactory) Insert(db *gorm.DB) (*dbmodel.FinanceMember, error) {
	member := f.Build()
	if err := db.Create(member).Error; err != nil {
		return nil, err
	}
	return member, nil
}

func (f *FinanceMemberFactory) MustInsert(db *gorm.DB) *dbmodel.FinanceMember {
	member, err := f.Insert(db)
	if err != nil {
		panic(err)
	}
	return member
}
