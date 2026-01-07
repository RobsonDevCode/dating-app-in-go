package results

type PagedResult[T any] struct {
	Data  []T
	Page  int
	Size  int
	Total int
}
