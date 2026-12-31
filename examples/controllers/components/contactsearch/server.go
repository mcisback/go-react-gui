package contactsearch

import (
	"context"
	"errors"
	"strings"
	"time"
)

var contacts = []Contact{
	{1, "Ada Lovelace", "London"},
	{2, "Grace Hopper", "New York"},
	{3, "Alan Turing", "Wilmslow"},
	{4, "Katherine Johnson", "Hampton"},
	{5, "Edsger Dijkstra", "Nuenen"},
	{6, "Barbara Liskov", "Los Angeles"},
}

// searchServer stands for a slow server. It has no answer for a question mark.
func searchServer(ctx context.Context, query string) ([]Contact, error) {
	select {
	case <-time.After(250 * time.Millisecond):
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	if strings.Contains(query, "?") {
		return nil, errors.New("The server did not understand that")
	}
	var found []Contact
	for _, c := range contacts {
		if strings.Contains(strings.ToLower(c.Name+" "+c.City), strings.ToLower(query)) {
			found = append(found, c)
		}
	}
	return found, nil
}
