package vocab

import (
	"regexp"
	"strings"
	"unicode/utf8"
)

// Limits of contact@1 (vocabulary 13). A longer value opens nothing.
const (
	MaxChannels       = 20
	MaxChannelValue   = 320
	MaxChannelAddress = 1000
)

var (
	phoneNumber  = regexp.MustCompile(`^\+?[0-9]{5,15}$`)
	emailAddress = regexp.MustCompile(`^[A-Za-z0-9._+-]+@[A-Za-z0-9-]+(\.[A-Za-z0-9-]+)+$`)
	phoneMarks   = strings.NewReplacer(" ", "", "-", "", ".", "", "(", "", ")", "")
)

// ChannelLinks returns the links a client offers for c (vocabulary
// 11.14): a call for a phone, a call and a text message for a mobile, a
// mail for an email address and the page for a web address. It returns
// none when the value breaks the rules of its kind, and for an address,
// which only some platforms open. A server can use it to refuse a value
// that no client will open.
func ChannelLinks(c Channel) []string {
	switch c.Kind {
	case ChannelKindPhone, ChannelKindMobile:
		n := c.Value
		if utf8.RuneCountInString(n) > MaxChannelValue {
			return nil
		}
		if strings.HasPrefix(n, "+") {
			n = strings.Replace(n, "(0)", "", 1)
		}
		if n = phoneMarks.Replace(n); !phoneNumber.MatchString(n) {
			return nil
		}
		if c.Kind == ChannelKindMobile {
			return []string{"tel:" + n, "sms:" + n}
		}
		return []string{"tel:" + n}
	case ChannelKindEmail:
		if utf8.RuneCountInString(c.Value) <= MaxChannelValue && emailAddress.MatchString(c.Value) {
			return []string{"mailto:" + c.Value}
		}
	case ChannelKindWeb:
		if FieldLinkKind(c.Value) == LinkWeb {
			return []string{c.Value}
		}
	}
	return nil
}
