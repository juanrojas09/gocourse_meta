package meta

import (
	"strconv"
)

type (
	Metadata struct {
		TotalCount int `json:"total_count"`
		Page       int `json:"page"`
		PerPage    int `json:"per_page"`
		PageCount  int `json:"page_count"`
	}
)

func New(total, page, perPage int, pageLimDef string) (*Metadata, error) {
	if perPage <= 0 {
		var err error
		perPage, err = strconv.Atoi(pageLimDef)
		if err != nil {
			return nil, err
		}

	}

	if page < 1 {
		page = 1
	}

	pageCount := 0
	if total >= 0 {
		pageCount = (total + perPage - 1) / (perPage)
		if page > pageCount {
			page = pageCount
		}
	}
	return &Metadata{
		TotalCount: total,
		Page:       page,
		PerPage:    perPage,
		PageCount:  pageCount,
	}, nil
}

func (p *Metadata) Offset() int {
	return (p.Page - 1) * p.PerPage
}

func (p *Metadata) Limit() int {
	return p.PerPage
}
