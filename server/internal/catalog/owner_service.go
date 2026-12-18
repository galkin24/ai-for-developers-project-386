package catalog

import (
	"context"

	calendarv1 "github.com/galkin24/ai-for-developers-project-386/server/gen/calendar/v1"
)

// OwnerService отдаёт профиль Владельца по gRPC.
type OwnerService struct {
	calendarv1.UnimplementedOwnerServiceServer

	store *Store
}

func NewOwnerService(store *Store) *OwnerService {
	return &OwnerService{store: store}
}

func (s *OwnerService) GetOwner(context.Context, *calendarv1.GetOwnerRequest) (*calendarv1.GetOwnerResponse, error) {
	owner := s.store.Owner()

	resp := &calendarv1.Owner{Name: owner.Name}
	if owner.Bio != "" {
		resp.Bio = &owner.Bio
	}
	return &calendarv1.GetOwnerResponse{Owner: resp}, nil
}
