// Package pagination is offset pagination with a bounded page size. Fine at
// this scale; switch to cursor pagination for large or infinite lists.
package pagination

// MaxLimit bounds every page size.
const MaxLimit = 100

// Params are the page/limit query parameters. Embed them in an input struct.
type Params struct {
	// Bounded so that Offset cannot overflow.
	Page  int `query:"page" minimum:"1" maximum:"100000" default:"1"`
	Limit int `query:"limit" minimum:"1" maximum:"100" default:"10"`
}

func (p Params) Offset() int { return (p.Page - 1) * p.Limit }

// PaginationMetaResponse describes the page.
type PaginationMetaResponse struct {
	Total      int `json:"total" example:"42"`
	Page       int `json:"page" example:"1"`
	Limit      int `json:"limit" example:"10"`
	TotalPages int `json:"totalPages" example:"5"`
}

// Paginated is a list response: { data, meta }.
type Paginated[T any] struct {
	Data []T                    `json:"data" nullable:"false"`
	Meta PaginationMetaResponse `json:"meta"`
}

func NewPage[T any](items []T, total int, p Params) Paginated[T] {
	if items == nil {
		items = []T{}
	}
	return Paginated[T]{
		Data: items,
		Meta: PaginationMetaResponse{
			Total: total, Page: p.Page, Limit: p.Limit,
			TotalPages: (total + p.Limit - 1) / p.Limit,
		},
	}
}
