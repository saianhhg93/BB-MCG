// Creates dashboard admins. Sign-up is closed, so this is the only way to get the first account.
// The auth service owns the password; the database function only adds the user to the admin list.
package deploytool

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/mail"
	"strings"
	"time"
)

const MinAdminPasswordLength = 8

type AdminAccount struct {
	Email    string
	Password string
}

func (a AdminAccount) validate() error {
	parsed, err := mail.ParseAddress(a.Email)
	if err != nil || parsed.Address != a.Email {
		return errors.New("email khong hop le")
	}
	if len(a.Password) < MinAdminPasswordLength {
		return fmt.Errorf("mat khau phai co it nhat %d ky tu", MinAdminPasswordLength)
	}
	return nil
}

func sqlLiteral(value string) string {
	return "'" + strings.ReplaceAll(value, "'", "''") + "'"
}

func EnsureDashboardAdmin(ctx context.Context, opts DBBootstrapOptions, gatewayURL, serviceKey string, account AdminAccount) (bool, error) {
	account.Email = strings.ToLower(strings.TrimSpace(account.Email))
	if err := account.validate(); err != nil {
		return false, err
	}
	opts = normalizeDBBootstrapOptions(opts)

	userID, err := runPSQLQuery(ctx, opts, `select "id" from "auth"."users" where lower("email") = `+sqlLiteral(account.Email))
	if err != nil {
		return false, fmt.Errorf("khong doc duoc danh sach tai khoan: %w", err)
	}
	userID = strings.TrimSpace(userID)

	method, path, created := http.MethodPost, "/auth/v1/admin/users", true
	if userID != "" {
		method, path, created = http.MethodPut, "/auth/v1/admin/users/"+userID, false
	}
	body := map[string]any{"email": account.Email, "password": account.Password, "email_confirm": true}
	if err := callAuthAdmin(ctx, method, strings.TrimRight(gatewayURL, "/")+path, serviceKey, body); err != nil {
		return false, err
	}

	granted, err := runPSQLQuery(ctx, opts, `select "public"."grant_dashboard_admin"(`+sqlLiteral(account.Email)+`)`)
	if err != nil {
		return false, fmt.Errorf("khong cap duoc quyen quan tri: %w", err)
	}
	if strings.TrimSpace(granted) != "t" {
		return false, errors.New("tai khoan chua duoc xac nhan nen khong cap duoc quyen quan tri")
	}
	return created, nil
}

func CountDashboardAdmins(ctx context.Context, opts DBBootstrapOptions) (string, error) {
	out, err := runPSQLQuery(ctx, normalizeDBBootstrapOptions(opts), `select count(*) from "public"."dashboard_admins"`)
	return strings.TrimSpace(out), err
}

func callAuthAdmin(ctx context.Context, method, url, serviceKey string, body map[string]any) error {
	data, err := json.Marshal(body)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, method, url, bytes.NewReader(data))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("apikey", serviceKey)
	req.Header.Set("Authorization", "Bearer "+serviceKey)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("khong ket noi duoc may chu xac thuc: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode >= http.StatusOK && resp.StatusCode < http.StatusMultipleChoices {
		return nil
	}
	detail, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
	return fmt.Errorf("may chu xac thuc tra loi %d: %s", resp.StatusCode, strings.TrimSpace(string(detail)))
}
