package model

type WebResponse[T any] struct {
	Data   T      `json:"data,omitempty"`
	Errors string `json:"errors,omitempty"`
}

type WebResponsePaged[T any] struct {
	Data   T      `json:"data"`
	Paging Paging `json:"paging"`
	Errors string `json:"errors,omitempty"`
}

type Paging struct {
	Page      int   `json:"page"`
	Limit     int   `json:"limit"`
	Total     int64 `json:"total"`
	TotalPage int   `json:"total_page"`
}

func NewPaging(page, limit int, total int64) Paging {
	totalPage := 0
	if limit > 0 {
		totalPage = int((total + int64(limit) - 1) / int64(limit))
	}
	return Paging{Page: page, Limit: limit, Total: total, TotalPage: totalPage}
}
