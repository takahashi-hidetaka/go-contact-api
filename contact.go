package main

import (
	"errors"
	"net/mail"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

// Contact はお問い合わせ1件分のデータです。
type Contact struct {
	ID        int       `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	Company   string    `json:"company,omitempty"`
	Message   string    `json:"message"`
	CreatedAt time.Time `json:"created_at"`
}

// ValidationErrors は項目ごとの入力エラーです（キー: 項目名、値: メッセージ）。
type ValidationErrors map[string]string

func (v ValidationErrors) Error() string { return "入力内容に誤りがあります" }

// Normalize は前後の空白を取り除きます。
func (c *Contact) Normalize() {
	c.Name = strings.TrimSpace(c.Name)
	c.Email = strings.TrimSpace(c.Email)
	c.Company = strings.TrimSpace(c.Company)
	c.Message = strings.TrimSpace(c.Message)
}

// Validate は入力チェックを行い、問題があれば ValidationErrors を返します。
func (c *Contact) Validate() error {
	errs := ValidationErrors{}

	switch n := utf8.RuneCountInString(c.Name); {
	case n == 0:
		errs["name"] = "お名前は必須です"
	case n > 50:
		errs["name"] = "お名前は50文字以内で入力してください"
	}

	if c.Email == "" {
		errs["email"] = "メールアドレスは必須です"
	} else if addr, err := mail.ParseAddress(c.Email); err != nil || addr.Address != c.Email {
		errs["email"] = "メールアドレスの形式が正しくありません"
	}

	if utf8.RuneCountInString(c.Company) > 100 {
		errs["company"] = "会社名は100文字以内で入力してください"
	}

	switch n := utf8.RuneCountInString(c.Message); {
	case n == 0:
		errs["message"] = "お問い合わせ内容は必須です"
	case n > 2000:
		errs["message"] = "お問い合わせ内容は2000文字以内で入力してください"
	}

	if len(errs) > 0 {
		return errs
	}
	return nil
}

// Store はお問い合わせを保存する先のインターフェースです。
// 本番ではDBなどに差し替えられるようにしています。
type Store interface {
	Save(c Contact) (Contact, error)
	List() ([]Contact, error)
}

// MemoryStore はメモリ上に保存する Store の実装です（複数リクエストから同時に使っても安全）。
type MemoryStore struct {
	mu       sync.Mutex
	nextID   int
	contacts []Contact
	now      func() time.Time
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{nextID: 1, now: time.Now}
}

var ErrNilStore = errors.New("store is nil")

func (s *MemoryStore) Save(c Contact) (Contact, error) {
	if s == nil {
		return Contact{}, ErrNilStore
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	c.ID = s.nextID
	c.CreatedAt = s.now()
	s.nextID++
	s.contacts = append(s.contacts, c)
	return c, nil
}

func (s *MemoryStore) List() ([]Contact, error) {
	if s == nil {
		return nil, ErrNilStore
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]Contact, len(s.contacts))
	copy(out, s.contacts)
	return out, nil
}
