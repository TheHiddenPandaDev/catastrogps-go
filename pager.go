package catastrogps

import "context"

type Pager[P any] struct {
	fetch  func(ctx context.Context, cursor string) (*P, error)
	next   func(page *P) string
	cursor string
	page   *P
	err    error
	done   bool
}

func newPager[P any](cursor string, fetch func(ctx context.Context, cursor string) (*P, error),
	next func(page *P) string) *Pager[P] {
	return &Pager[P]{fetch: fetch, next: next, cursor: cursor}
}

func (p *Pager[P]) Next(ctx context.Context) bool {
	if p.done {
		return false
	}
	p.page, p.err = p.fetch(ctx, p.cursor)
	if p.err != nil {
		p.done = true
		return false
	}
	p.cursor = p.next(p.page)
	p.done = p.cursor == ""
	return true
}

func (p *Pager[P]) Page() *P {
	return p.page
}

func (p *Pager[P]) Err() error {
	return p.err
}
