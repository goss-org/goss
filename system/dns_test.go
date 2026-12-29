package system

import (
	"net"
	"reflect"
	"testing"

	"github.com/miekg/dns"
)

func TestParseServerString(t *testing.T) {

	tables := []struct {
		x string
		n string
	}{
		{"127.0.0.1", "127.0.0.1:53"},
		{"127.0.0.1:53", "127.0.0.1:53"},
		{"127.0.0.1:8600", "127.0.0.1:8600"},
		{"1.1.1.1:53", "1.1.1.1:53"},
	}

	for _, table := range tables {
		output := parseServerString(table.x)
		if output != table.n {
			t.Errorf("parseServerString (%s) was incorrect, got: %s, want: %s.", table.x, output, table.n)
		}
	}
}

// An address in a classless reverse zone (RFC 2317) is answered with a CNAME
// to the delegated name, followed by the PTR record itself.
func TestLookupPTRFollowsCNAME(t *testing.T) {
	pc, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}

	started := make(chan struct{})
	server := &dns.Server{
		PacketConn:        pc,
		NotifyStartedFunc: func() { close(started) },
		Handler: dns.HandlerFunc(func(w dns.ResponseWriter, req *dns.Msg) {
			target := "1.0-25.2.0.192.in-addr.arpa."
			m := new(dns.Msg)
			m.SetReply(req)
			m.Answer = []dns.RR{
				&dns.CNAME{
					Hdr:    dns.RR_Header{Name: req.Question[0].Name, Rrtype: dns.TypeCNAME, Class: dns.ClassINET, Ttl: 60},
					Target: target,
				},
				&dns.PTR{
					Hdr: dns.RR_Header{Name: target, Rrtype: dns.TypePTR, Class: dns.ClassINET, Ttl: 60},
					Ptr: "host.example.com.",
				},
			}
			_ = w.WriteMsg(m)
		}),
	}
	go func() { _ = server.ActivateAndServe() }()
	defer func() { _ = server.Shutdown() }()
	<-started

	got, err := LookupPTR("192.0.2.1", pc.LocalAddr().String(), new(dns.Client), new(dns.Msg))
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"host.example.com."}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("LookupPTR returned %q, want %q", got, want)
	}
}
