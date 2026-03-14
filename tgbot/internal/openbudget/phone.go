package openbudget

import (
	"fmt"
	"regexp"
)

var nonDigits = regexp.MustCompile(`\D`)

// ToNumbers — faqat raqamlarni qoldiradi: "+998(94)399-02-02" → "998943990202"
func ToNumbers(phone string) string {
	return nonDigits.ReplaceAllString(phone, "")
}

// ToFormatPhone — Dart toFormatPhone() mantig'i:
//
//	"+998943990202" → "+998(94)399-02-02"
//
// 12 raqamdan farqli uzunlikda: o'zgartirmasdan qaytaradi.
func ToFormatPhone(phone string) string {
	d := ToNumbers(phone)
	if len(d) != 12 {
		return phone
	}
	return fmt.Sprintf("+%s(%s)%s-%s-%s",
		d[0:3], d[3:5], d[5:8], d[8:10], d[10:12])
}

// ToAPIPhone — check API uchun format: "+998943990202" → "998943990202"
func ToAPIPhone(phone string) string {
	return ToNumbers(phone)
}
