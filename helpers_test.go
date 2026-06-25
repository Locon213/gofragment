package gofragment

import (
	"testing"
)

func TestToString_String(t *testing.T) {
	if got := toString("hello"); got != "hello" {
		t.Errorf("toString(\"hello\") = %q", got)
	}
}

func TestToString_Int(t *testing.T) {
	if got := toString(42); got != "42" {
		t.Errorf("toString(42) = %q, want %q", got, "42")
	}
}

func TestToString_Int64(t *testing.T) {
	if got := toString(int64(9999999999)); got != "9999999999" {
		t.Errorf("toString(int64(9999999999)) = %q, want %q", got, "9999999999")
	}
}

func TestToString_Float64(t *testing.T) {
	if got := toString(3.14); got != "3.14" {
		t.Errorf("toString(3.14) = %q, want %q", got, "3.14")
	}
}

func TestToString_BoolTrue(t *testing.T) {
	if got := toString(true); got != "1" {
		t.Errorf("toString(true) = %q, want %q", got, "1")
	}
}

func TestToString_BoolFalse(t *testing.T) {
	if got := toString(false); got != "0" {
		t.Errorf("toString(false) = %q, want %q", got, "0")
	}
}

func TestToString_Nil(t *testing.T) {
	if got := toString(nil); got != "" {
		t.Errorf("toString(nil) = %q, want %q", got, "")
	}
}

func TestToString_Default(t *testing.T) {
	type custom struct{ X int }
	got := toString(custom{X: 5})
	if got == "" {
		t.Error("toString with custom type should return non-empty")
	}
}

func TestBoolToInt(t *testing.T) {
	if boolToInt(true) != 1 {
		t.Error("boolToInt(true) should be 1")
	}
	if boolToInt(false) != 0 {
		t.Error("boolToInt(false) should be 0")
	}
}

func TestContains_CaseInsensitive(t *testing.T) {
	if !contains("Hello World", "world") {
		t.Error("contains should be case-insensitive")
	}
	if !contains("HELLO", "hello") {
		t.Error("contains should be case-insensitive")
	}
}

func TestContains_NotFound(t *testing.T) {
	if contains("hello", "xyz") {
		t.Error("contains should return false for missing substring")
	}
}

func TestContains_EmptySubstr(t *testing.T) {
	if !contains("hello", "") {
		t.Error("contains with empty substring should return true")
	}
}

func TestToJSONString_Valid(t *testing.T) {
	data := map[string]any{"key": "value"}
	got := toJSONString(data)
	if got != `{"key":"value"}` {
		t.Errorf("toJSONString = %q, want %q", got, `{"key":"value"}`)
	}
}

func TestToJSONString_Nil(t *testing.T) {
	got := toJSONString(nil)
	if got != "null" {
		t.Errorf("toJSONString(nil) = %q, want %q", got, "null")
	}
}

func TestGetRecipient_Found(t *testing.T) {
	result := map[string]any{
		"found": map[string]any{"recipient": "test_recipient"},
	}
	if got := getRecipient(result); got != "test_recipient" {
		t.Errorf("getRecipient = %q, want %q", got, "test_recipient")
	}
}

func TestGetRecipient_NotFound(t *testing.T) {
	result := map[string]any{"found": map[string]any{}}
	if got := getRecipient(result); got != "" {
		t.Errorf("getRecipient = %q, want empty", got)
	}
}

func TestGetRecipient_NoFoundKey(t *testing.T) {
	result := map[string]any{"other": "data"}
	if got := getRecipient(result); got != "" {
		t.Errorf("getRecipient = %q, want empty", got)
	}
}

func TestGetRecipient_FoundNotMap(t *testing.T) {
	result := map[string]any{"found": "not a map"}
	if got := getRecipient(result); got != "" {
		t.Errorf("getRecipient = %q, want empty", got)
	}
}

func TestGetReqID_Present(t *testing.T) {
	result := map[string]any{"req_id": "req_123"}
	if got := getReqID(result); got != "req_123" {
		t.Errorf("getReqID = %q, want %q", got, "req_123")
	}
}

func TestGetReqID_Absent(t *testing.T) {
	result := map[string]any{}
	if got := getReqID(result); got != "" {
		t.Errorf("getReqID = %q, want empty", got)
	}
}

func TestGetReqID_Nil(t *testing.T) {
	result := map[string]any{"req_id": nil}
	if got := getReqID(result); got != "" {
		t.Errorf("getReqID with nil = %q, want empty", got)
	}
}

func TestGetReqID_Numeric(t *testing.T) {
	result := map[string]any{"req_id": 42}
	if got := getReqID(result); got != "42" {
		t.Errorf("getReqID with int = %q, want %q", got, "42")
	}
}

func TestParseRequiredPaymentAmount_Valid(t *testing.T) {
	result := map[string]any{"amount": "1.5"}
	amt := parseRequiredPaymentAmount(result)
	if amt == nil || *amt != 1.5 {
		t.Errorf("expected 1.5, got %v", amt)
	}
}

func TestParseRequiredPaymentAmount_Missing(t *testing.T) {
	result := map[string]any{}
	amt := parseRequiredPaymentAmount(result)
	if amt != nil {
		t.Errorf("expected nil, got %v", *amt)
	}
}

func TestParseRequiredPaymentAmount_Nil(t *testing.T) {
	result := map[string]any{"amount": nil}
	amt := parseRequiredPaymentAmount(result)
	if amt != nil {
		t.Errorf("expected nil, got %v", *amt)
	}
}

func TestParseRequiredPaymentAmount_InvalidNumber(t *testing.T) {
	result := map[string]any{"amount": "not a number"}
	amt := parseRequiredPaymentAmount(result)
	if amt != nil {
		t.Errorf("expected nil for invalid number, got %v", *amt)
	}
}

func TestStateNonce(t *testing.T) {
	n := stateNonce()
	if n == "" {
		t.Error("stateNonce should not be empty")
	}
}

func TestStripPlus(t *testing.T) {
	cases := []struct {
		input    string
		expected string
	}{
		{"+1234567890", "1234567890"},
		{"++123", "123"},
		{"123", "123"},
		{"", ""},
	}
	for _, tc := range cases {
		if got := stripPlus(tc.input); got != tc.expected {
			t.Errorf("stripPlus(%q) = %q, want %q", tc.input, got, tc.expected)
		}
	}
}

func TestMapKeys(t *testing.T) {
	m := map[string]any{"a": 1, "b": 2, "c": 3}
	keys := mapKeys(m)
	if len(keys) != 3 {
		t.Errorf("expected 3 keys, got %d", len(keys))
	}
}

func TestMapKeys_Empty(t *testing.T) {
	keys := mapKeys(map[string]any{})
	if len(keys) != 0 {
		t.Errorf("expected 0 keys, got %d", len(keys))
	}
}
