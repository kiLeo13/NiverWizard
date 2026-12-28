package validation

import (
	"reflect"
	"regexp"
	"strings"
	"time"
	"unicode"

	"github.com/go-playground/validator/v10"
)

var spotifyPlaylistRegex = regexp.MustCompile(
	`^https://open\.spotify\.com/(?:intl-[a-zA-Z-]+/)?playlist/([a-zA-Z0-9]{22})(?:\?.*)?$`,
)

type customRule struct {
	tag       string
	fn        validator.Func
	callOnNil bool
}

// extraTranslationTags registers builtin go-validator tags
// that don't have a translation yet. So I had to write them myself...
var extraTranslationTags = []string{
	"lowercase",
}

var customRules = []customRule{
	{tag: "notnil", fn: notNil, callOnNil: true},
	{tag: "nonenil", fn: noNilItems},
	{tag: "nospace", fn: noSpace},
	{tag: "hasdigit", fn: hasDigit},
	{tag: "haslower", fn: hasLower},
	{tag: "hasupper", fn: hasUpper},
	{tag: "username_chars", fn: usernameChars},
	{tag: "eventslug_chars", fn: usernameChars}, // hehe
	{tag: "spotify_playlist", fn: spotifyPlaylist},
	{tag: "iso8601", fn: iso8601},
}

// registerCustomRules attaches all project-specific validation tags defined in
// customRules to v.
func registerCustomRules(v *validator.Validate) error {
	for _, r := range customRules {
		if err := v.RegisterValidation(r.tag, r.fn, r.callOnNil); err != nil {
			return err
		}
	}
	return nil
}

func noSpace(fl validator.FieldLevel) bool {
	return !strings.ContainsFunc(fl.Field().String(), unicode.IsSpace)
}

func hasLower(fl validator.FieldLevel) bool {
	return strings.ContainsFunc(fl.Field().String(), unicode.IsLower)
}

func hasUpper(fl validator.FieldLevel) bool {
	return strings.ContainsFunc(fl.Field().String(), unicode.IsUpper)
}

func hasDigit(fl validator.FieldLevel) bool {
	for _, v := range fl.Field().String() {
		if v >= '0' && v <= '9' {
			return true
		}
	}
	return false
}

func usernameChars(fl validator.FieldLevel) bool {
	s := fl.Field().String()

	for i := 0; i < len(s); i++ {
		c := s[i]

		switch {
		case c >= 'a' && c <= 'z':
		case c >= '0' && c <= '9':
		case c == '.', c == '_':
		default:
			return false
		}
	}
	return true
}

func spotifyPlaylist(fl validator.FieldLevel) bool {
	return spotifyPlaylistRegex.MatchString(strings.TrimSpace(fl.Field().String()))
}

func iso8601(fl validator.FieldLevel) bool {
	_, err := time.Parse(time.RFC3339, fl.Field().String())
	return err == nil
}

type nilChecker interface {
	IsNil() bool
}

func notNil(fl validator.FieldLevel) bool {
	parent := fl.Parent()
	if !parent.IsValid() {
		return true
	}
	if parent.Kind() == reflect.Ptr {
		if parent.IsNil() {
			return true
		}
		parent = parent.Elem()
	}
	if parent.Kind() != reflect.Struct {
		return true
	}

	raw := parent.FieldByName(fl.StructFieldName())
	if !raw.IsValid() || !raw.CanInterface() {
		return true
	}
	if nc, ok := raw.Interface().(nilChecker); ok {
		return !nc.IsNil()
	}
	return true
}

func noNilItems(fl validator.FieldLevel) bool {
	field := fl.Field()

	switch field.Kind() {
	case reflect.Slice, reflect.Array:
		for i := 0; i < field.Len(); i++ {
			if nc, ok := field.Index(i).Interface().(nilChecker); ok && nc.IsNil() {
				return false
			}
		}
	case reflect.Map:
		iter := field.MapRange()
		for iter.Next() {
			if nc, ok := iter.Value().Interface().(nilChecker); ok && nc.IsNil() {
				return false
			}
		}
	default:
	}
	return true
}
