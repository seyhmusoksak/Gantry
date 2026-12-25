package domain

import (
	"net/url"
	"slices"
	"strings"
)

// Proxy is the proxy server a node uses for outgoing traffic.
type Proxy struct {
	HTTP    string `json:"http"`
	HTTPS   string `json:"https"`
	NoProxy string `json:"noProxy"`
}

// NodeProxy is the proxy configuration of a node and the exceptions suggested for it.
type NodeProxy struct {
	Proxy     Proxy  `json:"proxy"`
	Suggested string `json:"suggested"`
}

// Normalize validates the addresses and simplifies the list of exceptions.
func (p Proxy) Normalize() (Proxy, error) {
	for _, v := range []*string{&p.HTTP, &p.HTTPS} {
		*v = strings.TrimSpace(*v)
		if *v == "" {
			continue
		}
		if !strings.Contains(*v, "://") {
			*v = "http://" + *v
		}
		u, err := url.Parse(*v)
		if err != nil || u.Host == "" || !slices.Contains([]string{"http", "https", "socks5", "socks5h"}, u.Scheme) {
			// The address itself can contain a password; it is not written into the message.
			return p, NewError(CodeInvalid, "Invalid proxy address. Example: http://10.0.0.5:3128", nil)
		}
	}
	var hosts []string
	for h := range strings.FieldsFuncSeq(p.NoProxy, func(r rune) bool { return strings.ContainsRune(", \n\t;", r) }) {
		if !slices.Contains(hosts, h) {
			hosts = append(hosts, h)
		}
	}
	p.NoProxy = strings.Join(hosts, ",")
	if p.HTTP == "" && p.HTTPS == "" {
		p.NoProxy = ""
	}
	return p, nil
}
