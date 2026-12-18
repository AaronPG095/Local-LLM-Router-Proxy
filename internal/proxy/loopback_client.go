package proxy

import (
	"fmt"
	"net"
	"net/http"
	"syscall"
)

func newLoopbackClient(transport *http.Transport, dialer net.Dialer) *http.Client {
	dialer.Control = func(_, address string, _ syscall.RawConn) error {
		host, _, err := net.SplitHostPort(address)
		if err != nil || !net.ParseIP(host).IsLoopback() {
			return fmt.Errorf("private upstream address is not loopback")
		}
		return nil
	}
	transport.DialContext = dialer.DialContext
	return &http.Client{
		Transport: transport,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return fmt.Errorf("private upstream redirect refused")
		},
	}
}
