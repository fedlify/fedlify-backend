package pagination

// Params holds pagination parameters.
type Params struct {
	Page     int32
	PageSize int32
}

// Normalize ensures sane defaults for pagination.
func (p Params) Normalize() Params {
	if p.Page <= 0 {
		p.Page = 1
	}
	if p.PageSize <= 0 || p.PageSize > 200 {
		p.PageSize = 20
	}
	return p
}
