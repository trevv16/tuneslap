package app

import (
	"log"
	"net/netip"
	"strings"

	"github.com/gofiber/fiber/v2"
)

// parseTrustedProxies parses a comma separated list of IP addresses and CIDR
// ranges. Invalid entries are logged and ignored, so a typo never widens trust.
func parseTrustedProxies(list string) []netip.Prefix {
	var prefixes []netip.Prefix
	for _, entry := range strings.Split(list, ",") {
		entry = strings.TrimSpace(entry)
		if entry == "" {
			continue
		}
		if prefix, err := netip.ParsePrefix(entry); err == nil {
			prefixes = append(prefixes, prefix.Masked())
			continue
		}
		if addr, err := netip.ParseAddr(entry); err == nil {
			addr = addr.Unmap()
			prefixes = append(prefixes, netip.PrefixFrom(addr, addr.BitLen()))
			continue
		}
		log.Printf("[Config] ignoring invalid TRUSTED_PROXIES entry %q", entry)
	}
	return prefixes
}

func isTrusted(addr netip.Addr, trusted []netip.Prefix) bool {
	for _, prefix := range trusted {
		if prefix.Contains(addr) {
			return true
		}
	}
	return false
}

// clientIPKey returns the rate limiter key function. X-Forwarded-For is only
// read when the TCP peer is a trusted proxy, and it is read right to left so
// that entries a client prepends itself are never believed.
func clientIPKey(trustedProxies string) func(*fiber.Ctx) string {
	trusted := parseTrustedProxies(trustedProxies)

	return func(c *fiber.Ctx) string {
		peer, ok := netip.AddrFromSlice(c.Context().RemoteIP())
		if !ok {
			return c.IP()
		}
		client := peer.Unmap()
		if !isTrusted(client, trusted) {
			return client.String()
		}

		// A proxy may append a second header line instead of extending the first
		var hops []string
		for _, value := range c.Request().Header.PeekAll(fiber.HeaderXForwardedFor) {
			hops = append(hops, strings.Split(string(value), ",")...)
		}

		for i := len(hops) - 1; i >= 0; i-- {
			addr, err := netip.ParseAddr(strings.TrimSpace(hops[i]))
			if err != nil {
				break
			}
			client = addr.Unmap()
			if !isTrusted(client, trusted) {
				break
			}
		}

		return client.String()
	}
}
