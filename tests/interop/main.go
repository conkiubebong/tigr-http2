// Interop server for tests/interop/client.tg, on golang.org/x/net/http2:
// h2c (prior knowledge) on the first address, TLS with ALPN h2 on the second,
// with a throwaway certificate.
//
//	go run . 127.0.0.1:8792 127.0.0.1:8793
package main

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"fmt"
	"io"
	"log"
	"math/big"
	"net"
	"net/http"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"

	"golang.org/x/net/http2"
)

func handler() http.Handler {
	m := http.NewServeMux()
	// the request as the server saw it
	m.HandleFunc("/echo", func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		var names []string
		for n := range r.Header {
			names = append(names, n)
		}
		sort.Strings(names)
		w.Header().Set("x-method", r.Method)
		w.Header().Set("x-host", r.Host)
		w.Header().Set("x-body-len", strconv.Itoa(len(body)))
		ok := true
		for i := range body {
			ok = ok && body[i] == byte(i%251)
		}
		w.Header().Set("x-body-pattern", strconv.FormatBool(ok))
		for _, n := range names {
			fmt.Fprintf(w, "%s: %s\n", strings.ToLower(n), strings.Join(r.Header[n], " | "))
		}
	})
	m.HandleFunc("/bytes/", func(w http.ResponseWriter, r *http.Request) {
		n, _ := strconv.Atoi(strings.TrimPrefix(r.URL.Path, "/bytes/"))
		b := make([]byte, n)
		for i := range b {
			b[i] = byte(i % 251)
		}
		w.Header().Set("content-length", strconv.Itoa(n))
		w.Write(b)
	})
	// response headers far larger than one frame: CONTINUATION
	m.HandleFunc("/bigheaders", func(w http.ResponseWriter, r *http.Request) {
		for i := 0; i < 20; i++ {
			w.Header().Set(fmt.Sprintf("x-big-%02d", i), strings.Repeat("~", 3000))
		}
		w.Header().Add("set-cookie", "a=1")
		w.Header().Add("set-cookie", "b=2")
		w.Header().Set("x-latin", "caf\xc3\xa9")
		w.WriteHeader(201)
	})
	m.HandleFunc("/trailers", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("link", "</style.css>; rel=preload")
		w.WriteHeader(103)
		w.Header().Set("trailer", "x-checksum")
		w.WriteHeader(200)
		io.WriteString(w, "payload")
		w.Header().Set("x-checksum", "abc123")
	})
	m.HandleFunc("/reset", func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, "partial")
		w.(http.Flusher).Flush()
		panic(http.ErrAbortHandler)
	})
	m.HandleFunc("/slow", func(w http.ResponseWriter, r *http.Request) {
		for i := 0; i < 50; i++ {
			io.WriteString(w, ".")
			w.(http.Flusher).Flush()
			select {
			case <-time.After(100 * time.Millisecond):
			case <-r.Context().Done():
				return
			}
		}
	})
	return m
}

func main() {
	log.SetOutput(io.Discard)
	k, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	t := &x509.Certificate{SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "localhost"}, DNSNames: []string{"localhost"}, NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(24 * time.Hour)}
	der, err := x509.CreateCertificate(rand.Reader, t, t, &k.PublicKey, k)
	if err != nil {
		panic(err)
	}
	cfg := &tls.Config{Certificates: []tls.Certificate{{Certificate: [][]byte{der}, PrivateKey: k}}, NextProtos: []string{"h2"}}
	plain, err := net.Listen("tcp", os.Args[1])
	if err != nil {
		panic(err)
	}
	secure, err := tls.Listen("tcp", os.Args[2], cfg)
	if err != nil {
		panic(err)
	}
	// small limits, so that the client has to respect them
	h2 := &http2.Server{MaxConcurrentStreams: 4, MaxUploadBufferPerStream: 65535, MaxUploadBufferPerConnection: 65535, MaxReadFrameSize: 16384}
	h := handler()
	serve := func(l net.Listener) {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			go func() {
				// ServeConn reads the TLS version and ALPN at once
				if t, ok := c.(*tls.Conn); ok && t.Handshake() != nil {
					c.Close()
					return
				}
				h2.ServeConn(c, &http2.ServeConnOpts{Handler: h})
			}()
		}
	}
	fmt.Println("listening")
	go serve(plain)
	serve(secure)
}
