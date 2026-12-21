// Package catalog хранит Каталог Типов встреч Владельца.
package catalog

import (
	"cmp"
	"fmt"
	"slices"
	"sync"
)

// MeetingType — Тип встречи, которую предлагает Владелец.
type MeetingType struct {
	// ID — внутренний идентификатор (UUID); на него ссылаются Записи.
	ID string
	// Slug — публичное читаемое имя для ссылки /book/{slug}.
	Slug            string
	Name            string
	Description     string
	DurationMinutes int32
}

// Store — хранилище Каталога в памяти процесса.
type Store struct {
	mu           sync.RWMutex
	meetingTypes []MeetingType
}

// NewStore создаёт хранилище и проверяет Слаги: формат и уникальность.
func NewStore(meetingTypes []MeetingType) (*Store, error) {
	seen := make(map[string]struct{}, len(meetingTypes))
	for _, mt := range meetingTypes {
		if err := ValidateSlug(mt.Slug); err != nil {
			return nil, fmt.Errorf("тип встречи %q: %w", mt.Name, err)
		}
		if _, dup := seen[mt.Slug]; dup {
			return nil, fmt.Errorf("тип встречи %q (%s): %w", mt.Name, mt.Slug, ErrDuplicateSlug)
		}
		seen[mt.Slug] = struct{}{}
	}

	return &Store{meetingTypes: slices.Clone(meetingTypes)}, nil
}

// MeetingTypes возвращает Каталог по длительности по возрастанию, при равной длительности — по названию.
func (s *Store) MeetingTypes() []MeetingType {
	s.mu.RLock()
	result := slices.Clone(s.meetingTypes)
	s.mu.RUnlock()

	slices.SortStableFunc(result, func(a, b MeetingType) int {
		return cmp.Or(cmp.Compare(a.DurationMinutes, b.DurationMinutes), cmp.Compare(a.Name, b.Name))
	})
	return result
}

// Add добавляет Тип встречи. Слаг занят другим Типом встречи — ErrDuplicateSlug.
// Проверка и вставка идут под одной блокировкой: одновременные запросы не займут один Слаг дважды.
func (s *Store) Add(mt MeetingType) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	for _, existing := range s.meetingTypes {
		if existing.Slug == mt.Slug {
			return ErrDuplicateSlug
		}
	}
	s.meetingTypes = append(s.meetingTypes, mt)
	return nil
}

// MeetingTypeBySlug ищет Тип встречи по Слагу; ok = false, если такого Слага нет.
func (s *Store) MeetingTypeBySlug(slug string) (mt MeetingType, ok bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	for _, candidate := range s.meetingTypes {
		if candidate.Slug == slug {
			return candidate, true
		}
	}
	return MeetingType{}, false
}

// MeetingTypeByID ищет Тип встречи по UUID; ok = false, если такого нет.
func (s *Store) MeetingTypeByID(id string) (mt MeetingType, ok bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	for _, candidate := range s.meetingTypes {
		if candidate.ID == id {
			return candidate, true
		}
	}
	return MeetingType{}, false
}
