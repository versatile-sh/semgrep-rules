package fixture

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"log/slog"
	"math"
	"net/http"
	"os/exec"
	"strings"
	"time"

	"gorm.io/gorm"
)

type client struct{ APIKey string }

func credentials() client {
	// ruleid: hardcoded-credential-go
	apiToken := "AAAA1111AAAA2222AAAA3333"
	// ok: hardcoded-credential-go
	tokenHeader := "Authorization"
	_ = tokenHeader
	// ok: hardcoded-credential-go
	unitTokensCacheRead := "tokens.cache_read"
	_ = unitTokensCacheRead
	// ok: hardcoded-credential-go
	adminCredentialScopes := "adminCredential.Scopes"
	_ = adminCredentialScopes
	// ok: hardcoded-credential-go
	secretKeyField := "client_secret_value_name"
	_ = secretKeyField
	// ok: hardcoded-credential-go
	credentialOAuth2ClientCredentials := "oauth2_client_credentials"
	_ = credentialOAuth2ClientCredentials
	// ruleid: hardcoded-credential-go
	sessionSecret := "9f86d081884c7d659a2feaa0c55ad015"
	_ = sessionSecret
	// ok: hardcoded-credential-go
	tokenPath := "/etc/kubernetes/pki/token2"
	_ = tokenPath
	// ok: hardcoded-credential-go
	secretAlphabet := "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	_ = secretAlphabet
	_ = apiToken
	// ruleid: hardcoded-credential-go
	return client{APIKey: "BBBB1111BBBB2222BBBB3333"}
}

func run(name string) {
	// ruleid: shell-string-exec-go
	_ = exec.Command("sh", "-c", "ls "+name).Run()
	// ok: shell-string-exec-go
	_ = exec.Command("sh", "-c", "ls -la").Run()
	// ok: shell-string-exec-go
	_ = exec.Command("ls", name).Run()
}

func handle(w http.ResponseWriter, r *http.Request) {
	// ruleid: logged-request-secrets-go
	slog.Info("request", "headers", r.Header)
	// ruleid: logged-request-secrets-go
	log.Printf("auth %s", r.Header.Get("Authorization"))
	// ok: logged-request-secrets-go
	slog.Info("request", "path", r.URL.Path)
}

var errNotFound = errors.New("widget not found")

type widgetError struct {
	Code   int
	Detail string
	Cause  error
}

func (e *widgetError) Error() string { return e.Detail }

func classify(err error) int {
	// ruleid: error-classified-by-text-go
	if strings.Contains(err.Error(), "duplicate key") {
		return 1
	}
	// ruleid: error-classified-by-text-go
	if strings.HasPrefix(strings.ToLower(err.Error()), "not found") {
		return 2
	}
	// ruleid: error-classified-by-text-go
	if err.Error() == "record not found" {
		return 3
	}
	// ok: error-classified-by-text-go
	if errors.Is(err, errNotFound) {
		return 4
	}
	var target *widgetError
	// ok: error-classified-by-text-go
	if errors.As(err, &target) && target.Code == 5 {
		return 5
	}
	// ok: error-classified-by-text-go
	if strings.Contains(target.Detail, "x") {
		return 6
	}
	return 0
}

var (
	errConflict = errors.New("widget conflict")
	errTimeout  = errors.New("widget timeout")
	errClosed   = errors.New("widget store closed")
)

func NewInternalError(code int, msg string) error { return &widgetError{Code: code, Detail: msg} }

func load(err error) error {
	if err == nil {
		return nil
	}
	switch {
	case errors.Is(err, errNotFound):
		// ruleid: error-message-from-cause-go
		return errors.New(err.Error())
	case errors.Is(err, errConflict):
		// ruleid: error-message-from-cause-go
		return fmt.Errorf("load widget: %s", err.Error())
	case errors.Is(err, errTimeout):
		// ruleid: error-message-from-cause-go
		return NewInternalError(500, err.Error())
	case errors.Is(err, errClosed):
		// ruleid: error-message-from-cause-go
		return &widgetError{Code: 7, Detail: err.Error()}
	}
	// ok: error-message-from-cause-go
	return fmt.Errorf("load widget: %w", err)
}

func loadStable(err error) error {
	// ok: error-message-from-cause-go
	return &widgetError{Code: 7, Detail: "widget unavailable", Cause: err}
}

type widget struct {
	ID   int64
	Name string
}

