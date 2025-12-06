package services

import (
	"go-microservice/models"
	"sync"
)

type UserService struct {
	users  map[int]models.User
	nextID int
	mu     sync.RWMutex
}

// Конструктор
func NewUserService() *UserService {
	return &UserService{
		users:  make(map[int]models.User),
		nextID: 1,
	}
}

// Создание пользователя
func (s *UserService) Create(user models.User) models.User {
	s.mu.Lock()
	defer s.mu.Unlock() // Lock/Unlock обеспечивают, что в один момент времени только один поток может писать

	user.ID = s.nextID
	s.nextID++
	s.users[user.ID] = user
	return user
}

// Получение всех пользователей
func (s *UserService) GetAll() []models.User {
	s.mu.RLock()
	defer s.mu.RUnlock() // RLock позволяет множеству потоков читать одновременно

	result := make([]models.User, 0, len(s.users))
	for _, user := range s.users {
		result = append(result, user)
	}
	return result
}

// GetByID, Update, Delete
func (s *UserService) GetByID(id int) (models.User, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	user, exists := s.users[id]
	return user, exists
}

// Обновление данных пользователя
func (s *UserService) Update(id int, user models.User) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.users[id]; !exists {
		return false
	}
	user.ID = id
	s.users[id] = user
	return true
}

// Удаление пользователя
func (s *UserService) Delete(id int) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.users[id]; !exists {
		return false
	}
	delete(s.users, id)
	return true
}
