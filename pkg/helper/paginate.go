package helper

type PaginationData struct {
	TotalItem     int `json:"total_item"`
	RecordPerPage int `json:"per_page"`
	CurrentPage   int `json:"current_page"`
	LastPage      int `json:"last_page"`
}

type DefaultPaginatorPayload struct {
	Search *string `query:"search" json:"search"`
	Order  *string `query:"order" json:"order"`
	SortBy *string `query:"sort_by" json:"sort_by"`
	Page   *int    `query:"page" json:"page"`
	Limit  *int    `query:"limit" json:"limit"`
	ID     *int    `query:"id" json:"id"`
}

type PaginationMeta struct {
	TotalRecords int  `json:"total_records"`
	CurrentPage  int  `json:"current_page"`
	TotalPages   int  `json:"total_pages"`
	NextPage     *int `json:"next_page"`
	PrevPage     *int `json:"prev_page"`
}

func Pagination(totalRow int, limit, page int) *PaginationData {
	tmpl := PaginationData{}
	if limit == 0 {
		limit = 1
	}
	total := (totalRow / limit)

	// Calculator Total Page
	remainder := (totalRow % limit)
	if remainder == 0 {
		tmpl.LastPage = total
	} else {
		tmpl.LastPage = total + 1
	}

	// Set current/record per page meta data
	tmpl.TotalItem = totalRow
	tmpl.CurrentPage = page
	tmpl.RecordPerPage = limit

	return &tmpl
}
