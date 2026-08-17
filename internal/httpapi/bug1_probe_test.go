package httpapi

import (
	"testing"

	"task036-dnscache/internal/dnscache"
)

func TestProbeSingletonTXTValuesEncodedAsArray(t *testing.T) {
	h := New(dnscache.New()).Handler()
	if code, body := doRequest(h, "/put", map[string]any{
		"name": "single.test", "type": "TXT", "ttl": 300, "values": []string{"one"},
	}); code != 200 || body["ok"] != true {
		t.Fatalf("put: code=%d body=%v", code, body)
	}
	code, body := doRequest(h, "/lookup", map[string]any{"name": "single.test", "type": "TXT"})
	if code != 200 {
		t.Fatalf("lookup: code=%d body=%v", code, body)
	}
	values, ok := body["values"].([]any)
	if !ok || len(values) != 1 || values[0] != "one" {
		t.Fatalf("values=%v want [one]", body["values"])
	}
}
