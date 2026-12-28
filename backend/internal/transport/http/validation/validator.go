package validation

import (
	"errors"
	"fmt"
	ut "github.com/go-playground/universal-translator"
	"github.com/go-playground/validator/v10"
	entrans "github.com/go-playground/validator/v10/translations/en"
	ptbrtrans "github.com/go-playground/validator/v10/translations/pt_BR"
	"niverwizard/internal/optional"
	"niverwizard/internal/transport/http/i18n"
	httplocation "niverwizard/internal/transport/http/location"
	"reflect"
	"strings"
)

var defaultRegistrars = map[string]func(*validator.Validate, ut.Translator) error{
	"pt_BR": ptbrtrans.RegisterDefaultTranslations,
	"en":    entrans.RegisterDefaultTranslations,
}

type optionalUnwrapper interface {
	Unwrap() any
}

type Validator struct {
	validate *validator.Validate
	bundle   *i18n.Bundle
}

// New initializes a struct validator configured to report wire field names
// (json, query, param, form), binds default translations for all locales in bundle,
// and registers custom rules and their localized templates.
func New(bundle *i18n.Bundle) (*Validator, error) {
	v := validator.New(
		validator.WithRequiredStructEnabled(),
		validator.WithTagNameFuncBlankOmit(),
	)

	// Match the JSON, query, param, or form wire field name in validation errors
	v.RegisterTagNameFunc(func(fld reflect.StructField) string {
		for _, tagKey := range []string{"json", "query", "param", "form"} {
			name, _, _ := strings.Cut(fld.Tag.Get(tagKey), ",")
			if name == "-" {
				continue
			}
			if name != "" {
				return name
			}
		}
		return ""
	})

	err := bundle.Each(func(locale string, trans ut.Translator) error {
		registerDefaults, ok := defaultRegistrars[locale]
		if !ok {
			return fmt.Errorf("no default validator translations registered for %q", locale)
		}
		return registerDefaults(v, trans)
	})
	if err != nil {
		return nil, err
	}

	v.RegisterCustomTypeFunc(
		unwrapOptional,
		optional.Value[string]{},
		optional.Value[bool]{},
		optional.Value[httplocation.Place]{},
	)

	if err := registerCustomRules(v); err != nil {
		return nil, fmt.Errorf("register custom rules: %w", err)
	}

	registerAliases(v)

	if err := registerCustomTranslations(v, bundle); err != nil {
		return nil, fmt.Errorf("register custom translations: %w", err)
	}
	if err := registerAliasTranslations(v, bundle); err != nil {
		return nil, fmt.Errorf("register alias translations: %w", err)
	}

	return &Validator{validate: v, bundle: bundle}, nil
}

func (v *Validator) Validate(i any) error {
	return v.validate.Struct(i)
}

// FormatFields extracts validator.ValidationErrors from err and renders each failing
// field's message in the best matching locale for acceptLang. It returns false if err
// is not a validation error.
func (v *Validator) FormatFields(err error, acceptLang string) (map[string]string, bool) {
	var ve validator.ValidationErrors
	if !errors.As(err, &ve) {
		return nil, false
	}

	trans := v.bundle.TranslatorFor(acceptLang)
	fields := make(map[string]string, len(ve))
	for _, fe := range ve {
		fields[fieldPath(fe)] = fe.Translate(trans)
	}
	return fields, true
}

// fieldPath strips the root Go struct name from fe.Namespace(), turning
// "EventUpdateRequest.location.address.zip_code" into "location.address.zip_code".
func fieldPath(fe validator.FieldError) string {
	if _, path, ok := strings.Cut(fe.Namespace(), "."); ok {
		return path
	}
	return fe.Field()
}

// registerCustomTranslations verifies that every custom rule has a "validation.<tag>"
// key in bundle and binds validator/v10 field errors to render those preloaded templates.
func registerCustomTranslations(v *validator.Validate, bundle *i18n.Bundle) error {
	tags := make([]string, 0, len(customRules)+len(extraTranslationTags))
	for _, r := range customRules {
		tags = append(tags, r.tag)
	}
	tags = append(tags, extraTranslationTags...)

	requiredKeys := make([]string, len(tags))
	for i, tag := range tags {
		requiredKeys[i] = "validation." + tag
	}
	if err := bundle.RequireKeys(requiredKeys...); err != nil {
		return err
	}

	return bundle.Each(func(_ string, trans ut.Translator) error {
		for _, tag := range tags {
			key := "validation." + tag
			err := v.RegisterTranslation(
				tag,
				trans,
				func(ut.Translator) error { return nil },
				func(u ut.Translator, fe validator.FieldError) string {
					msg, err := u.T(key, fe.Field(), fe.Param())
					if err != nil {
						return fe.Error()
					}
					return msg
				},
			)
			if err != nil {
				return err
			}
		}
		return nil
	})
}

func unwrapOptional(field reflect.Value) any {
	if u, ok := field.Interface().(optionalUnwrapper); ok {
		return u.Unwrap()
	}
	return nil
}
