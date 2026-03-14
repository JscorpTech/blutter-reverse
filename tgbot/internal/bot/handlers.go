package bot

import (
"fmt"
"log"
"strconv"
"strings"

tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"

"openbudget_bot/internal/config"
"openbudget_bot/internal/openbudget"
"openbudget_bot/internal/session"
"openbudget_bot/internal/storage"
)

// ─── Matn xabarlari ──────────────────────────────────────

func (b *Bot) handleMessage(msg *tgbotapi.Message) {
chatID := msg.Chat.ID
userID := msg.From.ID
text := strings.TrimSpace(msg.Text)

// /admin — faqat adminga
if text == "/admin" {
if userID != config.AdminID {
b.send(chatID, msgAccessDenied())
return
}
b.showAdminMenu(chatID)
return
}

s := b.sessions.Get(chatID)
s.Mu.Lock()
defer s.Mu.Unlock()

// Bekor qilish — istalgan holatda
if text == "❌ Bekor qilish" || text == "/cancel" {
s.Reset()
b.sessions.Delete(chatID)
b.sendRK(chatID, msgCancelled(), kbMain())
return
}

// /start
if text == "/start" {
s.Reset()
b.sessions.Delete(chatID)
b.sendRK(chatID, msgWelcome(b.cfg.IsReady()), kbMain())
return
}

// Asosiy tugmalar
switch text {
case "🗳 Ovoz berish":
if !b.cfg.IsReady() {
b.send(chatID, msgNotConfigured())
return
}
s.Reset()
s.State = session.StateWaitPhone
b.sessions.Save(chatID)
b.sendRK(chatID, msgAskPhone(), kbCancel())
return
case "💰 Balans":
b.handleBalanceView(chatID, userID, s)
return
case "ℹ️ Bot haqida":
b.send(chatID, msgAbout())
return
}

// Admin holatlari
if userID == config.AdminID {
switch s.State {
case session.StateAdminSetInitiative:
b.handleAdminSetInitiative(chatID, s, text)
return
case session.StateAdminSetBoard:
b.handleAdminSetBoard(chatID, s, text)
return
case session.StateAdminSetReward:
b.handleAdminSetReward(chatID, s, text)
return
}
}

// Foydalanuvchi holatlari
switch s.State {
case session.StateIdle:
b.sendRK(chatID, msgWelcome(b.cfg.IsReady()), kbMain())
case session.StateWaitPhone:
b.handlePhone(chatID, s, text)
case session.StateWaitCaptcha:
b.send(chatID, "📤 Tekshirilmoqda...")
safeGo(func() { b.handleCaptchaAnswer(chatID, s, text) })
case session.StateWaitOTP:
b.send(chatID, "📤 Ovoz berilmoqda...")
safeGo(func() { b.handleOTP(chatID, userID, s, text) })
case session.StateWaitWithdrawCard:
b.handleWithdrawCard(chatID, userID, s, text)
}
}

// ─── Inline callback ─────────────────────────────────────

func (b *Bot) handleCallback(q *tgbotapi.CallbackQuery) {
chatID := q.Message.Chat.ID
userID := q.From.ID
data := q.Data

b.api.Send(tgbotapi.NewCallback(q.ID, ""))

switch {
case data == "withdraw":
s := b.sessions.Get(chatID)
s.Mu.Lock()
bal := b.store.GetBalance(userID)
if bal == 0 {
s.Mu.Unlock()
b.send(chatID, msgNoBalance())
return
}
if b.store.HasPendingWithdrawal(userID) {
s.Mu.Unlock()
b.send(chatID, msgAlreadyPending())
return
}
s.PendingWithdrawAmt = bal
s.State = session.StateWaitWithdrawCard
s.Mu.Unlock()
b.sendRK(chatID, msgAskCard(), kbCancel())

case strings.HasPrefix(data, "wd_ok_"):
if userID != config.AdminID {
return
}
targetID, _ := strconv.ParseInt(strings.TrimPrefix(data, "wd_ok_"), 10, 64)
b.handleWithdrawApprove(chatID, q.Message.MessageID, targetID)

case strings.HasPrefix(data, "wd_no_"):
if userID != config.AdminID {
return
}
targetID, _ := strconv.ParseInt(strings.TrimPrefix(data, "wd_no_"), 10, 64)
b.handleWithdrawDecline(chatID, q.Message.MessageID, targetID)

case data == "admin_ini":
if userID != config.AdminID {
return
}
s := b.sessions.Get(chatID)
s.Mu.Lock()
s.State = session.StateAdminSetInitiative
s.Mu.Unlock()
b.sessions.Save(chatID)
b.sendRK(chatID, msgAdminAskInitiative(), kbCancel())

case data == "admin_board":
if userID != config.AdminID {
return
}
s := b.sessions.Get(chatID)
s.Mu.Lock()
s.State = session.StateAdminSetBoard
s.Mu.Unlock()
b.sessions.Save(chatID)
b.sendRK(chatID, msgAdminAskBoard(), kbCancel())

case data == "admin_reward":
if userID != config.AdminID {
return
}
s := b.sessions.Get(chatID)
s.Mu.Lock()
s.State = session.StateAdminSetReward
s.Mu.Unlock()
b.sessions.Save(chatID)
b.sendRK(chatID, msgAdminAskReward(), kbCancel())

case data == "admin_close":
if userID != config.AdminID {
return
}
s := b.sessions.Get(chatID)
s.Mu.Lock()
s.Reset()
s.Mu.Unlock()
b.sessions.Delete(chatID)
b.sendRK(chatID, "✅ Admin panel yopildi.", kbMain())
}
}

