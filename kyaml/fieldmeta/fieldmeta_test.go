// Copyright 2019 The Kubernetes Authors.
// SPDX-License-Identifier: Apache-2.0

package fieldmeta

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestFieldValueType_Tag(t *testing.T) {
	tests := []struct {
		name     string
		fvt      FieldValueType
		expected string
	}{
		{name: "string", fvt: String, expected: "!!str"},
		{name: "bool", fvt: Bool, expected: "!!bool"},
		{name: "int", fvt: Int, expected: "!!int"},
		{name: "empty defaults to empty", fvt: "", expected: ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, tt.fvt.Tag())
		})
	}
}

func TestFieldValueType_TagForValue(t *testing.T) {
	tests := []struct {
		name     string
		fvt      FieldValueType
		value    string
		expected string
	}{
		{name: "string type", fvt: String, value: "hello", expected: "!!str"},
		{name: "bool true", fvt: Bool, value: "true", expected: "!!bool"},
		{name: "bool false", fvt: Bool, value: "false", expected: "!!bool"},
		{name: "bool invalid", fvt: Bool, value: "notabool", expected: ""},
		{name: "int valid", fvt: Int, value: "42", expected: "!!int"},
		{name: "int negative", fvt: Int, value: "-1", expected: "!!int"},
		{name: "int invalid", fvt: Int, value: "notanint", expected: ""},
		{name: "empty type", fvt: "", value: "anything", expected: ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, tt.fvt.TagForValue(tt.value))
		})
	}
}

func TestFieldValueType_Validate(t *testing.T) {
	tests := []struct {
		name    string
		fvt     FieldValueType
		value   string
		wantErr bool
	}{
		{name: "int valid", fvt: Int, value: "42", wantErr: false},
		{name: "int invalid", fvt: Int, value: "abc", wantErr: true},
		{name: "bool valid", fvt: Bool, value: "true", wantErr: false},
		{name: "bool invalid", fvt: Bool, value: "abc", wantErr: true},
		{name: "string always valid", fvt: String, value: "anything", wantErr: false},
		{name: "empty type always valid", fvt: "", value: "anything", wantErr: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.fvt.Validate(tt.value)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestFieldValueType_String(t *testing.T) {
	assert.Equal(t, "string", String.String())
	assert.Equal(t, "boolean", FieldValueType(Bool).String())
	assert.Equal(t, "integer", FieldValueType(Int).String())
	assert.Equal(t, "string", FieldValueType("").String())
}
