package routes_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"gotest/internal/character"
	"gotest/internal/combat"
	"gotest/internal/merchant"
)

const saleBody = `{"character_id":10,"item_id":"9007199254740994","expected_price":"9223372036854775807","request_id":"sale:test"}`

func TestMerchantSalePreservesExactIntegers(t *testing.T) {
	tc := contractCase{method: "POST", path: "/api/merchant/sell", body: saleBody}
	server := contractServer(t, tc)
	_, body := contractExchange(t, server, contractRequest(t, server, tc), 200)
	var got map[string]any
	if err := json.Unmarshal(body, &got); err != nil {
		t.Fatal(err)
	}
	for key, want := range map[string]any{"sale_id": "9007199254740993", "item_id": "9007199254740994", "price_credits": "9223372036854775807", "balance_after": "9223372036854775807", "character_id": float64(10), "replayed": true} {
		if got[key] != want {
			t.Errorf("%s = %v, want %v", key, got[key], want)
		}
	}
}

func TestMerchantSaleRejectsInvalidCommand(t *testing.T) {
	cases := []struct{ name, body string }{
		{"unknown key", strings.TrimSuffix(saleBody, "}") + `,"user_id":2}`},
		{"missing request", strings.Replace(saleBody, `"sale:test"`, `""`, 1)},
		{"invalid request", strings.Replace(saleBody, `"sale:test"`, `"bad key"`, 1)},
		{"invalid character", strings.Replace(saleBody, `"character_id":10`, `"character_id":0`, 1)},
		{"overflow character", strings.Replace(saleBody, `"character_id":10`, `"character_id":2147483648`, 1)},
	}
	for _, field := range []string{"item_id", "expected_price"} {
		for _, value := range []any{"0", "-1", "01", "+1", "1.0", "1e2", " 1", "1 ", "9223372036854775808", "", 1, nil} {
			var payload map[string]any
			_ = json.Unmarshal([]byte(saleBody), &payload)
			payload[field] = value
			body, _ := json.Marshal(payload)
			cases = append(cases, struct{ name, body string }{fmt.Sprintf("%s:%v", field, value), string(body)})
		}
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := contractCase{method: "POST", path: "/api/merchant/sell", body: tc.body}
			server := contractServer(t, c)
			_, body := contractExchange(t, server, contractRequest(t, server, c), 400)
			want := "invalid_request"
			if tc.name == "unknown key" || tc.name == "item_id:1" || tc.name == "expected_price:1" {
				want = "invalid_json"
			}
			if !strings.Contains(string(body), `"code":"`+want+`"`) {
				t.Fatal(string(body))
			}
		})
	}
}

func TestMerchantSaleMapsDomainAndSecurityErrors(t *testing.T) {
	for _, tc := range []struct {
		name    string
		err     error
		status  int
		code    string
		headers http.Header
	}{
		{"unavailable item", merchant.ErrItemUnavailable, 404, "sale_item_unavailable", nil},
		{"equipped item", merchant.ErrItemEquipped, 409, "sale_item_equipped", nil},
		{"changed command", merchant.ErrSaleConflict, 409, "sale_conflict", nil},
		{"changed price", merchant.ErrPriceChanged, 409, "price_changed", nil},
		{"merchant unavailable", merchant.ErrUnavailable, 404, "merchant_unavailable", nil},
		{"in battle", combat.ErrInBattle, 409, "character_in_battle", nil},
		{"changed character", character.ErrSelectionChanged, 409, "character_changed", nil},
		{"no selected character", character.ErrSelectionRequired, 409, "character_required", nil},
		{"wrong account", nil, 409, "account_changed", http.Header{"X-Account-ID": {"2"}}},
		{"cross origin", nil, 403, "origin_forbidden", http.Header{"Origin": {"https://evil.example"}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := contractCase{method: "POST", path: "/api/merchant/sell", body: saleBody, headers: tc.headers}
			if tc.err != nil {
				c.characterErr = fmt.Errorf("wrapped: %w", tc.err)
			}
			server := contractServer(t, c)
			_, body := contractExchange(t, server, contractRequest(t, server, c), tc.status)
			if !strings.Contains(string(body), `"code":"`+tc.code+`"`) {
				t.Fatal(string(body))
			}
		})
	}
}
