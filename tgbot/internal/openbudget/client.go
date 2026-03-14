package openbudget

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"openbudget_bot/pkg/crypto"
)

const (
	baseURL       = "https://openbudget.uz/api/v2"
	checkSlug     = "dfghgtrgffg"
	verifySlug    = "iutyjmjyfgnmg"
	accessCaptcha = "czM2ZTEzMms3MnIxMDhlNTV0"

	OBVoteHash = "4538f8df-be06-4197-84a3-aa021fb954ab"
)

// Client — bir foydalanuvchining OpenBudget API sessiyasi
type Client struct {
	http      *http.Client
	xsrfToken string
}

// NewClient — yangi cookie jar bilan API klient yaratish (proxy orqali)
func NewClient() *Client {
	jar, _ := cookiejar.New(nil)
	proxyURL, _ := url.Parse("http://3.67.235.248:8888")
	return &Client{
		http: &http.Client{
			Jar:     jar,
			Timeout: 30 * time.Second,
			Transport: &http.Transport{
				Proxy: http.ProxyURL(proxyURL),
			},
		},
	}
}

// GetCaptcha — captcha rasmini va kalitini olish
func (c *Client) GetCaptcha(initiativeID string) (*CaptchaResponse, error) {
	u := fmt.Sprintf("%s/vote/captcha-2?initiativeId=%s", baseURL, url.QueryEscape(initiativeID))

	req, err := http.NewRequest("GET", u, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "okhttp/4.9.2")
	req.Header.Set("Device-Type", "ANDROID")
	req.Header.Set("Access-Captcha", accessCaptcha)

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("captcha so'rovi: %w", err)
	}
	defer resp.Body.Close()

	c.updateXSRF(resp)

	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("captcha server xatosi %d: %s", resp.StatusCode, body)
	}

	var data map[string]any
	if err := json.Unmarshal(body, &data); err != nil {
		return nil, fmt.Errorf("captcha JSON: %w", err)
	}

	result := &CaptchaResponse{}
	if k, ok := data["captchaKey"].(string); ok {
		result.Key = k
	}

	imgField, _ := data["image"].(string)
	if imgField == "" {
		imgField, _ = data["img"].(string)
	}
	result.ImageField = imgField

	if imgField != "" {
		imgBytes, err := resolveImage(c.http, imgField)
		if err == nil {
			result.ImageBytes = imgBytes
		}
	}

	return result, nil
}

// Check — telefon raqamni tekshirish, OTP yuborish
func (c *Client) Check(req *CheckRequest) (*CheckResponse, error) {
	body, _ := json.Marshal(req)

	httpReq, err := http.NewRequest("POST",
		fmt.Sprintf("%s/vote/%s/check", baseURL, checkSlug),
		bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	c.setHeaders(httpReq, extractBoardID(req.BoardID), req.InitiativeID)

	resp, err := c.http.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("check so'rovi: %w", err)
	}
	defer resp.Body.Close()

	c.updateXSRF(resp)
	respBody, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != 200 {
		return nil, parseAPIError(resp.StatusCode, respBody)
	}

	var result CheckResponse
	if err := json.Unmarshal(respBody, &result); err != nil {
		return nil, fmt.Errorf("check JSON: %w", err)
	}
	if result.OtpKey == "" {
		return nil, fmt.Errorf("otpKey topilmadi: %s", respBody)
	}
	return &result, nil
}

// Verify — OTP tasdiqlash, ovoz berish
func (c *Client) Verify(boardID, initiativeID, phone, otpKey, otpCode string) (*VerifyResponse, error) {
	secretKey := crypto.CalcSecretKey(OBVoteHash, boardID, ToFormatPhone(phone))

	req := &VerifyRequest{
		OtpKey:         otpKey,
		OtpCode:        otpCode,
		InitiativeID:   initiativeID,
		SubInitiatives: []any{},
		SecretKey:      secretKey,
	}

	body, _ := json.Marshal(req)
	httpReq, err := http.NewRequest("POST",
		fmt.Sprintf("%s/vote/%s/verify", baseURL, verifySlug),
		bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	c.setHeaders(httpReq, boardID, initiativeID)

	resp, err := c.http.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("verify so'rovi: %w", err)
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)
	var raw map[string]any
	_ = json.Unmarshal(respBody, &raw)

	return &VerifyResponse{StatusCode: resp.StatusCode, Body: raw}, nil
}

// ─────────────────────────────────────────────────────────
// ichki yordamchi funksiyalar
// ─────────────────────────────────────────────────────────

func (c *Client) setHeaders(req *http.Request, boardID, initiativeID string) {
	req.Header.Set("User-Agent", "okhttp/4.9.2")
	req.Header.Set("Device-Type", "ANDROID")
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Referer", fmt.Sprintf(
		"https://openbudget.uz/boards-list/%s/%s", boardID, initiativeID))
	if c.xsrfToken != "" {
		req.Header.Set("X-XSRF-TOKEN", c.xsrfToken)
	}
	// Cookie'larni jar'dan qo'shish
	u, _ := url.Parse("https://openbudget.uz")
	for _, ck := range c.http.Jar.Cookies(u) {
		req.AddCookie(ck)
	}
}

func (c *Client) updateXSRF(resp *http.Response) {
	for _, ck := range resp.Cookies() {
		if ck.Name == "XSRF-TOKEN" {
			c.xsrfToken = ck.Value
			return
		}
	}
}

func parseAPIError(status int, body []byte) error {
	var data map[string]any
	if err := json.Unmarshal(body, &data); err == nil {
		if msg, ok := data["message"].(string); ok && msg != "" {
			return fmt.Errorf("server xatosi %d: %s", status, msg)
		}
		if code, ok := data["code"].(float64); ok {
			return fmt.Errorf("server xatosi %d (kod %d): %s", status, int(code), body)
		}
	}
	return fmt.Errorf("server xatosi %d: %s", status, body)
}

func extractBoardID(v any) string {
	switch t := v.(type) {
	case string:
		return t
	case int:
		return strconv.Itoa(t)
	default:
		return fmt.Sprintf("%v", t)
	}
}

var base64Re = regexp.MustCompile(`^[A-Za-z0-9+/=]{20,}$`)

func isBase64Like(s string) bool {
	return base64Re.MatchString(s)
}

// resolveImage — image field'dan rasm baytlarini olish
// 3 holat: data URI, URL, yoki clean base64
func resolveImage(client *http.Client, imgField string) ([]byte, error) {
	// 1) data:image/xxx;base64,... — data URI
	if strings.HasPrefix(imgField, "data:") {
		parts := strings.SplitN(imgField, ",", 2)
		if len(parts) == 2 {
			return base64.StdEncoding.DecodeString(parts[1])
		}
		return nil, fmt.Errorf("noto'g'ri data URI")
	}

	// 2) URL (http yoki https)
	if strings.HasPrefix(imgField, "http://") || strings.HasPrefix(imgField, "https://") {
		resp, err := client.Get(imgField)
		if err != nil {
			return nil, err
		}
		defer resp.Body.Close()
		return io.ReadAll(resp.Body)
	}

	// 3) Clean base64
	if decoded, err := base64.StdEncoding.DecodeString(imgField); err == nil {
		return decoded, nil
	}
	return base64.RawStdEncoding.DecodeString(imgField)
}

func decodeBase64Image(s string) ([]byte, error) {
	if decoded, err := base64.StdEncoding.DecodeString(s); err == nil {
		return decoded, nil
	}
	return base64.RawStdEncoding.DecodeString(s)
}
