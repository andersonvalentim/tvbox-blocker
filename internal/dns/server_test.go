package dns

import (
	"net"
	"strings"
	"testing"
	"time"

	mdns "github.com/miekg/dns"

	"github.com/andersonvalentim/tvbox-blocker/internal/filter"
)

func TestSinkholeAndForwardAndIPPolicy(t *testing.T) {
	upstreamAddr := startStub(t, map[string]string{
		"example.com.":     "93.184.216.34",
		"safe.example.com.": "198.51.100.10",
	})

	eng := filter.NewEngine(filter.SinkNXDomain)
	d := filter.NewDomainIndex()
	d.AddBlock("ads.example.com")
	ips := filter.NewIPIndex()
	p, _ := filter.ParsePrefix("93.184.216.34/32")
	ips.AddBlock(p)
	eng.Swap(d, ips)

	srv := &Server{
		Upstreams: []string{upstreamAddr},
		Engine:    eng,
		Cache:     NewCache(32, time.Second, time.Minute),
		Logger:    NewRingLog(50),
		Timeout:   2 * time.Second,
	}
	listen := startServer(t, srv)

	assertRcode(t, listen, "ads.example.com.", mdns.RcodeNameError)
	assertRcode(t, listen, "example.com.", mdns.RcodeNameError) // A is in blocked CIDR
	msg := exchange(t, listen, "safe.example.com.", mdns.TypeA)
	if msg.Rcode != mdns.RcodeSuccess {
		t.Fatalf("safe rcode %d", msg.Rcode)
	}
	if len(msg.Answer) == 0 {
		t.Fatal("expected A")
	}
}

// Uma regra de CIDR criada depois que a resposta entrou no cache tem de valer
// já na próxima consulta, sem esperar o TTL do cache vencer.
func TestCachedAnswerHonorsNewIPRule(t *testing.T) {
	upstreamAddr := startStub(t, map[string]string{
		"site.example.com.": "198.51.100.20",
	})
	eng := filter.NewEngine(filter.SinkNXDomain)
	srv := &Server{
		Upstreams: []string{upstreamAddr},
		Engine:    eng,
		Cache:     NewCache(32, time.Second, time.Minute),
		Logger:    NewRingLog(50),
		Timeout:   2 * time.Second,
	}
	listen := startServer(t, srv)

	assertRcode(t, listen, "site.example.com.", mdns.RcodeSuccess)
	if srv.Cache.Len() != 1 {
		t.Fatalf("resposta deveria estar no cache, len=%d", srv.Cache.Len())
	}

	ips := filter.NewIPIndex()
	p, _ := filter.ParsePrefix("198.51.100.0/24")
	ips.AddBlock(p)
	eng.Swap(filter.NewDomainIndex(), ips)
	assertRcode(t, listen, "site.example.com.", mdns.RcodeNameError)

	// Sem a regra, a resposta guardada volta a valer.
	eng.Swap(filter.NewDomainIndex(), filter.NewIPIndex())
	assertRcode(t, listen, "site.example.com.", mdns.RcodeSuccess)
	if got := eng.Stats.CacheHits.Load(); got != 1 {
		t.Fatalf("cache hits=%d, want 1", got)
	}
}

func startStub(t *testing.T, answers map[string]string) string {
	t.Helper()
	mux := mdns.NewServeMux()
	mux.HandleFunc(".", func(w mdns.ResponseWriter, r *mdns.Msg) {
		m := new(mdns.Msg)
		m.SetReply(r)
		q := r.Question[0]
		ip, ok := answers[strings.ToLower(q.Name)]
		if !ok {
			m.SetRcode(r, mdns.RcodeNameError)
			_ = w.WriteMsg(m)
			return
		}
		m.Answer = []mdns.RR{&mdns.A{
			Hdr: mdns.RR_Header{Name: q.Name, Rrtype: mdns.TypeA, Class: mdns.ClassINET, Ttl: 30},
			A:   net.ParseIP(ip).To4(),
		}}
		_ = w.WriteMsg(m)
	})
	pc, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	us := &mdns.Server{PacketConn: pc, Handler: mux}
	go func() { _ = us.ActivateAndServe() }()
	t.Cleanup(func() { _ = us.Shutdown() })
	return pc.LocalAddr().String()
}

func startServer(t *testing.T, s *Server) string {
	t.Helper()
	pc, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ds := &mdns.Server{PacketConn: pc, Handler: s.Handler()}
	go func() { _ = ds.ActivateAndServe() }()
	t.Cleanup(func() { _ = ds.Shutdown() })
	return pc.LocalAddr().String()
}

func exchange(t *testing.T, addr, name string, qtype uint16) *mdns.Msg {
	t.Helper()
	m := new(mdns.Msg)
	m.SetQuestion(name, qtype)
	c := &mdns.Client{Net: "udp", Timeout: 2 * time.Second}
	resp, _, err := c.Exchange(m, addr)
	if err != nil {
		t.Fatal(err)
	}
	return resp
}

func assertRcode(t *testing.T, addr, name string, want int) {
	t.Helper()
	msg := exchange(t, addr, name, mdns.TypeA)
	if msg.Rcode != want {
		t.Fatalf("%s rcode=%d want=%d", name, msg.Rcode, want)
	}
}
