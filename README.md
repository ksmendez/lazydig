# lazydig

A terminal DNS toolkit for quick lookups, WHOIS queries, and ACM certificate verification.

## Commands

### `lookup`

Performs concurrent DNS lookups across common record types for a domain, alongside a WHOIS query.

```bash
lazydig lookup <domain>
lazydig lookup <domain> -r <resolver>
```

**Record types:** A, AAAA, MX, NS, TXT, CNAME, SOA, CAA

**Examples:**
```bash
lazydig lookup google.com
lazydig lookup google.com -r 8.8.8.8
```

---

### `verify`

Checks if an AWS Certificate Manager (ACM) DNS validation CNAME record has propagated correctly.

```bash
lazydig verify <ACM record name>
lazydig verify <ACM record name> -r <resolver>
```

**Example:**
```bash
lazydig verify _abc123.example.com
lazydig verify _abc123.example.com -r 8.8.8.8
```

---

## Flags

| Flag | Shorthand | Description |
|---|---|---|
| `--resolver` | `-r` | Custom DNS resolver to query (default: `1.1.1.1`) |

## Installation

Requires [Go](https://golang.org/) 1.21+.

```bash
git clone https://github.com/ksmendez/lazydig.git
cd lazydig
go build -o ~/go/bin/lazydig .
```

Make sure `~/go/bin` is in your `$PATH`:

```bash
export PATH="$PATH:$HOME/go/bin"
```

## FAQ

**1. Was this AI made?**
No. I used this project as a way to learn Go.

**2. What does this do that `dig`/`nslookup`/`whois` doesn't?**
Literally nothing. This project wasn't meant to be groundbreaking or solve a problem — it was created as a starting project to learn Go but also hated having to run two separate commands and manually specify a list of record types.

**3. Why "lazydig"?**
Couldn't think of a better name, but also hated having to run two separate commands and manually specify a list of record types. In my day-to-day I need all DNS records anyway, so this just wraps it all into one shot.

**4. Why Go?**
It seems like a very interesting language. I already know JavaScript/TypeScript and there's a lot of hype behind Go, so I figured I'd jump on the train and learn.

**5. Will you add more features?**
Maybe. I don't know — I could try adding other things, but it already does everything I need in my day-to-day.

---

## Built With

- [Cobra](https://github.com/spf13/cobra) — CLI framework
- [miekg/dns](https://github.com/miekg/dns) — DNS queries
- [lipgloss](https://charm.land/lipgloss) — Terminal styling
- [likexian/whois](https://github.com/likexian/whois) — WHOIS lookups
