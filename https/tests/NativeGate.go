package main

import (
	"bufio"
	"context"
	"crypto/tls"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"time"
)

const document = `{"n":9223372036854775807,"name":"中"}`
const result = `{"receipt":9223372036854775807,"name":"中"}`
const query = `{"query":{"match_all":{}}}`

func run(bin, mode string, cfg *tls.Config) error {
	l, e := net.ListenTCP("tcp4", &net.TCPAddr{IP: net.ParseIP("127.0.0.1")})
	if e != nil {
		return e
	}
	defer l.Close()
	invalid := mode == "invalid_scope" || mode == "invalid_auth" || mode == "invalid_index" || mode == "invalid_id" || mode == "invalid_document"
	if invalid {
		l.SetDeadline(time.Now().Add(350 * time.Millisecond))
	} else {
		l.SetDeadline(time.Now().Add(3 * time.Second))
	}
	done := make(chan error, 1)
	go func() {
		c, e := l.AcceptTCP()
		if invalid {
			if e == nil {
				c.Close()
				done <- fmt.Errorf("invalid admission dialed")
				return
			}
			if n, ok := e.(net.Error); !ok || !n.Timeout() {
				done <- e
				return
			}
			done <- nil
			return
		}
		if e != nil {
			done <- e
			return
		}
		defer c.Close()
		c.SetDeadline(time.Now().Add(2 * time.Second))
		wire := tls.Server(c, cfg)
		e = wire.Handshake()
		if mode == "wrong_ca" || mode == "wrong_name" {
			if e == nil {
				done <- fmt.Errorf("untrusted TLS established")
				return
			}
			done <- nil
			return
		}
		if e != nil {
			done <- e
			return
		}
		req, e := http.ReadRequest(bufio.NewReader(wire))
		if e != nil {
			done <- e
			return
		}
		body, e := io.ReadAll(io.LimitReader(req.Body, 2048))
		req.Body.Close()
		if e != nil {
			done <- e
			return
		}
		expectedMethod, expectedPath, expectedBody, auth := "PUT", "/games/_doc/id%E4%B8%AD", document, "ApiKey aWQ6c2VjcmV0"
		if mode == "get" {
			expectedMethod, expectedPath, expectedBody = "GET", "/games/_doc/a%2Fb%3Fx%25%E4%B8%AD", ""
		}
		if mode == "search" {
			expectedMethod, expectedPath, expectedBody, auth = "POST", "/games/_search", query, "Bearer fixture.bearer"
		}
		if req.Method != expectedMethod || req.RequestURI != expectedPath || string(body) != expectedBody || req.Header.Get("Authorization") != auth || req.Header.Get("Accept") != "application/json" || req.Header.Get("Accept-Encoding") != "identity" {
			done <- fmt.Errorf("request mismatch")
			return
		}
		if expectedMethod != "GET" && req.Header.Get("Content-Type") != "application/json" {
			done <- fmt.Errorf("request media")
			return
		}
		status, head, payload := "200 OK", "Content-Type: application/json\r\n", result
		switch mode {
		case "index":
			status = "201 Created"
		case "status":
			status = "500 Error"
			payload = `{"error":"foreign secret"}`
		case "redirect":
			status = "302 Found"
			head += "Location: https://foreign.invalid/elsewhere\r\n"
			payload = `{"error":"foreign secret"}`
		case "bad_json":
			payload = "{bad"
		case "duplicate_json":
			payload = `{"a":1,"\u0061":2}`
		case "wrong_media":
			head = "Content-Type: text/plain\r\n"
		case "wrong_coding":
			head += "Content-Encoding: gzip\r\n"
		case "duplicate_media":
			head = "Content-Type: text/plain\r\ncontent-type: application/json\r\n"
		case "duplicate_coding":
			head += "Content-Encoding: gzip\r\ncontent-encoding: identity\r\n"
		case "trailer_media":
			fmt.Fprintf(wire, "HTTP/1.1 200 OK\r\n%sTransfer-Encoding: chunked\r\n\r\n%x\r\n%s\r\n0\r\nContent-Type: text/plain\r\n\r\n", head, len(payload), payload)
			wire.Close()
			done <- nil
			return
		case "oversize":
			fmt.Fprintf(wire, "HTTP/1.1 200 OK\r\n%sContent-Length: 65536\r\n\r\n", head)
			wire.Close()
			done <- nil
			return
		case "stall":
			time.Sleep(450 * time.Millisecond)
			wire.Close()
			done <- nil
			return
		case "truncated":
			fmt.Fprintf(wire, "HTTP/1.1 200 OK\r\n%sContent-Length: %d\r\n\r\n%s", head, len(payload)+5, payload)
			c.Close()
			done <- nil
			return
		}
		if mode == "get" {
			fmt.Fprintf(wire, "HTTP/1.1 %s\r\n%sTransfer-Encoding: chunked\r\n\r\n%x\r\n%s\r\n0\r\nX-Trace: synthetic\r\n\r\n", status, head, len(payload), payload)
		} else {
			fmt.Fprintf(wire, "HTTP/1.1 %s\r\n%sContent-Length: %d\r\n\r\n%s", status, head, len(payload), payload)
		}
		wire.Close()
		done <- nil
	}()
	ca := "ca.der"
	if mode == "wrong_ca" {
		ca = "wrong.der"
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, mode, l.Addr().String(), ca)
	cmd.Env = []string{"CWANG=0", "PATH="}
	out, e := cmd.CombinedOutput()
	if e != nil {
		return fmt.Errorf("%s client: %w\n%s", mode, e, out)
	}
	if e = <-done; e != nil {
		return fmt.Errorf("%s peer: %w", mode, e)
	}
	l.SetDeadline(time.Now().Add(80 * time.Millisecond))
	extra, e := l.AcceptTCP()
	if e == nil {
		extra.Close()
		return fmt.Errorf("%s unexpected replay", mode)
	}
	if n, ok := e.(net.Error); !ok || !n.Timeout() {
		return e
	}
	fmt.Print(string(out))
	return nil
}
func main() {
	if len(os.Args) != 2 {
		panic("expected exact client")
	}
	x, e := tls.LoadX509KeyPair("server.pem", "server.key")
	if e != nil {
		panic(e)
	}
	cfg := &tls.Config{Certificates: []tls.Certificate{x}, MinVersion: tls.VersionTLS13, MaxVersion: tls.VersionTLS13, NextProtos: []string{"http/1.1"}}
	for _, mode := range []string{"get", "index", "search", "invalid_scope", "invalid_index", "invalid_id", "invalid_auth", "invalid_document", "wrong_ca", "wrong_name", "status", "redirect", "bad_json", "duplicate_json", "wrong_media", "wrong_coding", "duplicate_media", "duplicate_coding", "trailer_media", "oversize", "stall", "truncated"} {
		if e = run(os.Args[1], mode, cfg); e != nil {
			fmt.Fprintln(os.Stderr, e)
			os.Exit(1)
		}
	}
	fmt.Println("Elasticsearch verified HTTPS synthetic 22 modes; no automatic replay")
}
