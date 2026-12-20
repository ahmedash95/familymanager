package actions

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// documentFacts answers whether a value the model returned is really in the document.
type documentFacts struct {
	text    string
	words   map[string]bool
	compact string
	dates   map[string]bool
	amounts map[string]bool
}

var (
	yearFirstDate = regexp.MustCompile(`\b(\d{4})\s?[-./]\s?(\d{1,2})\s?[-./]\s?(\d{1,2})\b`)
	yearLastDate  = regexp.MustCompile(`\b(\d{1,2})\s?[-./]\s?(\d{1,2})\s?[-./]\s?(\d{4}|\d{2})\b`)
	dayMonthYear  = regexp.MustCompile(`(\d{1,2})(?:st|nd|rd|th)?[.\s-]*(\p{L}{3,})[.,\s-]*(\d{4})`)
	monthDayYear  = regexp.MustCompile(`(\p{L}{3,})[.\s]*(\d{1,2})(?:st|nd|rd|th)?[,.\s]+(\d{4})`)
	numberPattern = regexp.MustCompile(`\d[\d.,'’ \x{00A0}\x{202F}]*\d|\d`)
)

var monthPrefixes = []struct {
	prefix string
	month  int
}{
	{"jan", 1}, {"jän", 1}, {"يناير", 1}, {"feb", 2}, {"فبراير", 2}, {"mar", 3}, {"mär", 3}, {"مارس", 3},
	{"apr", 4}, {"أبريل", 4}, {"ابريل", 4}, {"إبريل", 4}, {"may", 5}, {"mai", 5}, {"مايو", 5},
	{"jun", 6}, {"يونيو", 6}, {"يونيه", 6}, {"jul", 7}, {"يوليو", 7}, {"يوليه", 7}, {"aug", 8}, {"أغسطس", 8}, {"اغسطس", 8},
	{"sep", 9}, {"سبتمبر", 9}, {"oct", 10}, {"okt", 10}, {"أكتوبر", 10}, {"اكتوبر", 10},
	{"nov", 11}, {"نوفمبر", 11}, {"dec", 12}, {"dez", 12}, {"ديسمبر", 12},
}

var currencySymbols = map[string][]string{
	"EUR": {"€", "euro"}, "USD": {"$"}, "GBP": {"£"}, "CHF": {"fr."}, "EGP": {"جنيه", "ج.م", "l.e", "le "},
	"SAR": {"ريال", "ر.س"}, "AED": {"درهم", "د.إ"}, "TRY": {"₺"}, "JPY": {"¥"},
}

func readDocumentFacts(text string) documentFacts {
	text = strings.ToLower(asciiDigits(text))
	facts := documentFacts{text: text, words: map[string]bool{}, compact: lettersAndDigits(text), dates: map[string]bool{}, amounts: map[string]bool{}}
	for _, word := range splitWords(text) {
		facts.words[word] = true
	}

	for _, m := range yearFirstDate.FindAllStringSubmatch(text, -1) {
		facts.addDate(m[1], m[2], m[3])
	}
	for _, m := range yearLastDate.FindAllStringSubmatch(text, -1) {
		// 03/04/2026 can be read either way, so both count as written.
		facts.addDate(m[3], m[2], m[1])
		facts.addDate(m[3], m[1], m[2])
	}
	for _, m := range dayMonthYear.FindAllStringSubmatch(text, -1) {
		facts.addDate(m[3], monthNumber(m[2]), m[1])
	}
	for _, m := range monthDayYear.FindAllStringSubmatch(text, -1) {
		facts.addDate(m[3], monthNumber(m[1]), m[2])
	}

	for _, number := range numberPattern.FindAllString(text, -1) {
		facts.addAmount(number)
		for _, part := range strings.Fields(number) {
			facts.addAmount(part)
		}
	}
	return facts
}

func (f documentFacts) addDate(year, month, day string) {
	if len(year) == 2 {
		year = "20" + year
	}
	y, _ := strconv.Atoi(year)
	m, _ := strconv.Atoi(month)
	d, _ := strconv.Atoi(day)
	if date := fmt.Sprintf("%04d-%02d-%02d", y, m, d); validDate(date) {
		f.dates[date] = true
	}
}

func (f documentFacts) addAmount(number string) {
	if cents, ok := parseCents(number); ok {
		f.amounts[cents] = true
	}
}

