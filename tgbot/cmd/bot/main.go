package main

import (
"log"
"os"
"time"

tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"

"openbudget_bot/internal/bot"
"openbudget_bot/internal/config"
"openbudget_bot/internal/storage"
)

func main() {
token := os.Getenv("TELEGRAM_BOT_TOKEN")
if token == "" {
log.Fatal("TELEGRAM_BOT_TOKEN o'rnatilmagan\nMisol: export TELEGRAM_BOT_TOKEN=your_token")
}

cfg := config.Load()
store := storage.Load()
redisURL := os.Getenv("REDIS_URL")

if cfg.IsReady() {
ini, bid := cfg.Get()
log.Printf("Sozlamalar: initiative=%s board=%s reward=%d", ini, bid, cfg.GetReward())
} else {
log.Println("⚠️  Sozlamalar yo'q — /admin orqali kiriting")
}

api, err := tgbotapi.NewBotAPI(token)
if err != nil {
log.Fatalf("Bot yaratishda xato: %v", err)
}
log.Printf("✅ Bot: @%s", api.Self.UserName)

b := bot.New(api, cfg, store, redisURL)

// Panic va network xatoliklaridan avtomatik tiklanish
for {
func() {
defer func() {
if r := recover(); r != nil {
log.Printf("🔴 PANIC ushlandi: %v — 5 soniyadan keyin qayta ishga tushadi", r)
}
}()
b.Run()
}()
log.Println("⚠️  Bot to'xtadi — 5 soniyadan keyin qayta urinish...")
time.Sleep(5 * time.Second)
}
}
