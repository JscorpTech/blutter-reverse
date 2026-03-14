package session

import (
	"sync"

	"openbudget_bot/internal/openbudget"
)

// State — foydalanuvchi suhbat holati
type State int

const (
	StateIdle               State = iota
	StateWaitPhone                // telefon raqam kiritilmoqda
	StateWaitCaptcha              // captcha javobi kutilmoqda
	StateWaitOTP                  // SMS kodi kutilmoqda
	StateWaitWithdrawCard         // yechish uchun karta raqami kiritilmoqda
	StateAdminSetInitiative       // admin initiative ID kiritmoqda
	StateAdminSetBoard            // admin board ID kiritmoqda
	StateAdminSetReward           // admin mukofot miqdori kiritmoqda
)

// Data — Redis'ga saqlanadigan qism (serializatsiya qilinadi)
type Data struct {
	State              State  `json:"state"`
	Phone              string `json:"phone"`
	OtpKey             string `json:"otp_key"`
	CaptchaKey         string `json:"captcha_key"`
	PendingWithdrawAmt int64  `json:"pending_withdraw_amt"`
}

// Session — bitta foydalanuvchining to'liq holati (xotirada)
type Session struct {
	Mu sync.Mutex
	Data
	OB *openbudget.Client // serialization qilinmaydi
}

func New() *Session {
	return &Session{
		Data: Data{State: StateIdle},
		OB:   openbudget.NewClient(),
	}
}

// Reset — yangi jarayon uchun sessiyani tozalash
func (s *Session) Reset() {
	s.State = StateIdle
	s.Phone = ""
	s.OtpKey = ""
	s.CaptchaKey = ""
	s.PendingWithdrawAmt = 0
	s.OB = openbudget.NewClient()
}

