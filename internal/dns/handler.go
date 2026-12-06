package dns

import mdns "github.com/miekg/dns"

// Handler exposes the sinkhole mux so tests can bind ephemeral ports.
func (s *Server) Handler() mdns.Handler {
	mux := mdns.NewServeMux()
	mux.HandleFunc(".", s.handle)
	return mux
}
