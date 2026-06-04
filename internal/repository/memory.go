package repository

import (
	"strings"
	"sync"
	"workspace/internal/models"
)

type Storage struct {
	mu         sync.RWMutex
	Coworkings []models.Coworking
}

func NewStorage() *Storage {
	s := &Storage{}
	// Данные точно из макета Figma
	s.Coworkings = []models.Coworking{
		{
			ID: "1", Name: "Space Hub", Address: "ул. Ленина, 12 • 200 м", Price: 1000, Rating: 4.9,
			ImageURL: "https://images.unsplash.com/photo-1527192491265-7e15c55b1ed2?w=500",
		},
		{
			ID: "2", Name: "Tech Point", Address: "пр. Мира, 45 • 1.2 км", Price: 1200, Rating: 4.8,
			ImageURL: "https://images.unsplash.com/photo-1497366216548-37526070297c?w=500",
		},
		{
			ID: "3", Name: "Loft Work", Address: "ул. Садовая, 8 • 2.5 км", Price: 800, Rating: 4.5,
			ImageURL: "https://images.unsplash.com/photo-1582653291997-079a1c04e5d1?w=500",
		},
	}
	return s
}

func (s *Storage) GetCoworkings(search string) []models.Coworking {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if search == "" {
		return s.Coworkings
	}

	var result []models.Coworking
	for _, c := range s.Coworkings {
		if strings.Contains(strings.ToLower(c.Name), strings.ToLower(search)) {
			result = append(result, c)
		}
	}
	return result
}
