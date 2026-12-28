package validation

import (
	"strings"

	ut "github.com/go-playground/universal-translator"
	"github.com/go-playground/validator/v10"
	"niverwizard/internal/transport/http/i18n"
)

type tagAlias struct {
	alias string
	tags  string
	// validator/v10 keeps the parameter in ActualTag for parameterized aliases,
	// so its fallback cannot find the base rule's translation (for example, oneof).
	translationTag string
}

var tagAliases = []tagAlias{
	{alias: "password", tags: "gte=8,lte=64,hasdigit,haslower,hasupper"},
	{alias: "username", tags: "gte=2,lte=16,lowercase,nospace,username_chars"},
	{alias: "eventslug", tags: "gte=2,lte=64,lowercase,nospace,eventslug_chars"},
	{alias: "rsvpstatus", tags: "oneof=declined confirmed", translationTag: "oneof"},
}

func registerAliases(v *validator.Validate) {
	for _, a := range tagAliases {
		v.RegisterAlias(a.alias, a.tags)
	}
}

// registerAliasTranslations maps aliases with parameterized rules to their base
// rule's translation because validator/v10's alias fallback includes the parameters.
func registerAliasTranslations(v *validator.Validate, bundle *i18n.Bundle) error {
	return bundle.Each(func(_ string, trans ut.Translator) error {
		for _, a := range tagAliases {
			if a.translationTag == "" {
				continue
			}

			translationTag := a.translationTag
			if err := v.RegisterTranslation(
				a.alias,
				trans,
				func(ut.Translator) error { return nil },
				func(u ut.Translator, fe validator.FieldError) string {
					msg, err := u.T(translationTag, fe.Field(), fe.Param())
					if err != nil {
						return fe.Error()
					}
					return msg
				},
			); err != nil {
				return err
			}
		}
		return nil
	})
}

func oneOf[T ~string](vals []T) string {
	strs := make([]string, len(vals))
	for i, v := range vals {
		strs[i] = string(v)
	}
	return "oneof=" + strings.Join(strs, " ")
}
