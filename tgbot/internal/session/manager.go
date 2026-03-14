package session

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
)

const sessionTTL = 30 * time.Minute

// Manager — barcha foydalanuvchilar sessiyalarini boshqaradi
type Manager struct {
	mu       sync.RWMutex
	sessions map[int64]*Session
	rdb      *redis.Client // nil bo'lsa — faqat xotirada
}

// NewManager — Redis URL bilan manager yaratish
// redisURL bo'sh bo'lsa memory-only ishlaydi
func NewManager(redisURL string) *Manager {
	m := &Manager{sessions: make(map[int64]*Session)}
	if redisURL == "" {
		log.Println("⚠️  REDIS_URL yo'q — sessiyalar faqat xotirada saqlanadi")
		return m
	}
	opt, err := redis.ParseURL(redisURL)
	if err != nil {
		log.Printf("⚠️  Redis URL xato: %v — memory-only", err)
		return m
	}
	m.rdb = redis.NewClient(opt)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := m.rdb.Ping(ctx).Err(); err != nil {
		log.Printf("⚠️  Redis ulanmadi: %v — memory-only", err)
		m.rdb = nil
	} else {
		log.Println("✅ Redis ulandi")
	}
	return m
}

// Get — foydalanuvchi sessiyasini olish (yo'q bo'lsa Redis/xotiradan yaratish)
func (m *Manager) Get(chatID int64) *Session {
	m.mu.Lock()
	defer m.mu.Unlock()

	if s, ok := m.sessions[chatID]; ok {
		return s
	}

	// Redis'dan yuklashga harakat
	s := m.loadFromRedis(chatID)
	m.sessions[chatID] = s
	return s
}

// Save — sessiyani Redis'ga saqlash (chaqiruvchi s.Mu ni ushlab turishi mumkin)
func (m *Manager) Save(chatID int64) {
	if m.rdb == nil {
		return
	}
	m.mu.RLock()
	s, ok := m.sessions[chatID]
	m.mu.RUnlock()
	if !ok {
		return
	}

	// s.Mu ni lock qilmaymiz — chaqiruvchi handler allaqachon ushlab turgan bo'lishi mumkin
	// s.Data value type (struct) — nusxa olish xavfsiz
	data := s.Data

	b, err := json.Marshal(data)
	if err != nil {
		log.Printf("session marshal err: %v", err)
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	key := fmt.Sprintf("session:%d", chatID)
	if err := m.rdb.Set(ctx, key, b, sessionTTL).Err(); err != nil {
		log.Printf("redis set err: %v", err)
	}
}

// Delete — sessiyani xotira va Redis'dan o'chirish (reset)
func (m *Manager) Delete(chatID int64) {
	m.mu.Lock()
	delete(m.sessions, chatID)
	m.mu.Unlock()

	if m.rdb == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	m.rdb.Del(ctx, fmt.Sprintf("session:%d", chatID))
}

// ── ichki ─────────────────────────────────────────────────

func (m *Manager) loadFromRedis(chatID int64) *Session {
	s := New()
	if m.rdb == nil {
		return s
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	key := fmt.Sprintf("session:%d", chatID)
	val, err := m.rdb.Get(ctx, key).Bytes()
	if err != nil {
		return s // yangi sessiya
	}
	var d Data
	if err := json.Unmarshal(val, &d); err == nil {
		s.Data = d
	}
	return s
}

