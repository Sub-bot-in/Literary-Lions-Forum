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

func GetSortParam(r *http.Request) (m.PostSort, error) {
	switch sort := m.PostSort(r.URL.Query().Get("sort")); sort {
	case "":
		return m.SortNewest, nil
	case m.SortNewest, m.SortOldest, m.SortLikes:
		return sort, nil
	default:
		return "", fmt.Errorf("Invalid sort")
	}
}

func NewPaginationData(path string, query url.Values, page, size int, hasNext bool) m.PaginationData {
	pagination := m.PaginationData{
		Page:        page,
		HasPrevious: page > 1,
		HasNext:     hasNext,
	}

	if pagination.HasPrevious {
		pagination.PreviousURL = paginationURL(path, query, page-1, size)
	}
	if hasNext {
		pagination.NextURL = paginationURL(path, query, page+1, size)
	}
	return pagination
}

func paginationURL(path string, query url.Values, page, size int) string {
	pageQuery := url.Values{}
	for key, values := range query {
		pageQuery[key] = values
	}
	pageQuery.Set("page", strconv.Itoa(page))
	pageQuery.Set("size", strconv.Itoa(size))
	return path + "?" + pageQuery.Encode()
}
