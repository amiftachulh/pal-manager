package webserver

import (
	"regexp"
	"slices"
)

type validator struct {
	FieldErrors map[string][]string
	ParamErrors map[string][]string
}

func newValidator() *validator {
	return &validator{
		FieldErrors: make(map[string][]string),
		ParamErrors: make(map[string][]string),
	}
}

func (v *validator) Valid() bool {
	return len(v.FieldErrors) == 0 && len(v.ParamErrors) == 0
}

func (v *validator) AddFieldError(key, message string) {
	v.FieldErrors[key] = append(v.FieldErrors[key], message)
}

func (v *validator) AddParamError(key, message string) {
	v.ParamErrors[key] = append(v.ParamErrors[key], message)
}

func (v *validator) CheckField(ok bool, key, message string) {
	if !ok {
		v.AddFieldError(key, message)
	}
}

func (v *validator) CheckParam(ok bool, key, message string) {
	if !ok {
		v.AddParamError(key, message)
	}
}

func PermittedValue[T comparable](value T, permittedValues ...T) bool {
	return slices.Contains(permittedValues, value)
}

func Matches(value string, rx *regexp.Regexp) bool {
	return rx.MatchString(value)
}

func Unique[T comparable](values []T) bool {
	uniqueValues := make(map[T]bool)

	for _, value := range values {
		uniqueValues[value] = true
	}

	return len(uniqueValues) == len(values)
}