// ─── Ovoz berish oqimi ───────────────────────────────────

func (b *Bot) handlePhone(chatID int64, s *session.Session, text string) {
if !isValidPhone(text) {
b.sendRK(chatID, msgWrongPhone(), kbCancel())
return
}
s.Phone = normalizePhone(text)
s.State = session.StateWaitCaptcha
b.sessions.Save(chatID)
b.send(chatID, msgPhoneConfirm(s.Phone))
safeGo(func() { b.fetchAndAskCaptcha(chatID, s) })
}

func (b *Bot) fetchAndAskCaptcha(chatID int64, s *session.Session) {
s.Mu.Lock()
ob := s.OB
s.Mu.Unlock()

initiativeID, _ := b.cfg.Get()
captcha, err := ob.GetCaptcha(initiativeID)
if err != nil {
b.sendRK(chatID, msgCaptchaFailed(err), kbMain())
s.Mu.Lock()
s.Reset()
s.Mu.Unlock()
b.sessions.Delete(chatID)
return
}

s.Mu.Lock()
s.CaptchaKey = captcha.Key
s.State = session.StateWaitCaptcha
s.Mu.Unlock()
b.sessions.Save(chatID)

if len(captcha.ImageBytes) > 0 {
if err := b.sendPhoto(chatID, captcha.ImageBytes, msgCaptchaCaption(), kbCancel()); err != nil {
log.Printf("sendPhoto err: %v", err)
b.sendRK(chatID, msgCaptchaNoImage(), kbCancel())
}
} else {
b.sendRK(chatID, msgCaptchaNoImage(), kbCancel())
}
}

func (b *Bot) handleCaptchaAnswer(chatID int64, s *session.Session, captchaResult string) {
s.Mu.Lock()
phone := s.Phone
captchaKey := s.CaptchaKey
ob := s.OB
s.Mu.Unlock()

initiativeID, boardID := b.cfg.Get()

req := &openbudget.CheckRequest{
CaptchaKey:    captchaKey,
CaptchaResult: mustInt(captchaResult),
PhoneNumber:   openbudget.ToAPIPhone(phone),
BoardID:       parseBoardID(boardID),
InitiativeID:  initiativeID,
}

checkResp, err := ob.Check(req)
if err != nil {
if isCaptchaError(err.Error()) {
b.send(chatID, msgWrongCaptcha())
safeGo(func() { b.fetchAndAskCaptcha(chatID, s) })
} else {
b.sendRK(chatID, msgCheckFailed(err), kbMain())
s.Mu.Lock()
s.Reset()
s.Mu.Unlock()
b.sessions.Delete(chatID)
}
return
}

s.Mu.Lock()
s.OtpKey = checkResp.OtpKey
s.State = session.StateWaitOTP
s.Mu.Unlock()
b.sessions.Save(chatID)

b.sendRK(chatID, msgSMSSent(phone), kbCancel())
}

func (b *Bot) handleOTP(chatID, userID int64, s *session.Session, otpCode string) {
s.Mu.Lock()
ob := s.OB
otpKey := s.OtpKey
phone := s.Phone
s.Mu.Unlock()

initiativeID, boardID := b.cfg.Get()

verifyResp, err := ob.Verify(boardID, initiativeID, phone, otpKey, otpCode)
if err != nil {
b.sendRK(chatID, msgVerifyFailed(err.Error()), kbMain())
s.Mu.Lock()
s.Reset()
s.Mu.Unlock()
b.sessions.Delete(chatID)
return
}

// Server 200 qaytarsa ham xato kodi bo'lishi mumkin
if errMsg := parseServerError(verifyResp.Body); errMsg != "" && !verifyResp.IsSuccess() {
b.sendRK(chatID, msgWrongOTP(errMsg), kbCancel())
// OTP holatini saqlab qolamiz — foydalanuvchi qayta kiritishi uchun
return
}

if !verifyResp.IsSuccess() {
b.sendRK(chatID, msgVerifyFailed("Noma'lum xato. Qayta urinib ko'ring."), kbMain())
s.Mu.Lock()
s.Reset()
s.Mu.Unlock()
b.sessions.Delete(chatID)
return
}

// Muvaffaqiyatli ovoz — mukofot qo'shish
reward := b.cfg.GetReward()
if reward > 0 {
if err := b.store.AddBalance(userID, reward); err != nil {
log.Printf("AddBalance error: %v", err)
}
}

s.Mu.Lock()
s.Reset()
s.Mu.Unlock()
b.sessions.Delete(chatID)

b.sendRK(chatID, msgVoteSuccess(phone, reward), kbMain())
}

