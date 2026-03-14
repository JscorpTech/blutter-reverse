package bot

import (
"regexp"
"strconv"
"strings"
)

var nonDigits = regexp.MustCompile(`\D`)

func isValidPhone(s string) bool {
digits := nonDigits.ReplaceAllString(s, "")
return len(digits) >= 9 && len(digits) <= 13
}

func normalizePhone(s string) string {
digits := nonDigits.ReplaceAllString(s, "")
switch len(digits) {
case 9:
return "+998" + digits
case 12:
if strings.HasPrefix(digits, "998") {
return "+" + digits
}
}
if !strings.HasPrefix(s, "+") {
return "+" + digits
}
return s
}

func isUUID(s string) bool {
parts := strings.Split(s, "-")
if len(parts) != 5 {
return false
}
lens := [5]int{8, 4, 4, 4, 12}
for i, p := range parts {
if len(p) != lens[i] {
return false
}
}
return true
}

// isValidCard — 16 raqamli karta tekshirish
func isValidCard(s string) bool {
digits := nonDigits.ReplaceAllString(s, "")
return len(digits) == 16
}

// normalizeCard — "8600 1234 5678 9012" → "8600 1234 5678 9012" (formatlash)
func normalizeCard(s string) string {
digits := nonDigits.ReplaceAllString(s, "")
if len(digits) != 16 {
return s
}
return digits[0:4] + " " + digits[4:8] + " " + digits[8:12] + " " + digits[12:16]
}

func parseBoardID(s string) any {
if n, err := strconv.Atoi(s); err == nil {
return n
}
return s
}

func mustInt(s string) int {
n, _ := strconv.Atoi(strings.TrimSpace(s))
return n
}
