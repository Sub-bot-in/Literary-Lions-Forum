package helper

import (
	"errors"
	"net/http"
	"strings"
	"unicode/utf8"
)

const (
	maxSearchQueryLength = 200
	maxSearchTerms       = 10
)

func GetSearchTerms(r *http.Request) ([]string, error) {
	query := strings.TrimSpace(r.URL.Query().Get("q"))
	if utf8.RuneCountInString(query) > maxSearchQueryLength {
		return nil, errors.New("Search query is too long (200 characters max)")
	}

	terms := strings.Fields(query)
	if IsExactSearch(r) && len(terms) > 0 {
		return []string{strings.Join(terms, " ")}, nil
	}
	if len(terms) > maxSearchTerms {
		return nil, errors.New("Too many search words (10 max)")
	}

	return terms, nil
}

func IsExactSearch(r *http.Request) bool {
	return r.URL.Query().Get("exact") == "1"
}
