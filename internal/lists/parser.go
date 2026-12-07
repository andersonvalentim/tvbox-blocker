package lists

import (
	"bufio"
	"fmt"
	"io"
	"strings"

	"github.com/andersonvalentim/tvbox-blocker/internal/filter"
)

type Parsed struct {
	Domains []string
	CIDRs   []string
}

func Parse(r io.Reader, format string) (*Parsed, error) {
	head := make([]byte, 64)
	n, _ := io.ReadFull(r, head)
	head = head[:n]
	if looksHTML(head) {
		return nil, fmt.Errorf("feed looks like HTML, refusing to parse")
	}
	rest := io.MultiReader(strings.NewReader(string(head)), r)
	sc := bufio.NewScanner(rest)
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)

	out := &Parsed{}
	format = strings.ToLower(strings.TrimSpace(format))
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, "!") {
			continue
		}
		if strings.HasPrefix(line, "||") || strings.Contains(line, "^") {
			continue
		}
		switch format {
		case "cidr":
			if tok := firstToken(line); tok != "" {
				if _, err := filter.ParsePrefix(tok); err == nil {
					out.CIDRs = append(out.CIDRs, tok)
				}
			}
		case "domains":
			if d := filter.NormalizeDomain(firstToken(line)); d != "" && filter.ValidDomain(d) {
				out.Domains = append(out.Domains, d)
			}
		default: // hosts
			domain, cidr, ok := parseHostsLine(line)
			if !ok {
				continue
			}
			if domain != "" {
				out.Domains = append(out.Domains, domain)
			}
			if cidr != "" {
				out.CIDRs = append(out.CIDRs, cidr)
			}
		}
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

func parseHostsLine(line string) (domain, cidr string, ok bool) {
	fields := strings.Fields(line)
	if len(fields) == 0 {
		return "", "", false
	}
	if _, err := filter.ParsePrefix(fields[0]); err == nil && len(fields) >= 2 {
		d := filter.NormalizeDomain(fields[1])
		if d == "" || !filter.ValidDomain(d) {
			return "", "", false
		}
		return d, "", true
	}
	d := filter.NormalizeDomain(fields[0])
	if d == "" || !filter.ValidDomain(d) {
		return "", "", false
	}
	return d, "", true
}

func firstToken(line string) string {
	fields := strings.Fields(line)
	if len(fields) == 0 {
		return ""
	}
	return fields[0]
}

func looksHTML(b []byte) bool {
	s := strings.ToLower(strings.TrimSpace(string(b)))
	return strings.HasPrefix(s, "<!doctype") || strings.HasPrefix(s, "<html") || strings.HasPrefix(s, "<head")
}
