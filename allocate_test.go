package main

import (
	"strings"
	"testing"
)

func TestContactsBands(t *testing.T) {
	cases := []struct{ emp, lo, hi int }{{10, 1, 1}, {99, 1, 1}, {100, 2, 2}, {500, 2, 2}, {501, 2, 3}, {20000, 2, 3}}
	for _, c := range cases {
		lo, hi := Contacts(c.emp)
		if lo != c.lo || hi != c.hi {
			t.Errorf("%d employees: got %d-%d want %d-%d", c.emp, lo, hi, c.lo, c.hi)
		}
	}
}

func TestChannel(t *testing.T) {
	for host, want := range map[string]string{"Google": "email", "microsoft": "email", "Proofpoint": "linkedin", "Mimecast": "linkedin", "Barracuda": "linkedin", "": "linkedin"} {
		if got := Channel(host); got != want {
			t.Errorf("%q: got %s want %s", host, got, want)
		}
	}
}

func TestAllocate(t *testing.T) {
	rows, err := Allocate(strings.NewReader("domain,employees,mail_host\nA.test,50,google\nb.test,900,proofpoint\n"))
	if err != nil || len(rows) != 2 {
		t.Fatal(err, rows)
	}
	if rows[0].Domain != "a.test" || rows[0].Channel != "email" || rows[0].ContactsMax != 1 {
		t.Errorf("%+v", rows[0])
	}
	if rows[1].Channel != "linkedin" || rows[1].ContactsMin != 2 || rows[1].ContactsMax != 3 {
		t.Errorf("%+v", rows[1])
	}
}

func TestAllocateErrors(t *testing.T) {
	if _, err := Allocate(strings.NewReader("domain,employees\na.test,5\n")); err == nil {
		t.Error("expected missing column error")
	}
	if _, err := Allocate(strings.NewReader("domain,employees,mail_host\na.test,many,google\n")); err == nil {
		t.Error("expected employees error")
	}
}
