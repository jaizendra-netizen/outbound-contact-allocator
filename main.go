package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: outbound-contact-allocator accounts.csv   (columns: domain,employees,mail_host)")
		os.Exit(2)
	}
	f, err := os.Open(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(2)
	}
	defer f.Close()
	rows, err := Allocate(f)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(2)
	}
	fmt.Println("domain,employees,contacts,channel")
	for _, r := range rows {
		c := fmt.Sprint(r.ContactsMin)
		if r.ContactsMax != r.ContactsMin {
			c = fmt.Sprintf("%d-%d", r.ContactsMin, r.ContactsMax)
		}
		fmt.Printf("%s,%d,%s,%s\n", r.Domain, r.Employees, c, r.Channel)
	}
}
