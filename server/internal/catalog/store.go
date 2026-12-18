// Package catalog хранит то, что Гость видит до записи: профиль Владельца и Каталог Типов встреч.
package catalog

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
)

// ErrEmptyOwnerName означает, что у Владельца не задано имя.
var ErrEmptyOwnerName = errors.New("у владельца должно быть имя")

// Owner — профиль Владельца, к которому записываются Гости.
type Owner struct {
	Name string
	// Bio — короткое описание; пустая строка значит, что описания нет.
	Bio string
}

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

// Store — хранилище профиля Владельца и Каталога в памяти процесса.
type Store struct {
	mu           sync.RWMutex
	owner        Owner
	meetingTypes []MeetingType
}

// NewStore создаёт хранилище и проверяет данные: имя Владельца, формат и уникальность Слагов.
func NewStore(owner Owner, meetingTypes []MeetingType) (*Store, error) {
	if strings.TrimSpace(owner.Name) == "" {
		return nil, ErrEmptyOwnerName
	}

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

	return &Store{owner: owner, meetingTypes: slices.Clone(meetingTypes)}, nil
}

// Owner возвращает профиль Владельца.
func (s *Store) Owner() Owner {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return s.owner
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
