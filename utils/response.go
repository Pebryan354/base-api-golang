package utils

type Meta struct {
	Message string `json:"message"`
	Code    int    `json:"code"`
	Status  string `json:"status"`
}

type Pagination struct {
	Total       int64 `json:"total"`
	CurrentPage int   `json:"current_page"`
	LastPage    int   `json:"last_page"`
	PerPage     int   `json:"per_page"`
}

type Response struct {
	Meta       Meta        `json:"meta"`
	Data       interface{} `json:"data"`
	Pagination *Pagination `json:"pagination,omitempty"` // omitempty agar tidak muncul jika nil
}

// APIResponse untuk response biasa (tanpa pagination)
func APIResponse(message string, code int, status string, data interface{}) Response {
	return Response{
		Meta: Meta{
			Message: message,
			Code:    code,
			Status:  status,
		},
		Data: data,
	}
}

// PaginatedResponse untuk response dengan datatable
func PaginatedResponse(message string, code int, status string, data interface{}, pagination Pagination) Response {
	return Response{
		Meta: Meta{
			Message: message,
			Code:    code,
			Status:  status,
		},
		Data:       data,
		Pagination: &pagination,
	}
}
