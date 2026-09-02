package dto

// NormalizePage applies the shared paging defaults (page starts at 1, page
// size defaults to 20). Handlers use it to echo paging back in responses and
// the service layer builds limit/offset from it — one source of truth for the
// defaults, instead of handler and service each guessing.
func NormalizePage(page, pageSize int) (int, int) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}
	return page, pageSize
}
