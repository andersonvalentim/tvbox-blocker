package firewall

import (
	"fmt"
	"net/netip"
	"os"
	"os/exec"
	"strings"

	"github.com/andersonvalentim/tvbox-blocker/internal/filter"
)

type Syncer struct {
	Enabled bool
	Table   string
	Nft     string
	ApplyFn func(script string) error
}

func New(enabled bool, table string) *Syncer {
	if table == "" {
		table = "tvboxblocker"
	}
	return &Syncer{
		Enabled: enabled,
		Table:   table,
		Nft:     "nft",
	}
}

func (s *Syncer) ApplyIndex(idx *filter.IPIndex) error {
	if s == nil || !s.Enabled {
		return nil
	}
	script := Render(s.Table, idx)
	if s.ApplyFn != nil {
		return s.ApplyFn(script)
	}
	return s.apply(script)
}

func (s *Syncer) apply(script string) error {
	nft := s.Nft
	if nft == "" {
		nft = "nft"
	}
	cmd := exec.Command(nft, "-f", "-")
	cmd.Stdin = strings.NewReader(script)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("nft -f: %w", err)
	}
	return nil
}

func Render(table string, idx *filter.IPIndex) string {
	if table == "" {
		table = "tvboxblocker"
	}
	var b strings.Builder
	fmt.Fprintf(&b, "table inet %s\n", table)
	fmt.Fprintf(&b, "delete table inet %s\n", table)
	fmt.Fprintf(&b, "table inet %s {\n", table)
	writeSet(&b, "allow4", true, idx.AllowedPrefixes())
	writeSet(&b, "allow6", false, idx.AllowedPrefixes())
	writeSet(&b, "block4", true, idx.BlockedPrefixes())
	writeSet(&b, "block6", false, idx.BlockedPrefixes())
	b.WriteString("  chain output {\n")
	b.WriteString("    type filter hook output priority -150; policy accept;\n")
	b.WriteString("    ip daddr @allow4 accept\n")
	b.WriteString("    ip6 daddr @allow6 accept\n")
	b.WriteString("    ip daddr @block4 drop\n")
	b.WriteString("    ip6 daddr @block6 drop\n")
	b.WriteString("  }\n")
	b.WriteString("  chain input {\n")
	b.WriteString("    type filter hook input priority -150; policy accept;\n")
	b.WriteString("    ip saddr @allow4 accept\n")
	b.WriteString("    ip6 saddr @allow6 accept\n")
	b.WriteString("    ip saddr @block4 drop\n")
	b.WriteString("    ip6 saddr @block6 drop\n")
	b.WriteString("  }\n")
	b.WriteString("}\n")
	return b.String()
}

func writeSet(b *strings.Builder, name string, ipv4 bool, prefixes []netip.Prefix) {
	typ := "ipv4_addr"
	if !ipv4 {
		typ = "ipv6_addr"
	}
	fmt.Fprintf(b, "  set %s { type %s; flags interval; auto-merge;\n", name, typ)
	elems := make([]string, 0, len(prefixes))
	for _, p := range prefixes {
		if p.Addr().Is4() != ipv4 {
			continue
		}
		if p.Addr().Is4() && p.Bits() == 32 {
			elems = append(elems, p.Addr().String())
		} else if p.Addr().Is6() && p.Bits() == 128 {
			elems = append(elems, p.Addr().String())
		} else {
			elems = append(elems, p.String())
		}
	}
	if len(elems) > 0 {
		b.WriteString("    elements = { ")
		b.WriteString(strings.Join(elems, ", "))
		b.WriteString(" }\n")
	}
	b.WriteString("  }\n")
}
