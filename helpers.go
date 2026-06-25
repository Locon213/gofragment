package gofragment

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"strconv"
	"strings"
	"time"
)

func stateNonce() string {
	return strconv.Itoa(100000000 + rand.Intn(2147483647-100000000))
}

func getRecipient(result map[string]any) string {
	found, ok := result["found"].(map[string]any)
	if !ok {
		return ""
	}
	recipient, _ := found["recipient"].(string)
	return recipient
}

func getReqID(result map[string]any) string {
	if reqID, ok := result["req_id"]; ok && reqID != nil {
		return toString(reqID)
	}
	return ""
}

func parseRequiredPaymentAmount(result map[string]any) *float64 {
	rawAmount, ok := result["amount"]
	if !ok || rawAmount == nil {
		return nil
	}
	f, err := strconv.ParseFloat(toString(rawAmount), 64)
	if err != nil {
		return nil
	}
	return &f
}

func toJSONString(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		return "{}"
	}
	return string(b)
}

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

func contains(s, substr string) bool {
	return strings.Contains(strings.ToLower(s), strings.ToLower(substr))
}

func toString(v any) string {
	switch val := v.(type) {
	case string:
		return val
	case int:
		return strconv.Itoa(val)
	case int64:
		return strconv.FormatInt(val, 10)
	case float64:
		return strconv.FormatFloat(val, 'f', -1, 64)
	case bool:
		if val {
			return "1"
		}
		return "0"
	case nil:
		return ""
	default:
		return fmt.Sprint(v)
	}
}

func init() {
	rand.Seed(time.Now().UnixNano())
}
