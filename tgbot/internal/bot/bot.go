package bot

import (
"bytes"
"image"
_ "image/jpeg"
"image/png"
"log"

tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"

"openbudget_bot/internal/config"
"openbudget_bot/internal/session"
"openbudget_bot/internal/storage"
)

// Bot — Telegram bot asosiy strukturasi
type Bot struct {
api      *tgbotapi.BotAPI
sessions *session.Manager
cfg      *config.Config
store    *storage.Storage
}

func New(api *tgbotapi.BotAPI, cfg *config.Config, store *storage.Storage, redisURL string) *Bot {
return &Bot{
api:      api,
sessions: session.NewManager(redisURL),
cfg:      cfg,
store:    store,
}
}

// Run — yangilanishlarni tinglash
func (b *Bot) Run() {
u := tgbotapi.NewUpdate(0)
u.Timeout = 60
updates := b.api.GetUpdatesChan(u)

log.Println("Bot xabarlarni kutmoqda...")
for update := range updates {
switch {
case update.Message != nil:
msg := update.Message
safeGo(func() { b.handleMessage(msg) })
case update.CallbackQuery != nil:
q := update.CallbackQuery
safeGo(func() { b.handleCallback(q) })
}
}
}

// safeGo — goroutinada panic bo'lsa log yozib davom etadi
func safeGo(fn func()) {
go func() {
defer func() {
if r := recover(); r != nil {
log.Printf("🔴 goroutine panic: %v", r)
}
}()
fn()
}()
}

// send — HTML xabar
func (b *Bot) send(chatID int64, text string) {
msg := tgbotapi.NewMessage(chatID, text)
msg.ParseMode = tgbotapi.ModeHTML
if _, err := b.api.Send(msg); err != nil {
log.Printf("send error (chat=%d): %v", chatID, err)
}
}

// sendRK — HTML xabar + ReplyKeyboard
func (b *Bot) sendRK(chatID int64, text string, kb tgbotapi.ReplyKeyboardMarkup) {
msg := tgbotapi.NewMessage(chatID, text)
msg.ParseMode = tgbotapi.ModeHTML
msg.ReplyMarkup = kb
if _, err := b.api.Send(msg); err != nil {
log.Printf("sendRK error (chat=%d): %v", chatID, err)
}
}

// sendIK — HTML xabar + InlineKeyboard
func (b *Bot) sendIK(chatID int64, text string, kb tgbotapi.InlineKeyboardMarkup) {
msg := tgbotapi.NewMessage(chatID, text)
msg.ParseMode = tgbotapi.ModeHTML
msg.ReplyMarkup = kb
if _, err := b.api.Send(msg); err != nil {
log.Printf("sendIK error (chat=%d): %v", chatID, err)
}
}

// editIK — inline klaviaturani yangilash (admin tugmalarini o'chirganda)
func (b *Bot) editIK(chatID int64, messageID int, text string) {
edit := tgbotapi.NewEditMessageText(chatID, messageID, text)
edit.ParseMode = tgbotapi.ModeHTML
if _, err := b.api.Send(edit); err != nil {
log.Printf("editIK error: %v", err)
}
}

// sendPhoto — rasmni qayta encode qilib toza PNG sifatida yuboradi
func (b *Bot) sendPhoto(chatID int64, imgBytes []byte, caption string, kb tgbotapi.ReplyKeyboardMarkup) error {
// JPEG/PNG ni decode qilib toza PNG sifatida qayta encode qilish
if clean, err := reencodeAsPNG(imgBytes); err == nil {
imgBytes = clean
}

photo := tgbotapi.NewPhoto(chatID, tgbotapi.FileBytes{
Name:  "captcha.png",
Bytes: imgBytes,
})
photo.Caption = caption
photo.ParseMode = tgbotapi.ModeHTML
photo.ReplyMarkup = kb
if _, err := b.api.Send(photo); err == nil {
return nil
}
// Hali ham ketmasa — document sifatida yubor
log.Printf("sendPhoto: photo ketmadi, document sifatida yuborilmoqda (chat=%d)", chatID)
doc := tgbotapi.NewDocument(chatID, tgbotapi.FileBytes{
Name:  "captcha.png",
Bytes: imgBytes,
})
doc.Caption = caption
doc.ParseMode = tgbotapi.ModeHTML
doc.ReplyMarkup = kb
_, err := b.api.Send(doc)
return err
}

// reencodeAsPNG — istalgan rasm formatini toza PNG ga aylantiradi
func reencodeAsPNG(data []byte) ([]byte, error) {
img, _, err := image.Decode(bytes.NewReader(data))
if err != nil {
return nil, err
}
var buf bytes.Buffer
if err := png.Encode(&buf, img); err != nil {
return nil, err
}
return buf.Bytes(), nil
}
