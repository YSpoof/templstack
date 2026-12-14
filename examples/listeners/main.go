// Command listeners serves two route trees of one program on two
// listeners: the site (web) on -addr, and a LAN listener (lan) on -lan that
// serves one page, /p/{token}, and its procedure, behind ui.Hosts. Each
// handler serves only its own tree: the site's names answer 404 on the LAN
// listener and the other way round. Regenerate its Go with
//
//	go run ./cmd/templstack generate examples/listeners/web examples/listeners/lan
package main

import (
	"cmp"
	"flag"
	"log"
	"net/http"
	"time"

	"github.com/yspoof/templstack/examples/listeners/lan"
	"github.com/yspoof/templstack/examples/listeners/web"
	"github.com/yspoof/templstack/ui"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:8080", "address of the site")
	lanAddr := flag.String("lan", "127.0.0.1:8081", "address of the LAN listener")
	siteHost := flag.String("site-host", "", "the host:port browsers use for the site (default: the -addr address)")
	lanHost := flag.String("lan-host", "", "the host:port browsers use for the LAN listener (default: the -lan address)")
	flag.Parse()
	*siteHost = cmp.Or(*siteHost, *addr)
	*lanHost = cmp.Or(*lanHost, *lanAddr)
	site, lanServer := servers(*addr, *siteHost, *lanAddr, *lanHost)
	log.Printf("site on http://%s, LAN listener on http://%s/p/demo", *siteHost, *lanHost)
	go func() { log.Fatal(lanServer.ListenAndServe()) }()
	log.Fatal(site.ListenAndServe())
}

// servers returns the site's server and the LAN listener's. Both are plain
// HTTP, so ui.Hosts refuses every Host but the listed one: a page of another
// site under a name that resolves to the address (DNS rebinding) reaches
// nothing, also on 127.0.0.1, which the visitor's own browser reaches. Use
// one host name per listener: cookies ignore the port.
func servers(addr, siteHost, lanAddr, lanHost string) (site, lanServer *http.Server) {
	site = &http.Server{Addr: addr, Handler: ui.Hosts(web.Handler(), siteHost), ReadHeaderTimeout: 10 * time.Second, IdleTimeout: 2 * time.Minute}
	lanServer = &http.Server{Addr: lanAddr, Handler: ui.Hosts(lan.Handler(), lanHost), ReadHeaderTimeout: 10 * time.Second, IdleTimeout: 2 * time.Minute}
	return site, lanServer
}
