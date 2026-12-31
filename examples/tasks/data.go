package main

import (
	"slices"
	"strings"
	"time"
)

// Task is something to do. All values are replaced instead of modified.
type Task struct {
	ID       int       `json:"id"`
	Title    string    `json:"title"`
	List     string    `json:"list"`
	Priority string    `json:"priority,omitempty"` // "", "medium" or "high"
	Due      time.Time `json:"due,omitzero"`       // midnight, or zero
	Done     bool      `json:"done,omitempty"`
}

// Tasks is the document that the application edits.
type Tasks struct {
	Lists []string `json:"lists"`
	Tasks []Task   `json:"tasks"`
	Next  int      `json:"next"` // ID of the next task
}

func day(t time.Time) time.Time {
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.Local)
}

func example() Tasks {
	today := day(time.Now())
	d := Tasks{Lists: []string{"Personal", "Work", "Shopping"}, Next: 1}
	for _, t := range []Task{
		{
			Title:    "Try another theme under Appearance",
			List:     "Personal",
			Priority: "medium",
		},
		{Title: "Call the dentist", List: "Personal", Due: today},
		{
			Title:    "Send the quarterly report",
			List:     "Work",
			Priority: "high",
			Due:      today.AddDate(0, 0, -1),
		},
		{
			Title:    "Prepare the presentation",
			List:     "Work",
			Priority: "medium",
			Due:      today.AddDate(0, 0, 1),
		},
		{Title: "Coffee beans", List: "Shopping"},
		{Title: "Oat milk", List: "Shopping", Done: true},
	} {
		t.ID = d.Next
		d.Next++
		d.Tasks = append(d.Tasks, t)
	}
	return d
}

func (d Tasks) add(t Task) Tasks {
	t.ID = d.Next
	d.Next++
	d.Tasks = append([]Task{t}, d.Tasks...)
	return d
}

func (d Tasks) with(id int, fn func(*Task)) Tasks {
	d.Tasks = slices.Clone(d.Tasks)
	for i := range d.Tasks {
		if d.Tasks[i].ID == id {
			fn(&d.Tasks[i])
		}
	}
	return d
}

func (d Tasks) without(drop func(Task) bool) Tasks {
	d.Tasks = slices.DeleteFunc(slices.Clone(d.Tasks), drop)
	return d
}

// addList adds a list unless there is one with that name.
func (d Tasks) addList(name string) (Tasks, bool) {
	if name == "" || slices.ContainsFunc(d.Lists, func(l string) bool { return strings.EqualFold(l, name) }) {
		return d, false
	}
	d.Lists = append(slices.Clone(d.Lists), name)
	return d, true
}

func (d Tasks) removeList(name string) Tasks {
	d.Lists = slices.DeleteFunc(slices.Clone(d.Lists), func(l string) bool { return l == name })
	return d.without(func(t Task) bool { return t.List == name })
}

// View selects tasks: one of the views below or, with List set, a list.
type View struct{ Name, List string }

var views = []View{{Name: "All tasks"}, {Name: "Today"}, {Name: "Important"}}

func (v View) title() string {
	if v.List != "" {
		return v.List
	}
	return v.Name
}

func (v View) shows(t Task, today time.Time) bool {
	switch {
	case v.List != "":
		return t.List == v.List
	case v.Name == "Today":
		return !t.Due.IsZero() && !t.Due.After(today)
	case v.Name == "Important":
		return t.Priority == "high"
	}
	return true
}

// selectTasks returns the open and the finished tasks of a view that contain the words.
func (d Tasks) selectTasks(v View, search string, today time.Time) (open, done []Task) {
	words := strings.Fields(strings.ToLower(search))
next:
	for _, t := range d.Tasks {
		if !v.shows(t, today) {
			continue
		}
		for _, w := range words {
			if !strings.Contains(strings.ToLower(t.Title), w) {
				continue next
			}
		}
		if t.Done {
			done = append(done, t)
		} else {
			open = append(open, t)
		}
	}
	return open, done
}

// dueLabel says when a task is due, and whether it is late.
func dueLabel(due, today time.Time) (label string, late bool) {
	switch days := int(due.Sub(today).Hours()/24 + 0.5); {
	case due.Before(today):
		return "Overdue", true
	case days == 0:
		return "Today", false
	case days == 1:
		return "Tomorrow", false
	case days < 7:
		return due.Format("Monday"), false
	}
	return due.Format("2 Jan"), false
}
