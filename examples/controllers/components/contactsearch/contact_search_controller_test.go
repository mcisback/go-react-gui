package contactsearch

import (
	"context"
	"errors"
	"testing"
)

// The logic, without a window and without the server.
func TestContactSearchController(t *testing.T) {
	c := NewContactSearchController()
	var problem error
	c.search = func(_ context.Context, query string) ([]Contact, error) {
		return []Contact{{1, "Ada " + query, "London"}, {2, "Grace", "New York"}}, problem
	}

	c.OnSearch("x")
	if v := c.Visible(); len(v) != 2 || v[0].Name != "Ada x" || c.Busy.Get() {
		t.Fatalf("found %v, busy: %v", v, c.Busy.Get())
	}

	c.OnDelete(c.Visible()[0])
	if v := c.Visible(); len(v) != 1 || v[0].ID != 2 {
		t.Errorf("after deleting: %v", v)
	}
	c.OnSearch("y")
	if v := c.Visible(); len(v) != 1 {
		t.Errorf("a new search shows what was deleted: %v", v)
	}
	c.OnUndo(1)
	if v := c.Visible(); len(v) != 2 || v[0].Name != "Ada y" {
		t.Errorf("after undoing: %v", v)
	}

	problem = errors.New("no connection")
	c.OnRetry()
	if c.Problem.Get() != "no connection" || len(c.Visible()) != 2 {
		t.Errorf("problem %q, found %v", c.Problem.Get(), c.Visible())
	}
	problem = nil
	c.OnRetry()
	if c.Problem.Get() != "" {
		t.Errorf("problem %q", c.Problem.Get())
	}

	c.OnOpen(Contact{ID: 7})
	if sent := c.Sent(); len(sent) != 1 || sent[0] != (ContactOpened{Contact{ID: 7}}) {
		t.Errorf("sent %v", sent)
	}
}
