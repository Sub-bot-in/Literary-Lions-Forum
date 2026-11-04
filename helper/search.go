package helper

import (
	"errors"
	"net/http"
	"strings"
	"unicode/utf8"

	m "forum/models"
)

const (
	maxSearchQueryLength = 200
	maxSearchTerms       = 10
)

func GetSearchQuery(r *http.Request) (m.SearchQuery, error) {
	text := strings.TrimSpace(r.URL.Query().Get("q"))
	if utf8.RuneCountInString(text) > maxSearchQueryLength {
		return m.SearchQuery{}, errors.New("Search query is too long (200 characters max)")
	}

	query := m.SearchQuery{
		Terms: strings.Fields(text),
		Exact: r.URL.Query().Get("exact") == "1",
	}
	if query.Exact && len(query.Terms) > 0 {
		query.Terms = []string{strings.Join(query.Terms, " ")}
	}
	if len(query.Terms) > maxSearchTerms {
		return m.SearchQuery{}, errors.New("Too many search words (10 max)")
	}

	return query, nil
}
