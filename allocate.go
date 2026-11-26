// Package main decides how many people to contact per account and which single channel reaches them.
package main

import (
	"encoding/csv"
	"fmt"
	"io"
	"strconv"
	"strings"
)

type Row struct {
	Domain      string
	Employees   int
	MailHost    string
	ContactsMin int
	ContactsMax int
	Channel     string
}

// Contacts: under about 100 employees keep one person, 100 to 500 two, above 500 two or three.
func Contacts(employees int) (min, max int) {
	switch {
	case employees < 100:
		return 1, 1
	case employees <= 500:
		return 2, 2
	default:
		return 2, 3
	}
}

// Channel: only domains whose mail is hosted by Google or Microsoft get email; everything else goes to LinkedIn.
// A lead is routed to exactly one channel.
func Channel(mailHost string) string {
	h := strings.ToLower(strings.TrimSpace(mailHost))
	if strings.Contains(h, "google") || strings.Contains(h, "microsoft") || strings.Contains(h, "outlook") {
		return "email"
	}
	return "linkedin"
}

func Allocate(r io.Reader) ([]Row, error) {
	cr := csv.NewReader(r)
	recs, err := cr.ReadAll()
	if err != nil {
		return nil, err
	}
	if len(recs) < 1 {
		return nil, fmt.Errorf("empty file")
	}
	col := map[string]int{}
	for i, h := range recs[0] {
		col[strings.ToLower(strings.TrimSpace(h))] = i
	}
	for _, need := range []string{"domain", "employees", "mail_host"} {
		if _, ok := col[need]; !ok {
			return nil, fmt.Errorf("missing column %q (need domain,employees,mail_host)", need)
		}
	}
	var out []Row
	for n, rec := range recs[1:] {
		emp, err := strconv.Atoi(strings.TrimSpace(rec[col["employees"]]))
		if err != nil || emp < 0 {
			return nil, fmt.Errorf("row %d: employees must be a whole number", n+2)
		}
		lo, hi := Contacts(emp)
		out = append(out, Row{strings.ToLower(strings.TrimSpace(rec[col["domain"]])), emp, strings.TrimSpace(rec[col["mail_host"]]), lo, hi, Channel(rec[col["mail_host"]])})
	}
	return out, nil
}
