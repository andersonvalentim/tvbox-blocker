package filter

import "net/netip"

// IsUnsafeBlockPrefix rejects default routes, bogons that would blackhole
// the LAN, and absurdly broad advertisements from a feed.
func IsUnsafeBlockPrefix(p netip.Prefix) bool {
	if !p.IsValid() {
		return true
	}
	p = p.Masked()
	bits := p.Bits()
	addr := p.Addr()

	if addr.Is4() {
		if bits < 8 {
			return true
		}
	} else {
		if bits < 16 {
			return true
		}
	}

	if addr.IsUnspecified() || addr.IsLoopback() || addr.IsMulticast() || addr.IsLinkLocalUnicast() || addr.IsLinkLocalMulticast() || addr.IsPrivate() || addr.IsInterfaceLocalMulticast() {
		return true
	}
	return false
}

func ParsePrefix(s string) (netip.Prefix, error) {
	if p, err := netip.ParsePrefix(s); err == nil {
		return p.Masked(), nil
	}
	addr, err := netip.ParseAddr(s)
	if err != nil {
		return netip.Prefix{}, err
	}
	return netip.PrefixFrom(addr, addr.BitLen()), nil
}
