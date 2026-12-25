package catastrogps

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const (
	MaxLogoBytes             = 512 * 1024
	ReportStatusQueued       = "queued"
	ReportStatusRunning      = "running"
	ReportStatusSucceeded    = "succeeded"
	ReportStatusFailed       = "failed"
	defaultReportPollEvery   = 5 * time.Second
	idempotencyKeyBytes      = 16
	maxIdempotencyKeyLength  = 255
	svgSniffBytes            = 1024
	contentTypePNG           = "image/png"
	contentTypeSVG           = "image/svg+xml"
	idempotencyKeyHeaderName = "Idempotency-Key"
)

var ReportLanguages = []string{
	"es", "ca", "gl", "eu", "en", "pt", "fr", "it", "de", "nl", "pl", "cs", "sk", "sl", "hr",
	"hu", "ro", "bg", "el", "sv", "da", "nb", "fi", "is", "et", "lv", "lt", "ga", "mt",
}

var (
	hexColorPattern = regexp.MustCompile(`^#?[0-9a-fA-F]{6}$`)
	pngSignature    = []byte{0x89, 'P', 'N', 'G'}
)

type BrandingRequest struct {
	CompanyName  string `json:"companyName"`
	PrimaryColor string `json:"primaryColor,omitempty"`
	ContactLine  string `json:"contactLine,omitempty"`
	Website      string `json:"website,omitempty"`
}

type BrandingLogo struct {
	SourceFormat string `json:"sourceFormat"`
	Width        int    `json:"width"`
	Height       int    `json:"height"`
	Bytes        int    `json:"bytes"`
	UploadedAt   string `json:"uploadedAt"`
}

type Branding struct {
	CompanyName  string        `json:"companyName"`
	PrimaryColor string        `json:"primaryColor"`
	ContactLine  string        `json:"contactLine"`
	Website      string        `json:"website"`
	Logo         *BrandingLogo `json:"logo"`
	UpdatedAt    string        `json:"updatedAt"`
}

type ReportRequest struct {
	Branding       bool
	Language       string
	Country        string
	IdempotencyKey string
}

type ReportCharge struct {
	Amount   string `json:"amount"`
	Currency string `json:"currency"`
	Status   string `json:"status"`
}

type ReportError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type ReportDownload struct {
	URL       string `json:"url"`
	ExpiresAt string `json:"expiresAt"`
}

type ParcelReport struct {
	ID         string          `json:"id"`
	Status     string          `json:"status"`
	Reference  string          `json:"reference"`
	Country    string          `json:"country,omitempty"`
	Language   string          `json:"language"`
	Branding   bool            `json:"branding"`
	Charge     ReportCharge    `json:"charge"`
	PageCount  int             `json:"pageCount,omitempty"`
	Bytes      int             `json:"bytes,omitempty"`
	Error      *ReportError    `json:"error,omitempty"`
	Download   *ReportDownload `json:"download,omitempty"`
	CreatedAt  string          `json:"createdAt"`
	StartedAt  string          `json:"startedAt,omitempty"`
	FinishedAt string          `json:"finishedAt,omitempty"`
}

func (r ParcelReport) Finished() bool {
	return r.Status != ReportStatusQueued && r.Status != ReportStatusRunning
}

type ParcelReportPage struct {
	Items      []ParcelReport `json:"items"`
	NextCursor string         `json:"nextCursor,omitempty"`
}

func LogoContentType(data []byte) (string, error) {
	if bytes.HasPrefix(data, pngSignature) {
		return contentTypePNG, nil
	}
	head := data
	if len(head) > svgSniffBytes {
		head = head[:svgSniffBytes]
	}
	if bytes.Contains(head, []byte("<svg")) {
		return contentTypeSVG, nil
	}
	return "", errors.New("catastrogps: logo must be a PNG or an SVG")
}

func (c *Client) GetBranding(ctx context.Context) (*Branding, error) {
	return call[Branding](ctx, c, http.MethodGet, "/v1/branding", nil, nil)
}

