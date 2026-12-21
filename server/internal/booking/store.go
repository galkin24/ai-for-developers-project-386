// Package booking — модуль Бронирование: Записи в памяти, Календарь Типа встречи
// и (дальше) создание Записи и Предстоящие встречи. «Сейчас» берёт только из часов.
package booking

import (
	"sync"
	"time"

	"github.com/galkin24/ai-for-developers-project-386/server/internal/catalog"
	"github.com/galkin24/ai-for-developers-project-386/server/internal/clock"
)

// Booking — Запись: интервал [Start, End), который Гость занял по Типу встречи.
type Booking struct {
	ID string
	// MeetingType — снимок Типа встречи на момент Записи.
	MeetingType catalog.MeetingType
	Start       time.Time
	End         time.Time
	Guest       Guest
	CreatedAt   time.Time
}

// Guest — данные Гостя в Записи.
type Guest struct {
	Name    string
	Email   string
	Comment string
}

// Store — Бронирование. Все Записи лежат в памяти процесса под одной блокировкой mu:
// и чтение Календаря, и создание Записи (проверка свободного Слота и вставка) идут под ней.
type Store struct {
	clock clock.Clock

	mu       sync.Mutex
	bookings []Booking
}

// NewStore создаёт пустое Бронирование: начальных Записей нет.
func NewStore(clk clock.Clock) *Store {
	return &Store{clock: clk}
}

// Calendar строит Календарь Типа встречи на текущий момент часов.
// Слот занят (Available = false), если пересекается с любой Записью, в том числе другого Типа встречи.
func (s *Store) Calendar(mt catalog.MeetingType) Calendar {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.calendarLocked(mt)
}

// calendarLocked строит Календарь; вызывающий держит s.mu.
func (s *Store) calendarLocked(mt catalog.MeetingType) Calendar {
	return buildCalendar(s.clock.Now(), time.Duration(mt.DurationMinutes)*time.Minute, s.bookings)
}
