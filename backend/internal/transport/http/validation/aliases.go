package validation

import (
	"github.com/go-playground/validator/v10"
	"strings"
	"time"
)

type tagAlias struct {
	alias string
	tags  string
}

var tagAlises = []tagAlias{
	{alias: "password", tags: "gte=8,lte=64,hasdigit,haslower,hasupper"},
	{alias: "username", tags: "gte=2,lte=16,lowercase,nospace,username_chars"},
	{alias: "eventslug", tags: "gte=2,lte=64,lowercase,nospace,eventslug_chars"},
	{alias: "iso8601", tags: "datetime=" + time.RFC3339},
}

func registerAliases(v *validator.Validate) {
	for _, a := range tagAlises {
		v.RegisterAlias(a.alias, a.tags)
	}
}

func oneOf[T ~string](vals []T) string {
	strs := make([]string, len(vals))
	for i, v := range vals {
		strs[i] = string(v)
	}
	return "oneof=" + strings.Join(strs, " ")
}
