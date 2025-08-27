package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"abc/assert" // adjust import path
	"abc/database"
	"abc/lib"

	_ "github.com/lib/pq"
)

func TestMain(t *testing.T) {
	database.Init()
}

func TestCreateAccount(t *testing.T) {
	body := `{"owner_id": "bob", "open_date": "2025-08-27", "balance": 1000}`
	req := httptest.NewRequest(http.MethodPost, "/create-account", bytes.NewBufferString(body))
	w := httptest.NewRecorder()

	ex := safeCall(w, func() {
		CreateAccount(w, req, "")
	})

	resp := w.Result()
	defer resp.Body.Close()

	assert.Ok(t, ex, "create-account failed")
	assert.Equal(t, 202, resp.StatusCode, "status code mismatch")

	// 4️⃣ Read and parse response body
	var data map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		t.Fatalf("failed to decode response JSON: %v", err)
	}

	// 5️⃣ Check expected JSON fields
	assert.Equal(t, "bob", data["owner_id"], "owner_id mismatch")
	assert.Equal(t, float64(1000), toFloat(data["balance"]), "balance mismatch") // JSON numbers decode as float64
	assert.Equal(t, "2025-08-27", data["open_date"], "open_date mismatch")

	acct := lib.Str(data["account_number"])
	assert.Equal(t, len(acct), 10, "wrong acct number")

	id := toIntt(data["account_id"])
	assert.True(t, id > 0, "invalid account_id")

}

func TestCreateAccountNoOwner(t *testing.T) {
	body := `{"owner_id": "", "open_date": "2025-08-27", "balance": 1000}`
	req := httptest.NewRequest(http.MethodPost, "/create-account", bytes.NewBufferString(body))
	w := httptest.NewRecorder()

	ex := safeCall(w, func() {
		CreateAccount(w, req, "")
	})
	assert.Panic(t, ex, "failed no owner")
	assert.Equal(t, 400, w.Result().StatusCode, "status code mismatch")
}

// safeCall() catches panic and returns the error object thrown
func safeCall(w http.ResponseWriter, fun func()) any {
	ex := assert.SafeCall(fun)
	if ex != nil {
		HandleError(w, ex)
	}
	return ex
}

func toIntt(text any) int {
	return int(toFloat(text))
}

func toFloat(text any) float64 {
	return lib.ToFloat(lib.Str(text))
}
