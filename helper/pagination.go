package helper

import (
	"fmt"
	"net/http"
	"net/url"
	"strconv"

	m "forum/models"
)

func GetPaginationParams(r *http.Request) (int, int, error) {
	page := 1
	size := 5

	if pageStr := r.URL.Query().Get("page"); pageStr != "" {
		value, err := strconv.Atoi(pageStr)
		if err != nil || value < 1 {
			return 0, 0, fmt.Errorf("Invalid page")
		}
		page = value
	}

	if limitStr := r.URL.Query().Get("size"); limitStr != "" {
		value, err := strconv.Atoi(limitStr)
		if err != nil || value < 1 || value > 100 {
			return 0, 0, fmt.Errorf("Invalid limit")
		}
		size = value
	}

	maxInt := int(^uint(0) >> 1)
	if page-1 > maxInt/size {
		return 0, 0, fmt.Errorf("Invalid page")
	}

	return page, size, nil
}

func NewPaginationData(path string, page, size int, hasNext bool) m.PaginationData {
	pagination := m.PaginationData{
		Page:        page,
		HasPrevious: page > 1,
		HasNext:     hasNext,
	}

	if pagination.HasPrevious {
		pagination.PreviousURL = paginationURL(path, page-1, size)
	}
	if hasNext {
		pagination.NextURL = paginationURL(path, page+1, size)
	}
	return pagination
}

func paginationURL(path string, page, size int) string {
	query := url.Values{}
	query.Set("page", strconv.Itoa(page))
	query.Set("size", strconv.Itoa(size))
	return path + "?" + query.Encode()
}
