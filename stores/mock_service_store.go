package stores

import (
	"slices"
)

type MockServiceStore struct {
	services []Service
}

func NewMockServiceStore() *MockServiceStore {
	return &MockServiceStore{}
}

func (s *MockServiceStore) AddService(name string) error {
	s.services = append(s.services, Service{name})
	return nil
}

func (s *MockServiceStore) DropService(name string) error {
	for i, service := range s.services {
		if service.Name == name {
			s.services = slices.Delete(s.services, i, i+1)
		}
	}
	return nil
}

func (s *MockServiceStore) GetServices() []Service {
	return s.services
}