// ─── Balans va yechish oqimi ─────────────────────────────

func (b *Bot) handleBalanceView(chatID, userID int64, s *session.Session) {
bal := b.store.GetBalance(userID)
if bal > 0 {
b.sendIK(chatID, msgBalance(bal), kbWithdraw())
} else {
b.send(chatID, msgBalance(bal))
}
}

func (b *Bot) handleWithdrawCard(chatID, userID int64, s *session.Session, text string) {
if !isValidCard(text) {
b.sendRK(chatID, msgWrongCard(), kbCancel())
return
}
cardNum := normalizeCard(text)
amount := s.PendingWithdrawAmt

// Saqlash
userName := fmt.Sprintf("ID:%d", userID)
w := &storage.PendingWithdrawal{
UserID:   userID,
Amount:   amount,
CardNum:  cardNum,
UserName: userName,
}
if err := b.store.AddWithdrawal(w); err != nil {
log.Printf("AddWithdrawal error: %v", err)
}

s.Reset()
b.sessions.Delete(chatID)
b.sendRK(chatID, msgWithdrawPending(amount, cardNum), kbMain())

// Adminga xabar yuborish
adminMsg := msgAdminWithdrawRequest(userName, userID, amount, cardNum)
b.sendIK(config.AdminID, adminMsg, kbAdminWithdraw(userID))
}

func (b *Bot) handleWithdrawApprove(adminChatID int64, messageID int, userID int64) {
w, ok := b.store.GetWithdrawal(userID)
if !ok {
b.editIK(adminChatID, messageID, "⚠️ So'rov topilmadi (allaqachon bajarilgan bo'lishi mumkin).")
return
}

if err := b.store.DeductBalance(userID, w.Amount); err != nil {
b.editIK(adminChatID, messageID, fmt.Sprintf("❌ Xato: %v", err))
return
}
b.store.RemoveWithdrawal(userID)

// Adminga tasdiq
b.editIK(adminChatID, messageID,
msgAdminWithdrawDone(true, w.UserName, w.Amount))

// Foydalanuvchiga xabar
b.sendRK(userID, msgWithdrawApproved(w.Amount), kbMain())
}

func (b *Bot) handleWithdrawDecline(adminChatID int64, messageID int, userID int64) {
w, ok := b.store.GetWithdrawal(userID)
if !ok {
b.editIK(adminChatID, messageID, "⚠️ So'rov topilmadi.")
return
}

b.store.RemoveWithdrawal(userID)

// Adminga tasdiq
b.editIK(adminChatID, messageID,
msgAdminWithdrawDone(false, w.UserName, w.Amount))

// Foydalanuvchiga xabar
b.sendRK(userID, msgWithdrawDeclined(), kbMain())
}

// ─── Admin sozlama handlerlari ───────────────────────────

func (b *Bot) showAdminMenu(chatID int64) {
ini, bid := b.cfg.Get()
reward := b.cfg.GetReward()
b.sendIK(chatID, msgAdminMenu(ini, bid, reward), kbAdminMenu())
}

func (b *Bot) handleAdminSetInitiative(chatID int64, s *session.Session, text string) {
if !isUUID(text) {
b.sendRK(chatID, msgAdminWrongUUID(), kbCancel())
return
}
_ = b.cfg.SetInitiativeID(text)
s.Reset()
b.sessions.Delete(chatID)
b.send(chatID, msgAdminSaved("Initiative ID", text))
b.showAdminMenu(chatID)
}

func (b *Bot) handleAdminSetBoard(chatID int64, s *session.Session, text string) {
_ = b.cfg.SetBoardID(text)
s.Reset()
b.sessions.Delete(chatID)
b.send(chatID, msgAdminSaved("Board ID", text))
b.showAdminMenu(chatID)
}

func (b *Bot) handleAdminSetReward(chatID int64, s *session.Session, text string) {
n, err := strconv.ParseInt(strings.TrimSpace(text), 10, 64)
if err != nil || n < 0 {
b.sendRK(chatID, msgAdminWrongNumber(), kbCancel())
return
}
_ = b.cfg.SetRewardPerVote(n)
s.Reset()
b.sessions.Delete(chatID)
b.send(chatID, msgAdminSaved("Mukofot", fmt.Sprintf("%d so'm", n)))
b.showAdminMenu(chatID)
}

// ─── Yordamchilar ────────────────────────────────────────

func isCaptchaError(msg string) bool {
lower := strings.ToLower(msg)
return strings.Contains(lower, "captcha") ||
strings.Contains(lower, "103") ||
strings.Contains(lower, "мос келмади")
}
