package catalog

import (
	"context"

	calendarv1 "github.com/galkin24/ai-for-developers-project-386/server/gen/calendar/v1"
	"github.com/galkin24/ai-for-developers-project-386/server/internal/apierr"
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
		resp.MeetingTypes = append(resp.MeetingTypes, toProto(mt))
	}
	return resp, nil
}

func (s *Service) GetMeetingType(
	_ context.Context, req *calendarv1.GetMeetingTypeRequest,
) (*calendarv1.GetMeetingTypeResponse, error) {
	mt, ok := s.store.MeetingTypeBySlug(req.GetSlug())
	if !ok {
		return nil, apierr.NotFound("Тип встречи не найден")
	}
	return &calendarv1.GetMeetingTypeResponse{MeetingType: toProto(mt)}, nil
}

func toProto(mt MeetingType) *calendarv1.MeetingType {
	return &calendarv1.MeetingType{
		Id:              mt.ID,
		Slug:            mt.Slug,
		Name:            mt.Name,
		Description:     mt.Description,
		DurationMinutes: mt.DurationMinutes,
	}
}
