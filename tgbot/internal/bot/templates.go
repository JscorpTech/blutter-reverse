package bot

import (
"fmt"

tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

// ─── Server xato kodlari → Lotin Uzbekcha ────────────────

var serverErrors = map[int]string{
103: "Captcha natijasi mos kelmadi! Qayta urinib ko'ring.",
108: "Tasdiqlash kodi mos kelmadi! Qayta urinib ko'ring.",
109: "Bu telefon raqam allaqachon ovoz bergan.",
110: "Ovoz berish muddati tugagan.",
111: "Initiative topilmadi.",
112: "OTP muddati tugagan. Qaytadan boshlang.",
}

// parseServerError — server javobidan xato matnini olish
func parseServerError(body map[string]any) string {
if body == nil {
return ""
}
if code, ok := body["code"].(float64); ok {
if msg, found := serverErrors[int(code)]; found {
return msg
}
}
if msg, ok := body["message"].(string); ok && msg != "" {
return cyrToLatin(msg)
}
return ""
}

// cyrToLatin — server Kirill xabarlarini oddiy tarjima qilish
func cyrToLatin(s string) string {
translations := map[string]string{
"Тасдиқлаш коди мос келмади! Илтимос, яна бир бор уриниб кўринг.": "Tasdiqlash kodi mos kelmadi! Qayta urinib ko'ring.",
"Captcha натижаси мос келмади! Илтимос, яна бир бор уриниб кўринг.": "Captcha natijasi mos kelmadi! Qayta urinib ko'ring.",
}
if t, ok := translations[s]; ok {
return t
}
return "Server xatosi. Qayta urinib ko'ring."
}

// ─── Foydalanuvchi xabarlari ─────────────────────────────

func msgWelcome(configured bool) string {
if !configured {
return "🗳 <b>OpenBudget.uz — Ovoz berish boti</b>\n\n" +
"⚙️ Bot hali sozlanmagan. Tez orada ishga tushadi."
}
return "🗳 <b>OpenBudget.uz — Ovoz berish boti</b>\n\n" +
"Assalomu alaykum! Ushbu bot orqali ovoz berib, mukofot olishingiz mumkin.\n\n" +
"Boshlash uchun «🗳 Ovoz berish» tugmasini bosing 👇"
}

func msgHelp() string {
return "ℹ️ <b>Yordam</b>\n\n" +
"<b>Ovoz berish:</b>\n" +
"1️⃣ «🗳 Ovoz berish» tugmasi\n" +
"2️⃣ Telefon raqamingiz\n" +
"3️⃣ Captcha rasmidagi raqam\n" +
"4️⃣ SMS kodi\n" +
"5️⃣ 🎉 Mukofot hisobingizga tushadi!\n\n" +
"<b>Balans:</b> «💰 Balans» tugmasi orqali ko'ring va yechib oling."
}

func msgAbout() string {
return "ℹ️ <b>Bot haqida</b>\n\n" +
"OpenBudget.uz ovoz berish boti.\n\n" +
"Savol va murojatlar uchun:\n" +
"👤 @openbudget_superadmin"
}

func msgAskPhone() string {
return "📱 <b>Telefon raqamingizni kiriting:</b>\n\n" +
"Format: <code>+998901234567</code>\n" +
"yoki: <code>901234567</code>"
}

func msgPhoneConfirm(phone string) string {
return fmt.Sprintf("✅ Telefon: <code>%s</code>\n\n🔄 Captcha olinmoqda...", phone)
}

func msgCaptchaCaption() string {
return "🔢 <b>Rasmda ko'rsatilgan raqamni kiriting:</b>"
}

func msgCaptchaNoImage() string {
return "🔢 <b>Captcha javobini kiriting</b> (raqam):"
}

func msgCaptchaFailed(err error) string {
return fmt.Sprintf(
"❌ <b>Captcha olinmadi.</b>\n\n<code>%v</code>\n\nQayta urinish uchun «🗳 Ovoz berish» tugmasini bosing.", err)
}

func msgWrongCaptcha() string {
return "❌ <b>Captcha noto'g'ri!</b>\n\nYangi captcha olinmoqda..."
}

func msgCheckFailed(err error) string {
return fmt.Sprintf(
"❌ <b>Xato yuz berdi:</b>\n\n<code>%v</code>\n\nQayta urinish uchun «🗳 Ovoz berish» tugmasini bosing.", err)
}

func msgSMSSent(phone string) string {
return fmt.Sprintf(
"✅ <b>SMS yuborildi!</b>\n\n"+
"📱 <code>%s</code> raqamiga kod jo'natildi.\n\n"+
"💬 <b>SMS-dagi 6 xonali kodni kiriting:</b>", phone)
}

func msgWrongOTP(detail string) string {
return fmt.Sprintf("❌ <b>%s</b>\n\nKodni qayta kiriting:", detail)
}

func msgVoteSuccess(phone string, reward int64) string {
rewardLine := ""
if reward > 0 {
rewardLine = fmt.Sprintf("\n💰 Hisobingizga <b>%s so'm</b> qo'shildi!", formatMoney(reward))
}
return fmt.Sprintf(
"🎉 <b>Ovoz muvaffaqiyatli berildi!</b>\n\n"+
"📱 Telefon: <code>%s</code>%s\n\n"+
"«💰 Balans» tugmasi orqali balansingizni ko'ring.", phone, rewardLine)
}

func msgVerifyFailed(detail string) string {
return fmt.Sprintf(
"❌ <b>%s</b>\n\nQayta urinish uchun «🗳 Ovoz berish» tugmasini bosing.", detail)
}

func msgWrongPhone() string {
return "⚠️ <b>Noto'g'ri format!</b>\n\nMisol: <code>+998901234567</code>"
}

func msgCancelled() string {
return "❌ Bekor qilindi."
}

func msgNotConfigured() string {
return "⚙️ Bot hali sozlanmagan. Tez orada ishga tushadi."
}

// ─── Balans xabarlari ─────────────────────────────────────

func msgBalance(balance int64) string {
if balance == 0 {
return "💰 <b>Balans</b>\n\nSizning balansingiz: <b>0 so'm</b>\n\n" +
"Ovoz berib mukofot yig'ing!"
}
return fmt.Sprintf(
"💰 <b>Balans</b>\n\nSizning balansingiz: <b>%s so'm</b>",
formatMoney(balance))
}

func msgAskCard() string {
return "💳 <b>Karta raqamingizni kiriting:</b>\n\n" +
"Format: <code>8600 0000 0000 0000</code>"
}

func msgWithdrawPending(amount int64, cardNum string) string {
return fmt.Sprintf(
"⏳ <b>So'rovingiz yuborildi!</b>\n\n"+
"💰 Miqdor: <b>%s so'm</b>\n"+
"💳 Karta: <code>%s</code>\n\n"+
"Admin tasdiqlashini kuting.", formatMoney(amount), cardNum)
}

func msgWithdrawApproved(amount int64) string {
return fmt.Sprintf(
"✅ <b>Pul o'tkazildi!</b>\n\n"+
"💰 <b>%s so'm</b> kartangizga o'tkazildi.\n\n"+
"Rahmat! Yana ovoz bering 😊", formatMoney(amount))
}

func msgWithdrawDeclined() string {
return "❌ <b>So'rovingiz rad etildi.</b>\n\n" +
"Batafsil ma'lumot uchun: @openbudget_superadmin"
}

func msgAlreadyPending() string {
return "⏳ Sizda allaqachon kutilayotgan yechish so'rovi bor.\n\n" +
"Admin javobini kuting."
}

func msgNoBalance() string {
return "💰 Balansingiz nol. Avval ovoz bering!"
}

func msgWrongCard() string {
return "⚠️ <b>Noto'g'ri karta raqami!</b>\n\n" +
"Format: <code>8600 0000 0000 0000</code> (16 ta raqam)"
}

// ─── Admin xabarlari ─────────────────────────────────────

func msgAdminMenu(initiativeID, boardID string, reward int64) string {
ini := initiativeID
if ini == "" {
ini = "<i>kiritilmagan</i>"
}
bid := boardID
if bid == "" {
bid = "<i>kiritilmagan</i>"
}
rew := fmt.Sprintf("%s so'm", formatMoney(reward))
if reward == 0 {
rew = "<i>0 (mukofot yo'q)</i>"
}
return fmt.Sprintf(
"⚙️ <b>Admin panel</b>\n\n"+
"📋 Sozlamalar:\n"+
"• Initiative ID: <code>%s</code>\n"+
"• Board ID: <code>%s</code>\n"+
"• Mukofot: %s\n\n"+
"O'zgartirish uchun tugmani bosing 👇",
ini, bid, rew)
}

func msgAdminAskInitiative() string {
return "✏️ <b>Yangi Initiative ID:</b>\n\nMisol: <code>d6f3976f-8313-49e7-8678-e4e84d85b0ab</code>"
}

func msgAdminAskBoard() string {
return "✏️ <b>Yangi Board ID:</b>\n\nMisol: <code>53</code>"
}

func msgAdminAskReward() string {
return "✏️ <b>Bir ovoz uchun mukofot (so'mda):</b>\n\nMisol: <code>1000</code>"
}

func msgAdminSaved(field, value string) string {
return fmt.Sprintf("✅ <b>Saqlandi!</b> %s: <code>%s</code>", field, value)
}

func msgAdminWrongUUID() string {
return "⚠️ Noto'g'ri UUID! Misol: <code>d6f3976f-8313-49e7-8678-e4e84d85b0ab</code>"
}

func msgAdminWrongNumber() string {
return "⚠️ Faqat musbat son kiriting. Misol: <code>5000</code>"
}

func msgAccessDenied() string {
return "🚫 Ruxsat yo'q."
}

// Admin withdrawal notification
func msgAdminWithdrawRequest(userName string, userID, amount int64, cardNum string) string {
return fmt.Sprintf(
"💸 <b>Yechish so'rovi</b>\n\n"+
"👤 Foydalanuvchi: %s\n"+
"🆔 ID: <code>%d</code>\n"+
"💰 Miqdor: <b>%s so'm</b>\n"+
"💳 Karta: <code>%s</code>",
userName, userID, formatMoney(amount), cardNum)
}

func msgAdminWithdrawDone(approved bool, userName string, amount int64) string {
if approved {
return fmt.Sprintf("✅ %s ga %s so'm o'tkazildi.", userName, formatMoney(amount))
}
return fmt.Sprintf("❌ %s so'rovi rad etildi.", userName)
}

// ─── Klaviaturalar ───────────────────────────────────────

// kbMain — asosiy ReplyKeyboard (pastki qator)
func kbMain() tgbotapi.ReplyKeyboardMarkup {
kb := tgbotapi.NewReplyKeyboard(
tgbotapi.NewKeyboardButtonRow(
tgbotapi.NewKeyboardButton("🗳 Ovoz berish"),
),
tgbotapi.NewKeyboardButtonRow(
tgbotapi.NewKeyboardButton("💰 Balans"),
tgbotapi.NewKeyboardButton("ℹ️ Bot haqida"),
),
)
kb.ResizeKeyboard = true
return kb
}

// kbCancel — jarayon vaqtida bekor qilish tugmasi
func kbCancel() tgbotapi.ReplyKeyboardMarkup {
kb := tgbotapi.NewReplyKeyboard(
tgbotapi.NewKeyboardButtonRow(
tgbotapi.NewKeyboardButton("❌ Bekor qilish"),
),
)
kb.ResizeKeyboard = true
return kb
}

// kbWithdraw — balans ekranidagi inline tugma
func kbWithdraw() tgbotapi.InlineKeyboardMarkup {
return tgbotapi.NewInlineKeyboardMarkup(
tgbotapi.NewInlineKeyboardRow(
tgbotapi.NewInlineKeyboardButtonData("💳 Yechib olish", "withdraw"),
),
)
}

// kbAdminWithdraw — adminga keladigan approve/decline tugmalari
func kbAdminWithdraw(userID int64) tgbotapi.InlineKeyboardMarkup {
return tgbotapi.NewInlineKeyboardMarkup(
tgbotapi.NewInlineKeyboardRow(
tgbotapi.NewInlineKeyboardButtonData(
"✅ Tasdiqlash",
fmt.Sprintf("wd_ok_%d", userID),
),
tgbotapi.NewInlineKeyboardButtonData(
"❌ Rad etish",
fmt.Sprintf("wd_no_%d", userID),
),
),
)
}

// kbAdminMenu — admin panel tugmalari
func kbAdminMenu() tgbotapi.InlineKeyboardMarkup {
return tgbotapi.NewInlineKeyboardMarkup(
tgbotapi.NewInlineKeyboardRow(
tgbotapi.NewInlineKeyboardButtonData("✏️ Initiative ID", "admin_ini"),
tgbotapi.NewInlineKeyboardButtonData("✏️ Board ID", "admin_board"),
),
tgbotapi.NewInlineKeyboardRow(
tgbotapi.NewInlineKeyboardButtonData("💰 Mukofot miqdori", "admin_reward"),
),
tgbotapi.NewInlineKeyboardRow(
tgbotapi.NewInlineKeyboardButtonData("◀️ Yopish", "admin_close"),
),
)
}

// ─── Yordamchi ───────────────────────────────────────────

func formatMoney(n int64) string {
s := fmt.Sprintf("%d", n)
out := ""
for i, c := range s {
if i > 0 && (len(s)-i)%3 == 0 {
out += " "
}
out += string(c)
}
return out
}
