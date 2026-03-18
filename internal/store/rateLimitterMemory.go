package store

import (
	"errors"
	"net/netip"
	"sync"

	"github.com/shreeram-hegde/go-url-shortener/internal/model"
)

type rateLimitterMemory struct {
	mu   sync.RWMutex
	data map[netip.Addr]model.User
}

var ErrUserNotFound = errors.New("user not found")

func newRateLimitterMemory() *rateLimitterMemory {
	return &rateLimitterMemory{
		data: make(map[netip.Addr]model.User),
	}
}

func (m *rateLimitterMemory) GetUser(ip netip.Addr) (*model.User, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	User, ok := m.data[ip]

	if !ok {
		return &model.User{}, ErrUserNotFound
	}

	return &User, nil

}

func (m *rateLimitterMemory) SaveUser(user *model.User) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.data[user.IP] = *user
	return nil
}
