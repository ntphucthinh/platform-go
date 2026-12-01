package usecase

import (
	"context"

	api "platform-go/generated/api"
	selectionqueryservice "platform-go/internal/usecases/selections/queryservice"
)

type FetchSelectionFinanceMembersUseCase struct {
	queryService selectionqueryservice.SelectionQueryService
}

func NewFetchSelectionFinanceMembersUseCase(queryService selectionqueryservice.SelectionQueryService) *FetchSelectionFinanceMembersUseCase {
	return &FetchSelectionFinanceMembersUseCase{
		queryService: queryService,
	}
}

func (uc *FetchSelectionFinanceMembersUseCase) Execute(ctx context.Context) (*api.SelectionFinanceMemberResponse, error) {
	items, err := uc.queryService.FetchFinanceMembers(ctx)
	if err != nil {
		return nil, err
	}

	data := make([]api.SelectionFinanceMemberResponseDataInner, len(items))
	for i, item := range items {
		data[i] = api.SelectionFinanceMemberResponseDataInner{
			Id:   item.ID,
			Name: item.Name,
		}
	}

	return &api.SelectionFinanceMemberResponse{
		Data: data,
	}, nil
}
