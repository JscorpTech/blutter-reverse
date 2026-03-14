package storage

import (
	"encoding/json"
	"fmt"
	"os"
	"sync"
)

const storageFile = "bot_storage.json"

// PendingWithdrawal — yechib olish so'rovi
type PendingWithdrawal struct {
	UserID   int64  `json:"user_id"`
	Amount   int64  `json:"amount"`
	CardNum  string `json:"card_num"`
	UserName string `json:"user_name"` // "@username" yoki "Ism Familiya"
}

type data struct {
	Balances    map[int64]int64               `json:"balances"`
	Withdrawals map[int64]*PendingWithdrawal  `json:"withdrawals"`
}

// Storage — foydalanuvchi balanslari va yechish so'rovlari
type Storage struct {
	mu sync.Mutex
	d  data
}

// Load — fayldan yuklash
func Load() *Storage {
	s := &Storage{d: data{
		Balances:    make(map[int64]int64),
		Withdrawals: make(map[int64]*PendingWithdrawal),
	}}
	raw, err := os.ReadFile(storageFile)
	if err == nil {
		_ = json.Unmarshal(raw, &s.d)
	}
	if s.d.Balances == nil {
		s.d.Balances = make(map[int64]int64)
	}
	if s.d.Withdrawals == nil {
		s.d.Withdrawals = make(map[int64]*PendingWithdrawal)
	}
	return s
}

// GetBalance — foydalanuvchi balansi
func (s *Storage) GetBalance(userID int64) int64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.d.Balances[userID]
}

// AddBalance — ovoz uchun mukofot qo'shish
func (s *Storage) AddBalance(userID, amount int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.d.Balances[userID] += amount
	return s.save()
}

// DeductBalance — yechib olishda balansdan ayirish
func (s *Storage) DeductBalance(userID, amount int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.d.Balances[userID] < amount {
		return fmt.Errorf("balans yetarli emas")
	}
	s.d.Balances[userID] -= amount
	return s.save()
}

// AddWithdrawal — yechish so'rovini saqlash
func (s *Storage) AddWithdrawal(w *PendingWithdrawal) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.d.Withdrawals[w.UserID] = w
	return s.save()
}

// GetWithdrawal — yechish so'rovini olish
func (s *Storage) GetWithdrawal(userID int64) (*PendingWithdrawal, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	w, ok := s.d.Withdrawals[userID]
	return w, ok
}

// RemoveWithdrawal — yechish so'rovini o'chirish
func (s *Storage) RemoveWithdrawal(userID int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.d.Withdrawals, userID)
	return s.save()
}

// HasPendingWithdrawal — foydalanuvchida kutilayotgan so'rov bormi
func (s *Storage) HasPendingWithdrawal(userID int64) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, ok := s.d.Withdrawals[userID]
	return ok
}

func (s *Storage) save() error {
	raw, err := json.MarshalIndent(s.d, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(storageFile, raw, 0o644)
}