func (f documentFacts) date(value any) string {
	text, _ := value.(string)
	text = strings.TrimSpace(text)
	if !validDate(text) || !f.dates[text] {
		return ""
	}
	return text
}

func (f documentFacts) amount(value any) string {
	var text string
	switch v := value.(type) {
	case string:
		text = asciiDigits(v)
	case float64:
		text = strconv.FormatFloat(v, 'f', -1, 64)
	}
	// The amount is copied as printed, often with its currency around it.
	numbers := numberPattern.FindAllString(text, -1)
	if len(numbers) != 1 || strings.Contains(text, "-") {
		return ""
	}
	cents, ok := parseCents(numbers[0])
	if !ok || cents == "0.00" || !f.amounts[cents] {
		return ""
	}
	return cents
}

func (f documentFacts) currency(value any) string {
	code, _ := value.(string)
	code = strings.ToUpper(strings.TrimSpace(code))
	if len(code) != 3 || strings.Trim(code, "ABCDEFGHIJKLMNOPQRSTUVWXYZ") != "" {
		return ""
	}
	if f.words[strings.ToLower(code)] {
		return code
	}
	for _, symbol := range currencySymbols[code] {
		if strings.Contains(f.text, symbol) {
			return code
		}
	}
	return ""
}

func (f documentFacts) containsWords(value string) bool {
	words := splitWords(strings.ToLower(asciiDigits(value)))
	for _, word := range words {
		if !f.words[word] {
			return false
		}
	}
	return len(words) > 0
}

// containsCode ignores spacing and punctuation, which OCR often gets wrong in numbers.
func (f documentFacts) containsCode(value string) bool {
	code := lettersAndDigits(strings.ToLower(asciiDigits(value)))
	return len(code) >= 2 && strings.ContainsAny(code, "0123456789") && strings.Contains(f.compact, code)
}

// knownNumbers drops a text with a number that isn't in the document: models miscopy
// reference numbers, and a wrong one in a title looks convincing.
func (f documentFacts) knownNumbers(value string) string {
	for _, word := range splitWords(strings.ToLower(asciiDigits(value))) {
		if strings.ContainsAny(word, "0123456789") && !f.words[word] {
			return ""
		}
	}
	return value
}

func (f documentFacts) mentionsName(name string) bool {
	for _, word := range splitWords(strings.ToLower(name)) {
		if utf8.RuneCountInString(word) >= 3 && f.words[word] {
			return true
		}
	}
	return false
}

func validDate(text string) bool {
	date, err := time.Parse(time.DateOnly, text)
	return err == nil && date.Year() >= 1900 && date.Year() <= 2100
}

func monthNumber(name string) string {
	for _, m := range monthPrefixes {
		if strings.HasPrefix(name, m.prefix) {
			return strconv.Itoa(m.month)
		}
	}
	return ""
}

// parseCents reads 1.234,56 and 1,234.56 alike and returns "1234.56".
func parseCents(number string) (string, bool) {
	number = strings.Trim(number, ".,'’ \u00A0\u202F")
	whole, cents := number, "00"
	if i := strings.LastIndexAny(number, ".,"); i >= 0 {
		if digits := number[i+1:]; len(digits) == 1 || len(digits) == 2 {
			whole, cents = number[:i], (digits + "0")[:2]
		}
	}
	whole = strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return r
		}
		return -1
	}, whole)
	whole = strings.TrimLeft(whole, "0")
	if whole == "" {
		whole = "0"
	}
	if len(whole) > 9 || strings.Trim(cents, "0123456789") != "" {
		return "", false
	}
	return whole + "." + cents, true
}

func asciiDigits(text string) string {
	return strings.Map(func(r rune) rune {
		switch {
		case r >= '٠' && r <= '٩':
			return '0' + r - '٠'
		case r >= '۰' && r <= '۹':
			return '0' + r - '۰'
		case r == '٫':
			return '.'
		case r == '٬':
			return ','
		case r == '\u200e', r == '\u200f':
			return -1
		}
		return r
	}, text)
}

func splitWords(text string) []string {
	return strings.FieldsFunc(text, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r) && !unicode.IsMark(r)
	})
}

func lettersAndDigits(text string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return r
		}
		return -1
	}, text)
}
