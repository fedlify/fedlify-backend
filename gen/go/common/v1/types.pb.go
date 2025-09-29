package commonv1

// Pagination mirrors the proto definition for pagination params.
type Pagination struct {
	Page     int32 `json:"page,omitempty"`
	PageSize int32 `json:"page_size,omitempty"`
}

// Empty is an empty message placeholder.
type Empty struct{}

// IdRequest references a resource by ID.
type IdRequest struct {
	Id string `json:"id,omitempty"`
}

// TimestampRange conveys a time interval as RFC3339 strings.
type TimestampRange struct {
	From string `json:"from,omitempty"`
	To   string `json:"to,omitempty"`
}