func (c *Client) SetBranding(ctx context.Context, branding BrandingRequest) (*Branding, error) {
	branding.CompanyName = strings.TrimSpace(branding.CompanyName)
	if branding.CompanyName == "" {
		return nil, errors.New("catastrogps: company name must not be empty")
	}
	if branding.PrimaryColor != "" && !hexColorPattern.MatchString(strings.TrimSpace(branding.PrimaryColor)) {
		return nil, errors.New("catastrogps: primary colour must be a hex colour like #0F766E")
	}
	return call[Branding](ctx, c, http.MethodPut, "/v1/branding", nil, branding)
}

func (c *Client) UploadLogo(ctx context.Context, data []byte, contentType string) (*Branding, error) {
	if len(data) == 0 {
		return nil, errors.New("catastrogps: logo must not be empty")
	}
	if len(data) > MaxLogoBytes {
		return nil, errors.New("catastrogps: logo must be at most 512 KB")
	}
	if contentType == "" {
		detected, err := LogoContentType(data)
		if err != nil {
			return nil, err
		}
		contentType = detected
	}
	resp, err := c.do(ctx, request{method: http.MethodPut, path: "/v1/branding/logo", binary: data,
		contentType: contentType})
	if err != nil {
		return nil, err
	}
	var out Branding
	if err := decodeData(resp.body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) DeleteLogo(ctx context.Context) (*Branding, error) {
	return call[Branding](ctx, c, http.MethodDelete, "/v1/branding/logo", nil, nil)
}

func newIdempotencyKey() string {
	buf := make([]byte, idempotencyKeyBytes)
	if _, err := rand.Read(buf); err != nil {
		return "cgps-" + strconv.FormatInt(time.Now().UnixNano(), 36)
	}
	return hex.EncodeToString(buf)
}

func validIdempotencyKey(key string) bool {
	if key == "" || len(key) > maxIdempotencyKeyLength {
		return false
	}
	for i := 0; i < len(key); i++ {
		if key[i] < '!' || key[i] > '~' {
			return false
		}
	}
	return true
}

func validReportLanguage(language string) bool {
	for _, known := range ReportLanguages {
		if language == known {
			return true
		}
	}
	return false
}

func (c *Client) CreateReport(ctx context.Context, reference string, req ReportRequest) (*ParcelReport, error) {
	ref := strings.TrimSpace(reference)
	if ref == "" {
		return nil, errors.New("catastrogps: reference must not be empty")
	}
	if req.Language != "" && !validReportLanguage(req.Language) {
		return nil, fmt.Errorf("catastrogps: language must be one of %s", strings.Join(ReportLanguages, ", "))
	}
	key := req.IdempotencyKey
	if key == "" {
		key = newIdempotencyKey()
	}
	if !validIdempotencyKey(key) {
		return nil, errors.New("catastrogps: idempotency key must be 1 to 255 visible ASCII characters")
	}
	body := map[string]any{"branding": req.Branding}
	if req.Language != "" {
		body["language"] = req.Language
	}
	if req.Country != "" {
		body["country"] = strings.ToUpper(strings.TrimSpace(req.Country))
	}
	resp, err := c.do(ctx, request{method: http.MethodPost, path: "/v1/parcels/" + url.PathEscape(ref) + "/report",
		body: body, headers: map[string]string{idempotencyKeyHeaderName: key}})
	if err != nil {
		return nil, err
	}
	var out ParcelReport
	if err := decodeData(resp.body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) GetReport(ctx context.Context, id string) (*ParcelReport, error) {
	return callID[ParcelReport](ctx, c, http.MethodGet, "/v1/reports", id, "report", "", nil, nil)
}

func (c *Client) ListReports(ctx context.Context, cursor string, limit int) (*ParcelReportPage, error) {
	query := url.Values{}
	if cursor != "" {
		query.Set("cursor", cursor)
	}
	if limit > 0 {
		query.Set("limit", strconv.Itoa(limit))
	}
	return call[ParcelReportPage](ctx, c, http.MethodGet, "/v1/reports", query, nil)
}

func (c *Client) WaitReport(ctx context.Context, id string, every time.Duration) (*ParcelReport, error) {
	if every <= 0 {
		every = defaultReportPollEvery
	}
	for {
		report, err := c.GetReport(ctx, id)
		if err != nil {
			return nil, err
		}
		if report.Finished() {
			return report, nil
		}
		if err := c.sleep(ctx, every); err != nil {
			return nil, err
		}
	}
}
