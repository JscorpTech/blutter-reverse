package openbudget

// CaptchaResponse — GET /vote/captcha-2 javobi
type CaptchaResponse struct {
Key        string `json:"captchaKey"`
ImageField string `json:"image"`
ImageBytes []byte `json:"-"`
}

// CheckRequest — POST /vote/.../check so'rovi
type CheckRequest struct {
CaptchaKey    string `json:"captchaKey"`
CaptchaResult int    `json:"captchaResult"`
PhoneNumber   string `json:"phoneNumber"`
BoardID       any    `json:"boardId"`
InitiativeID  string `json:"initiativeId"`
}

// CheckResponse — POST /vote/.../check javobi
type CheckResponse struct {
OtpKey     string `json:"otpKey"`
RetryAfter int    `json:"retryAfter"`
}

// VerifyRequest — POST /vote/.../verify so'rovi
type VerifyRequest struct {
OtpKey         string `json:"otpKey"`
OtpCode        string `json:"otpCode"`
InitiativeID   string `json:"initiativeId"`
SubInitiatives []any  `json:"subinitiativesId"`
SecretKey      string `json:"secretKey"`
}

// VerifyResponse — POST /vote/.../verify javobi
type VerifyResponse struct {
StatusCode int
Body       map[string]any
}

// IsSuccess — muvaffaqiyatli ovoz berildi
func (r *VerifyResponse) IsSuccess() bool {
if r.StatusCode != 200 {
return false
}
// Server 200 qaytarsa ham xato kodi bo'lishi mumkin
if code, ok := r.Body["code"].(float64); ok && code > 0 {
return false
}
return true
}
