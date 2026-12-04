package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func newTestServer() *Server {
	return NewServer(NewMemoryStore(), "secret", NewRateLimiter(3, time.Minute))
}

func TestValidate(t *testing.T) {
	tests := []struct {
		name    string
		in      Contact
		wantErr []string
	}{
		{"正常", Contact{Name: "高橋", Email: "test@example.com", Message: "HP制作の相談です"}, nil},
		{"必須項目なし", Contact{}, []string{"name", "email", "message"}},
		{"メール形式エラー", Contact{Name: "高橋", Email: "not-an-email", Message: "x"}, []string{"email"}},
		{"名前が長すぎる", Contact{Name: strings.Repeat("あ", 51), Email: "a@example.com", Message: "x"}, []string{"name"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.in.Validate()
			if tt.wantErr == nil {
				if err != nil {
					t.Fatalf("エラーなしを期待しましたが %v", err)
				}
				return
			}
			verrs, ok := err.(ValidationErrors)
			if !ok {
				t.Fatalf("ValidationErrors を期待しましたが %T", err)
			}
			for _, f := range tt.wantErr {
				if _, ok := verrs[f]; !ok {
					t.Errorf("項目 %q のエラーがありません: %v", f, verrs)
				}
			}
		})
	}
}

func TestCreateContact(t *testing.T) {
	h := newTestServer().Routes()

	body := `{"name":" 高橋 ","email":"test@example.com","message":"見積もりをお願いします"}`
	req := httptest.NewRequest(http.MethodPost, "/api/contact", strings.NewReader(body))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body)
	}
	var got Contact
	if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
		t.Fatal(err)
	}
	if got.ID != 1 || got.Name != "高橋" {
		t.Errorf("想定外の内容: %+v", got)
	}
}

func TestCreateContactErrors(t *testing.T) {
	h := newTestServer().Routes()
	tests := []struct {
		name string
		body string
		want int
	}{
		{"JSONでない", `name=taro`, http.StatusBadRequest},
		{"未知の項目", `{"name":"a","email":"a@example.com","message":"x","admin":true}`, http.StatusBadRequest},
		{"入力エラー", `{"name":"","email":"bad","message":""}`, http.StatusUnprocessableEntity},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/api/contact", strings.NewReader(tt.body))
			req.RemoteAddr = "10.0.0." + tt.name + ":1234" // テストごとに別IP扱い
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			if rec.Code != tt.want {
				t.Errorf("status = %d, want %d", rec.Code, tt.want)
			}
		})
	}
}

func TestRateLimit(t *testing.T) {
	h := newTestServer().Routes()
	body := `{"name":"a","email":"a@example.com","message":"x"}`
	var last int
	for i := 0; i < 4; i++ {
		req := httptest.NewRequest(http.MethodPost, "/api/contact", strings.NewReader(body))
		req.RemoteAddr = "192.0.2.1:5555"
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		last = rec.Code
	}
	if last != http.StatusTooManyRequests {
		t.Errorf("4回目は429を期待しましたが %d", last)
	}
}

func TestListContactsAuth(t *testing.T) {
	h := newTestServer().Routes()

	req := httptest.NewRequest(http.MethodGet, "/api/contacts", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Errorf("トークンなし: status = %d", rec.Code)
	}

	req = httptest.NewRequest(http.MethodGet, "/api/contacts", nil)
	req.Header.Set("Authorization", "Bearer secret")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Errorf("トークンあり: status = %d", rec.Code)
	}
}
