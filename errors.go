package catastrogps

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"
)

var (
	ErrAuthentication      = errors.New("catastrogps: authentication failed")
	ErrForbidden           = errors.New("catastrogps: forbidden")
	ErrPlanRequired        = errors.New("catastrogps: the key's plan does not include this endpoint")
	ErrPlanLimit           = errors.New("catastrogps: plan limit reached for this month")
	ErrInsufficientBalance = errors.New("catastrogps: the prepaid API balance does not cover this item")
	ErrNotFound            = errors.New("catastrogps: not found")
	ErrValidation          = errors.New("catastrogps: invalid request")
	ErrCoverage            = errors.New("catastrogps: not covered")
	ErrPlaceName           = errors.New("catastrogps: place name, not a reference")
	ErrAmbiguous           = errors.New("catastrogps: ambiguous reference")
	ErrQuotaExceeded       = errors.New("catastrogps: monthly quota and prepaid balance used up")
	ErrRateLimited         = errors.New("catastrogps: rate limited")
	ErrServiceUnavailable  = errors.New("catastrogps: official source unavailable")
	ErrServer              = errors.New("catastrogps: server error")
	ErrTimeout             = errors.New("catastrogps: timeout")
	ErrNetwork             = errors.New("catastrogps: network error")
	ErrAPI                 = errors.New("catastrogps: API error")
)

type APIError struct {
	StatusCode int
	Code       string
	Message    string
	Details    json.RawMessage
	RetryAfter time.Duration
	Quota      *Quota

	kind  error
	cause error
}

func (e *APIError) Error() string {
	switch {
	case e.Code != "" && e.StatusCode > 0:
		return fmt.Sprintf("catastrogps: %s: %s (HTTP %d)", e.Code, e.Message, e.StatusCode)
	case e.StatusCode > 0:
		return fmt.Sprintf("catastrogps: %s (HTTP %d)", e.Message, e.StatusCode)
	default:
		return "catastrogps: " + e.Message
	}
}

func (e *APIError) Is(target error) bool {
	if target == e.kind {
		return true
	}
	if e.kind == ErrPlanRequired && target == ErrForbidden {
		return true
	}
	return e.kind == ErrPlaceName && target == ErrValidation
}

func (e *APIError) Unwrap() error {
	return e.cause
}

type AmbiguousCandidate struct {
	Country    string  `json:"country"`
	Confidence float64 `json:"confidence"`
	Supported  bool    `json:"supported"`
}

type PlaceLocation struct {
	Query        string  `json:"query"`
	Place        string  `json:"place"`
	ParcelNumber string  `json:"parcelNumber,omitempty"`
	Lat          float64 `json:"-"`
	Lng          float64 `json:"-"`
	Address      string  `json:"-"`
	Label        string  `json:"-"`
	Located      bool    `json:"-"`
}

type errorDetails struct {
	Country            string               `json:"country"`
	Reference          string               `json:"reference"`
	Feature            string               `json:"feature"`
	SupportedCountries []string             `json:"supportedCountries"`
	Candidates         []AmbiguousCandidate `json:"candidates"`
	Query              string               `json:"query"`
	Place              string               `json:"place"`
	ParcelNumber       string               `json:"parcelNumber"`
	Options            []string             `json:"options"`
	SimilarAddresses   []AddressCandidate   `json:"similarAddresses"`
	Location           *struct {
		Lat     float64 `json:"latitude"`
		Lng     float64 `json:"longitude"`
		Address string  `json:"address"`
		Label   string  `json:"label"`
	} `json:"location"`
}

func (e *APIError) details() errorDetails {
	var d errorDetails
	if len(e.Details) > 0 {
		_ = json.Unmarshal(e.Details, &d)
	}
	return d
}

func (e *APIError) Candidates() []AmbiguousCandidate {
	return e.details().Candidates
}

func (e *APIError) SupportedCountries() []string {
	return e.details().SupportedCountries
}

func (e *APIError) Country() string {
	return e.details().Country
}

func (e *APIError) Feature() string {
	return e.details().Feature
}

func (e *APIError) Options() []string {
	return e.details().Options
}

func (e *APIError) SimilarAddresses() []AddressCandidate {
	return e.details().SimilarAddresses
}

func (e *APIError) PlaceLocation() *PlaceLocation {
	if e.kind != ErrPlaceName {
		return nil
	}
	d := e.details()
	loc := &PlaceLocation{Query: d.Query, Place: d.Place, ParcelNumber: d.ParcelNumber}
	if d.Location != nil {
		loc.Lat, loc.Lng, loc.Address, loc.Label, loc.Located = d.Location.Lat, d.Location.Lng, d.Location.Address, d.Location.Label, true
	}
	return loc
}

type errorBody struct {
	Code    string          `json:"code"`
	Message string          `json:"message"`
	Error   string          `json:"error"`
	Details json.RawMessage `json:"details"`
	Data    json.RawMessage `json:"data"`
}

func errorFromResponse(status int, payload []byte, retryAfter time.Duration, quota *Quota) *APIError {
	var body errorBody
	_ = json.Unmarshal(payload, &body)
	message := body.Message
	if message == "" {
		message = body.Error
	}
	if message == "" {
		message = http.StatusText(status)
	}
	if message == "" {
		message = fmt.Sprintf("HTTP %d", status)
	}
	details := body.Details
	if len(details) == 0 || string(details) == "null" {
		details = body.Data
	}
	if string(details) == "null" {
		details = nil
	}
	return &APIError{
		StatusCode: status,
		Code:       body.Code,
		Message:    message,
		Details:    details,
		RetryAfter: retryAfter,
		Quota:      quota,
		kind:       classify(status, body.Code),
	}
}

func classify(status int, code string) error {
	switch code {
	case "CNV_AMBIGUOUS":
		return ErrAmbiguous
	case "CNV_COVERAGE":
		return ErrCoverage
	case "CNV_PLACE_NAME":
		return ErrPlaceName
	case "KEY_AUTH_004":
		return ErrQuotaExceeded
	case "KEY_PLAN_001":
		return ErrPlanRequired
	case "KEY_LAYER_001", "BAT_015":
		return ErrPlanLimit
	case "KEY_BAL_001":
		return ErrInsufficientBalance
	case "KEY_RATE_001", "KEY_RATE_002", "RATE_LIMIT_EXCEEDED":
		return ErrRateLimited
	}
	switch {
	case status == http.StatusMultipleChoices:
		return ErrAmbiguous
	case status == http.StatusPaymentRequired:
		return ErrInsufficientBalance
	case status == http.StatusTooManyRequests:
		return ErrRateLimited
	case status == http.StatusUnauthorized:
		return ErrAuthentication
	case status == http.StatusForbidden:
		return ErrForbidden
	case status == http.StatusNotFound:
		return ErrNotFound
	case status == http.StatusBadRequest || status == http.StatusUnprocessableEntity:
		return ErrValidation
	case status == http.StatusServiceUnavailable:
		return ErrServiceUnavailable
	case status >= 500:
		return ErrServer
	}
	return ErrAPI
}
