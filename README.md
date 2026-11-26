# outbound-contact-allocator

Two decisions an outbound list needs before it is send-ready, made the way the OneGTMLab outbound sales playbook makes them:

1. **How many people per account.** Under about 100 employees keep one person, between 100 and 500 two, above 500 two or three.
2. **Which one channel reaches them.** The mail gateway check decides: accounts whose mail is hosted by Google or Microsoft go to
   email, accounts behind another host (for example a security gateway) go to LinkedIn. Each account gets exactly one channel.

Go 1.20+, standard library only.

```bash
go run . examples/accounts.csv
```

Input columns: `domain,employees,mail_host` (the host name comes from your own MX lookup). Output is CSV:

```
domain,employees,contacts,channel
small.test,40,1,email
mid.test,250,2,email
big.test,2000,2-3,linkedin
```

The band edges are the playbook's "about" figures; change `Contacts` in `allocate.go` if your market needs other cut-offs.
The `.test` domains in `examples/` are placeholders.

## Test

```bash
go test ./...
```

## Source of the rules

[Outbound Sales Playbook](https://www.onegtmlab.dev/growth-playbooks/outbound-sales): "Choose how many people per account" and
"Route each lead to one channel". MIT licensed.