func page(db *gorm.DB, status string, offset int) ([]widget, error) {
	var items []widget
	// ruleid: gorm-limit-without-order-go
	err := db.Where("status = ?", status).Limit(20).Offset(offset).Find(&items).Error
	if err != nil {
		return nil, err
	}
	var latest widget
	// ruleid: gorm-limit-without-order-go
	err = db.Where("status = ?", status).Take(&latest).Error
	if err != nil {
		return nil, err
	}
	// ok: gorm-limit-without-order-go
	err = db.Where("status = ?", status).Order("id").Limit(20).Offset(offset).Find(&items).Error
	if err != nil {
		return nil, err
	}
	// ok: gorm-limit-without-order-go
	err = db.Where("status = ?", status).First(&latest).Error
	if err != nil {
		return nil, err
	}
	// ok: gorm-limit-without-order-go
	err = db.Where("id = ?", latest.ID).Take(&latest).Error
	return items, err
}

const (
	// ruleid: gorm-limit-without-order-go
	pageQuery = `SELECT id, name FROM widgets WHERE status = $1 LIMIT 20 OFFSET $2`
	// ok: gorm-limit-without-order-go
	orderedPageQuery = `SELECT id, name FROM widgets WHERE status = $1 ORDER BY id LIMIT 20 OFFSET $2`
	// ok: gorm-limit-without-order-go
	existsQuery = "SELECT 1 FROM widgets WHERE status = $1 LIMIT 1"
)

func patch(raw []byte) ([]byte, error) {
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		return nil, err
	}
	doc["revision"] = 2
	// ruleid: json-roundtrip-through-map-go
	return json.Marshal(doc)
}

func copyDoc(raw []byte) ([]byte, error) {
	doc := map[string]interface{}{}
	err := json.Unmarshal(raw, &doc)
	if err != nil {
		return nil, err
	}
	// ruleid: json-roundtrip-through-map-go
	out, err := json.Marshal(doc)
	return out, err
}

func patchRaw(raw []byte) ([]byte, error) {
	var doc map[string]json.RawMessage
	if err := json.Unmarshal(raw, &doc); err != nil {
		return nil, err
	}
	doc["revision"] = json.RawMessage("2")
	// ok: json-roundtrip-through-map-go
	return json.Marshal(doc)
}

func build() ([]byte, error) {
	doc := map[string]any{"revision": 2}
	// ok: json-roundtrip-through-map-go
	return json.Marshal(doc)
}

func fee(amount float64, rate float64) float64 {
	// ruleid: ceil-of-scaled-float-go
	cents := math.Ceil(amount * rate * 100)
	// ruleid: ceil-of-scaled-float-go
	return math.Round(100*cents) / 100
}

func feeMinor(amountCents int64, rateBasisPoints int64) int64 {
	// ok: ceil-of-scaled-float-go
	return (amountCents*rateBasisPoints + 9999) / 10000
}

func pages(total, size int) int {
	// ok: ceil-of-scaled-float-go
	return int(math.Ceil(float64(total) / float64(size)))
}

func ping(ctx context.Context) error { return ctx.Err() }

func fetchWithRetry(ctx context.Context, attempts int) error {
	for i := 0; i < attempts; i++ {
		if err := ping(ctx); err == nil {
			return nil
		}
		// ruleid: retry-sleep-without-context-go
		time.Sleep(time.Duration(i) * time.Second)
	}
	return errTimeout
}

func (w *widgetError) poll(ctx context.Context) error {
	for {
		if ping(ctx) == nil {
			return nil
		}
		// ruleid: retry-sleep-without-context-go
		time.Sleep(time.Second)
	}
}

func fetchWithRetryCtx(ctx context.Context, attempts int) error {
	timer := time.NewTimer(time.Second)
	defer timer.Stop()
	for i := 0; i < attempts; i++ {
		if err := ping(ctx); err == nil {
			return nil
		}
		// ok: retry-sleep-without-context-go
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-timer.C:
			timer.Reset(time.Second)
		}
	}
	return errTimeout
}

func warmUp() {
	for i := 0; i < 3; i++ {
		// ok: retry-sleep-without-context-go
		time.Sleep(time.Millisecond)
	}
}

type widgetCache struct{}

func (c *widgetCache) Save(w *widget) {}

type widgetStore struct{ db *gorm.DB }

func (s *widgetStore) rename(ctx context.Context, w *widget, name string) error {
	w.Name = name
	// ruleid: gorm-save-soft-delete-go
	if err := s.db.WithContext(ctx).Save(w).Error; err != nil {
		return err
	}
	// ruleid: gorm-save-soft-delete-go
	return s.db.Save(w).Error
}

func (s *widgetStore) renameExplicit(ctx context.Context, id int64, name string) error {
	// ok: gorm-save-soft-delete-go
	return s.db.WithContext(ctx).Model(&widget{}).Where("id = ?", id).Updates(map[string]any{"name": name}).Error
}

func (s *widgetStore) keep(cache *widgetCache, w *widget) {
	// ok: gorm-save-soft-delete-go
	cache.Save(w)
	dbCache := cache
	// ok: gorm-save-soft-delete-go
	dbCache.Save(w)
}
