package collection

import "sort"

type Set struct {
	values map[string]struct{}
}

func NewSet() *Set {
	return &Set{values: map[string]struct{}{}}
}

func (s *Set) AddStr(values ...string) {
	for _, value := range values {
		s.values[value] = struct{}{}
	}
}

func (s *Set) Contains(value string) bool {
	_, ok := s.values[value]
	return ok
}

func (s *Set) Count() int {
	return len(s.values)
}

func (s *Set) KeysStr() []string {
	keys := make([]string, 0, len(s.values))
	for key := range s.values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}
