package main

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Expense is money that was spent. Amounts are in cents, so that sums are exact.
type Expense struct {
	ID       int       `json:"id"`
	Amount   int       `json:"amount"`
	Text     string    `json:"text"`
	Category string    `json:"category"`
	Date     time.Time `json:"date"`
}

// Category is a kind of expense with a budget per month.
type Category struct {
	Name   string `json:"name"`
	Budget int    `json:"budget"`
}

// Book is the document that the application edits.
type Book struct {
	Categories []Category `json:"categories"`
	Expenses   []Expense  `json:"expenses"` // newest first
	Next       int        `json:"next"`
}

func monthOf(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, time.Local)
}

// example returns made-up data for the last six months.
func example() Book {
	b := Book{
		Next: 1,
		Categories: []Category{
			{"Housing", 95000}, {"Food", 42000}, {"Transport", 12000}, {"Leisure", 15000}, {"Health", 8000},
		},
	}
	now := time.Now()
	items := []struct {
		day, amount    int
		text, category string
	}{
		{1, 89000, "Rent", "Housing"}, {2, 6420, "Supermarket", "Food"}, {3, 4900, "Monthly ticket", "Transport"},
		{5, 2350, "Lunch with Kim", "Food"}, {8, 7815, "Supermarket", "Food"}, {9, 1299, "Music subscription", "Leisure"},
		{12, 3480, "Cinema and dinner", "Leisure"}, {15, 1890, "Pharmacy", "Health"}, {17, 8260, "Supermarket", "Food"},
		{20, 5600, "Train to the coast", "Transport"}, {23, 6890, "Concert tickets", "Leisure"}, {26, 7105, "Supermarket", "Food"},
	}
	level := [6]int{95, 60, 105, 80, 165, 120} // percent; summer is more expensive
	for back := range 6 {
		month := monthOf(now).AddDate(0, -back, 0)
		for i, it := range items {
			date := month.AddDate(0, 0, it.day-1)
			if date.After(now) {
				continue
			}
			amount := it.amount
			if it.category != "Housing" {
				amount = amount * (level[back] + (i*23+back*37)%30) / 100
			}
			b = b.add(Expense{
				Amount:   amount,
				Text:     it.text,
				Category: it.category,
				Date:     date,
			})
		}
	}
	return b
}

func (b Book) add(e Expense) Book {
	e.ID = b.Next
	b.Next++
	b.Expenses = append(slices.Clone(b.Expenses), e)
	slices.SortStableFunc(b.Expenses, func(x, y Expense) int {
		if c := y.Date.Compare(x.Date); c != 0 {
			return c
		}
		return y.ID - x.ID
	})
	return b
}

func (b Book) remove(id int) Book {
	b.Expenses = slices.DeleteFunc(slices.Clone(b.Expenses), func(e Expense) bool { return e.ID == id })
	return b
}

func (b Book) setBudget(category string, amount int) Book {
	b.Categories = slices.Clone(b.Categories)
	for i := range b.Categories {
		if b.Categories[i].Name == category {
			b.Categories[i].Budget = amount
		}
	}
	return b
}

// selectExpenses returns the expenses of a month. Empty filters select everything.
func (b Book) selectExpenses(month time.Time, category, search string) (out []Expense) {
	search = strings.ToLower(strings.TrimSpace(search))
	for _, e := range b.Expenses {
		if monthOf(e.Date).Equal(month) && (category == "" || e.Category == category) && strings.Contains(strings.ToLower(e.Text), search) {
			out = append(out, e)
		}
	}
	return out
}

func sum(es []Expense) (total int) {
	for _, e := range es {
		total += e.Amount
	}
	return total
}

func (b Book) budget() (total int) {
	for _, c := range b.Categories {
		total += c.Budget
	}
	return total
}

// money formats cents, with a comma between thousands.
func money(cents int) string {
	sign := ""
	if cents < 0 {
		sign, cents = "-", -cents
	}
	whole := strconv.Itoa(cents / 100)
	for i := len(whole) - 3; i > 0; i -= 3 {
		whole = whole[:i] + "," + whole[i:]
	}
	return fmt.Sprintf("%s$%s.%02d", sign, whole, cents%100)
}

// parseMoney reads amounts such as "12", "12.5" and "1,200.50".
func parseMoney(s string) (int, error) {
	bad := errors.New("Enter an amount such as 12.50")
	s = strings.ReplaceAll(strings.TrimPrefix(strings.TrimSpace(s), "$"), ",", "")
	whole, frac, _ := strings.Cut(s, ".")
	if len(whole) > 7 || len(frac) > 2 || whole == "" && frac == "" {
		return 0, bad
	}
	digits := whole + (frac + "00")[:2]
	for _, r := range digits {
		if r < '0' || r > '9' {
			return 0, bad
		}
	}
	n, err := strconv.Atoi(digits)
	if err != nil {
		return 0, bad
	}
	if n == 0 {
		return 0, errors.New("The amount must be more than zero")
	}
	return n, nil
}
