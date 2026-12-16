package view

import (
	"fmt"
	"strconv"
)

// Row is one rich row of the heavy-page subject (rows.templ).
type Row struct {
	ID     int
	Name   string
	Owner  string
	Cents  int
	Due    string // a date already formatted as text
	Status string
	Active bool
}

// money writes cents as 1,234.56.
// (Arithmetic only: the translator takes no string slicing.)
func money(cents int) string {
	whole := cents / 100
	out := ""
	for whole >= 1000 {
		out = "," + pad(whole%1000, 3) + out
		whole = whole / 1000
	}
	return strconv.Itoa(whole) + out + "." + pad(cents%100, 2)
}

// pad writes n with leading zeros to width digits (width 2 or 3).
func pad(n, width int) string {
	s := strconv.Itoa(n)
	if width == 3 && n < 10 {
		return "00" + s
	}
	if n < 10 || (width == 3 && n < 100) {
		return "0" + s
	}
	return s
}

// badgeClass names the class of a status badge.
func badgeClass(status string) string {
	if status == "late" {
		return "badge badge-late"
	}
	if status == "done" {
		return "badge badge-done"
	}
	return "badge"
}

var (
	names    = []string{"Quarterly report", "Server move", "Café menu & prices", "Invoice <draft>", "Hiring plan", "Roadmap \"Q3\"", "Office plants", "Backup check"}
	owners   = []string{"Ana Souza", "Bruno Lima", "Carla Dias", "Davi Rocha", "Elisa Prado"}
	statuses = []string{"open", "late", "done", "review"}
)

// MakeRows builds n deterministic rows.
func MakeRows(n int) []Row {
	rows := make([]Row, n)
	for i := range rows {
		rows[i] = Row{
			ID:     1000 + i,
			Name:   names[i%len(names)] + " " + strconv.Itoa(i),
			Owner:  owners[i%len(owners)],
			Cents:  (i*7919)%10000000 + 5,
			Due:    fmt.Sprintf("2026-%02d-%02d", 1+i%12, 1+i%28),
			Status: statuses[i%len(statuses)],
			Active: i%3 == 0,
		}
	}
	return rows
}

// MoneyForTest exposes money to the pages of package perf.
func MoneyForTest(cents int) string { return money(cents) }

// BadgeForTest exposes badgeClass to the pages of package perf.
func BadgeForTest(status string) string { return badgeClass(status) }
