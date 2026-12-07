package i18n

import (
	"embed"
	"encoding/json"
	"fmt"
	"github.com/go-playground/locales"
	"github.com/go-playground/locales/en"
	"github.com/go-playground/locales/pt_BR"
	ut "github.com/go-playground/universal-translator"
	"io/fs"
	"path"
	"strings"
)

//go:embed locales/*.json
var localeFS embed.FS

var supportedLocales = []locales.Translator{
	en.New(),
	pt_BR.New(),
}

// Bundle holds embedded locale message catalogs and resolves localized templates
// for incoming HTTP Accept-Language headers.
type Bundle struct {
	uni     *ut.UniversalTranslator
	locales []string
	keys    map[string]map[string]struct{}
}

// New loads all embedded JSON locale files, registers them with a UniversalTranslator
// using the first configured locale as fallback, and verifies 1-to-1 file and key
// parity across every supported locale.
func New() (*Bundle, error) {
	uni := ut.New(supportedLocales[0], supportedLocales...)

	catalogs, err := loadLocaleFiles()
	if err != nil {
		return nil, err
	}

	codes := make([]string, 0, len(supportedLocales))
	keySets := make(map[string]map[string]struct{}, len(supportedLocales))

	for _, loc := range supportedLocales {
		code := loc.Locale()
		codes = append(codes, code)

		entries, ok := catalogs[code]
		if !ok {
			return nil, fmt.Errorf("missing locale file locales/%s.json", code)
		}

		trans, found := uni.GetTranslator(code)
		if !found {
			return nil, fmt.Errorf("missing translator for locale %q", code)
		}

		loaded := make(map[string]struct{}, len(entries))
		for key, tmpl := range entries {
			if err = trans.Add(key, tmpl, false); err != nil {
				return nil, fmt.Errorf("add %s key %q: %w", code, key, err)
			}
			loaded[key] = struct{}{}
		}
		keySets[code] = loaded
	}

	for code := range catalogs {
		if _, ok := keySets[code]; !ok {
			return nil, fmt.Errorf("unregistered locale file locales/%s.json", code)
		}
	}

	if err = verifyKeyParity(codes[0], keySets); err != nil {
		return nil, err
	}
	return &Bundle{
		uni:     uni,
		locales: codes,
		keys:    keySets,
	}, nil
}

// TranslatorFor parses an HTTP Accept-Language header in client preference order,
// normalizes BCP 47 hyphens to locale underscores (e.g., "pt-BR" to "pt_BR"),
// and returns the best matching translator or the configured fallback.
func (b *Bundle) TranslatorFor(acceptLang string) ut.Translator {
	parts := strings.Split(acceptLang, ",")
	tags := make([]string, 0, len(parts))

	for _, part := range parts {
		tag, _, _ := strings.Cut(strings.TrimSpace(part), ";")
		if tag != "" {
			tags = append(tags, strings.ReplaceAll(tag, "-", "_"))
		}
	}
	trans, _ := b.uni.FindTranslator(tags...)
	return trans
}

// T renders the localized template for key using the best matching locale in acceptLang,
// substituting positional placeholders ({0}, {1}, ...) with params. It returns key
// unchanged if placeholder substitution fails.
func (b *Bundle) T(acceptLang, key string, params ...string) string {
	trans := b.TranslatorFor(acceptLang)
	msg, err := trans.T(key, params...)
	if err != nil {
		return key
	}
	return msg
}

// Each invokes fn sequentially for every configured locale and its initialized
// translator, aborting on the first error.
func (b *Bundle) Each(fn func(locale string, trans ut.Translator) error) error {
	for _, code := range b.locales {
		trans, _ := b.uni.GetTranslator(code)
		if err := fn(code, trans); err != nil {
			return err
		}
	}
	return nil
}

// RequireKeys verifies that every given translation key exists across all configured
// locales, failing fast on startup if any key is missing.
func (b *Bundle) RequireKeys(keys ...string) error {
	for _, code := range b.locales {
		loaded := b.keys[code]
		for _, key := range keys {
			if _, ok := loaded[key]; !ok {
				return fmt.Errorf("locale %s missing required key %q", code, key)
			}
		}
	}
	return nil
}

// loadLocaleFiles reads and unmarshals every embedded locales/*.json file into a
// map keyed by locale code (derived from the filename without its .json extension).
func loadLocaleFiles() (map[string]map[string]string, error) {
	entries, err := fs.ReadDir(localeFS, "locales")
	if err != nil {
		return nil, fmt.Errorf("read embedded locales: %w", err)
	}

	catalogs := make(map[string]map[string]string, len(entries))
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}

		code := strings.TrimSuffix(entry.Name(), ".json")
		raw, err := localeFS.ReadFile(path.Join("locales", entry.Name()))
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", entry.Name(), err)
		}

		var messages map[string]string
		if err := json.Unmarshal(raw, &messages); err != nil {
			return nil, fmt.Errorf("unmarshal %s: %w", entry.Name(), err)
		}

		catalogs[code] = messages
	}

	return catalogs, nil
}

// verifyKeyParity ensures every locale defines the exact same set of translation
// keys as the fallback locale, catching missing or extra keys at startup.
func verifyKeyParity(fallback string, keySets map[string]map[string]struct{}) error {
	base := keySets[fallback]
	for code, target := range keySets {
		if code == fallback {
			continue
		}
		for key := range base {
			if _, ok := target[key]; !ok {
				return fmt.Errorf("locale %s missing key %q present in %s", code, key, fallback)
			}
		}
		for key := range target {
			if _, ok := base[key]; !ok {
				return fmt.Errorf("locale %s has extra key %q missing from %s", code, key, fallback)
			}
		}
	}
	return nil
}
