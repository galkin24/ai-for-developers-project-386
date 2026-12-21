package booking

import (
	"context"
	"time"

	calendarv1 "github.com/galkin24/ai-for-developers-project-386/server/gen/calendar/v1"
	"github.com/galkin24/ai-for-developers-project-386/server/internal/apierr"
	"github.com/galkin24/ai-for-developers-project-386/server/internal/catalog"
)

// Service отдаёт Бронирование по gRPC: находит Тип встречи в Каталоге и передаёт его в Store.
type Service struct {
	calendarv1.UnimplementedBookingServiceServer

	catalog *catalog.Store
	store   *Store
}

func NewService(catalogStore *catalog.Store, store *Store) *Service {
	return &Service{catalog: catalogStore, store: store}
}

func (s *Service) GetCalendar(
	_ context.Context, req *calendarv1.GetCalendarRequest,
) (*calendarv1.GetCalendarResponse, error) {
	mt, ok := s.catalog.MeetingTypeBySlug(req.GetSlug())
	if !ok {
		return nil, apierr.NotFound("Тип встречи не найден")
	}
	return &calendarv1.GetCalendarResponse{Calendar: calendarToProto(s.store.Calendar(mt))}, nil
}

func calendarToProto(cal Calendar) *calendarv1.Calendar {
	days := make([]*calendarv1.CalendarDay, 0, len(cal.Days))
	for _, day := range cal.Days {
		slots := make([]*calendarv1.Slot, 0, len(day.Slots))
		for _, slot := range day.Slots {
			slots = append(slots, &calendarv1.Slot{
				Start:     formatMoment(slot.Start),
				End:       formatMoment(slot.End),
				Available: slot.Available,
			})
		}
		days = append(days, &calendarv1.CalendarDay{Date: day.Date, Slots: slots})
	}
	return &calendarv1.Calendar{TimeZone: TimeZone, Days: days}
}

// formatMoment — момент в RFC 3339 со смещением Москвы: 2026-12-21T10:00:00+03:00.
func formatMoment(t time.Time) string {
	return t.In(Moscow).Format(time.RFC3339)
}
