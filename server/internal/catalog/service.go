package catalog

import (
	"context"

	calendarv1 "github.com/galkin24/ai-for-developers-project-386/server/gen/calendar/v1"
)

// Service отдаёт Каталог Типов встреч по gRPC.
type Service struct {
	calendarv1.UnimplementedCatalogServiceServer

	store *Store
}

func NewService(store *Store) *Service {
	return &Service{store: store}
}

func (s *Service) ListMeetingTypes(
	context.Context, *calendarv1.ListMeetingTypesRequest,
) (*calendarv1.ListMeetingTypesResponse, error) {
	meetingTypes := s.store.MeetingTypes()

	resp := &calendarv1.ListMeetingTypesResponse{
		MeetingTypes: make([]*calendarv1.MeetingType, 0, len(meetingTypes)),
	}
	for _, mt := range meetingTypes {
		resp.MeetingTypes = append(resp.MeetingTypes, &calendarv1.MeetingType{
			Id:              mt.ID,
			Slug:            mt.Slug,
			Name:            mt.Name,
			Description:     mt.Description,
			DurationMinutes: mt.DurationMinutes,
		})
	}
	return resp, nil
}
