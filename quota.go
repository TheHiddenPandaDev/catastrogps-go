package catastrogps

import (
	"net/http"
	"strconv"
	"strings"
)

type Quota struct {
	Plan      string
	Limit     *int
	Remaining *int
	ResetsAt  string
	Overage   *Overage
	RateLimit *RateLimit
	FincaCap  *FincaCap
}

type Overage struct {
	Enabled        bool
	BalanceEUR     float64
	UnitPriceEUR   float64
	RemainingUnits int
}

type RateLimit struct {
	Limit        int
	Remaining    int
	ResetSeconds int
}

type FincaCap struct {
	Cap  int
	Used int
}

func readQuota(h http.Header) *Quota {
	q := &Quota{
		Plan:      h.Get("X-Quota-Tier"),
		Limit:     intHeader(h, "X-Quota-Limit"),
		Remaining: intHeader(h, "X-Quota-Remaining"),
		ResetsAt:  h.Get("X-Quota-Reset"),
	}
	found := q.Plan != "" || q.Limit != nil || q.Remaining != nil || q.ResetsAt != ""

	if strings.EqualFold(h.Get("X-Quota-Overage"), "on") {
		q.Overage = &Overage{
			Enabled:        true,
			BalanceEUR:     floatHeader(h, "X-Quota-Balance"),
			UnitPriceEUR:   floatHeader(h, "X-Quota-Overage-Unit-Price"),
			RemainingUnits: valueOr(intHeader(h, "X-Quota-Overage-Remaining")),
		}
		found = true
	}
	if limit := intHeader(h, "X-RateLimit-Limit"); limit != nil {
		q.RateLimit = &RateLimit{
			Limit:        *limit,
			Remaining:    valueOr(intHeader(h, "X-RateLimit-Remaining")),
			ResetSeconds: valueOr(intHeader(h, "X-RateLimit-Reset")),
		}
		found = true
	}
	if limit := intHeader(h, "X-Quota-Finca-Cap"); limit != nil {
		q.FincaCap = &FincaCap{Cap: *limit, Used: valueOr(intHeader(h, "X-Quota-Finca-Cap-Used"))}
		found = true
	}
	if !found {
		return nil
	}
	return q
}

func intHeader(h http.Header, name string) *int {
	raw := strings.TrimSpace(h.Get(name))
	if raw == "" {
		return nil
	}
	v, err := strconv.Atoi(raw)
	if err != nil {
		return nil
	}
	return &v
}

func floatHeader(h http.Header, name string) float64 {
	v, err := strconv.ParseFloat(strings.TrimSpace(h.Get(name)), 64)
	if err != nil {
		return 0
	}
	return v
}

func valueOr(v *int) int {
	if v == nil {
		return 0
	}
	return *v
}
