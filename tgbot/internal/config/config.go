package config

import (
"encoding/json"
"os"
"sync"
)

const (
AdminID    = int64(1769851684)
configFile = "bot_config.json"
)

// Config — admin tomonidan o'rnatiladigan sozlamalar
type Config struct {
mu           sync.RWMutex
InitiativeID string `json:"initiative_id"`
BoardID      string `json:"board_id"`
RewardPerVote int64 `json:"reward_per_vote"` // so'mda
}

// Load — fayldan yuklash
func Load() *Config {
c := &Config{}
data, err := os.ReadFile(configFile)
if err == nil {
_ = json.Unmarshal(data, c)
}
return c
}

// IsReady — ovoz berish sozlamalari to'liqmi
func (c *Config) IsReady() bool {
c.mu.RLock()
defer c.mu.RUnlock()
return c.InitiativeID != "" && c.BoardID != ""
}

// Get — asosiy sozlamalarni olish
func (c *Config) Get() (initiativeID, boardID string) {
c.mu.RLock()
defer c.mu.RUnlock()
return c.InitiativeID, c.BoardID
}

// GetReward — bir ovoz uchun mukofot miqdori
func (c *Config) GetReward() int64 {
c.mu.RLock()
defer c.mu.RUnlock()
return c.RewardPerVote
}

func (c *Config) SetInitiativeID(id string) error {
c.mu.Lock()
defer c.mu.Unlock()
c.InitiativeID = id
return c.save()
}

func (c *Config) SetBoardID(id string) error {
c.mu.Lock()
defer c.mu.Unlock()
c.BoardID = id
return c.save()
}

func (c *Config) SetRewardPerVote(amount int64) error {
c.mu.Lock()
defer c.mu.Unlock()
c.RewardPerVote = amount
return c.save()
}

func (c *Config) save() error {
data, err := json.MarshalIndent(c, "", "  ")
if err != nil {
return err
}
return os.WriteFile(configFile, data, 0o644)
}
