// Package keel is a mockup of an app for the people in your life and what
// you promised them. It serves Halyard pages in the halyard-components
// vocabulary from invented sample data in memory. spec/design/keel.md
// describes it.
package keel

import (
	"context"
	"errors"
	"net"
	"net/http"
	"sync"
	"time"

	halyard "github.com/sourcehaven-bv/halyard/go"
	"github.com/sourcehaven-bv/halyard/go/domain/manifest"
	"github.com/sourcehaven-bv/halyard/go/server"
	"github.com/sourcehaven-bv/halyard/go/server/fit"

	"github.com/sourcehaven-bv/halyard-components/go/vocab"
)

// maxBody bounds a submit: the longest notes fit.
const maxBody = 128 << 10

// Server is the app's server.Provider. Every method is safe for
// concurrent use.
type Server struct {
	mu sync.Mutex
	st *store
}

// New returns the app with its sample data. now is the clock; nil is
// time.Now.
func New(now func() time.Time) *Server {
	if now == nil {
		now = time.Now
	}
	return &Server{st: newStore(now)}
}

// Shell returns the shell.
func (s *Server) Shell(context.Context) (*halyard.Shell, error) {
	return &halyard.Shell{Halyard: halyard.Version, Title: "Keel", Home: "/", Menu: menuPath, Search: searchPath, Lang: "en-GB"}, nil
}

// Page builds the page at path for a client that renders caps. It leaves
// out a lens and decorations outside caps; server.Handler sends the
// fallback of every other type.
func (s *Server) Page(_ context.Context, path string, caps manifest.Caps) (*halyard.Page, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	p, err := (views{s.st}).page(path)
	if err != nil {
		return nil, err
	}
	if p.Lens != "" && !caps.Has(p.Lens) {
		p.Lens, p.Props = "", nil
	}
	fit.TrimDecor(p, vocab.Catalog, caps)
	return p, nil
}

// Submit checks the action against the page as it is now, compares the
// version tokens and applies it.
func (s *Server) Submit(_ context.Context, sub *halyard.Submit, _ manifest.Caps) (*halyard.Outcome, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	refused := func(ps ...halyard.Problem) *halyard.Outcome {
		return &halyard.Outcome{Outcome: halyard.Refused, Refused: ps}
	}
	p, err := (views{s.st}).page(sub.Path)
	if errors.Is(err, server.ErrNotFound) {
		return refused(halyard.Problem{Code: halyard.CodeNotFound, Subject: sub.Subject, Detail: "The page is gone."}), nil
	}
	if err != nil {
		return nil, err
	}
	a, prob := server.Check(p, sub)
	if prob != nil {
		return refused(*prob), nil
	}
	if ps := server.RequirePreconditions(p, a, sub); len(ps) > 0 {
		return refused(ps...), nil
	}
	if ps := server.CheckPreconditions(p, sub); len(ps) > 0 {
		// The frame shows what changed (core 7.3).
		out := refused(ps...)
		out.Frame = &halyard.Frame{Page: p}
		return out, nil
	}
	out, r := (changes{s.st}).apply(p, a, sub)
	if r != nil {
		r.problem.Subject = sub.Subject
		out = refused(r.problem)
		out.To = r.to
	}
	return out, nil
}

// Handler returns the Halyard binding of s. It answers only requests for a
// loopback host, so a web page cannot reach it through a DNS name that
// points to this computer.
func Handler(s *Server) (http.Handler, error) {
	if s == nil {
		return nil, errors.New("keel: nil server")
	}
	h, err := server.Handler(s, server.Options{Hub: &server.Hub{}, Catalog: vocab.Catalog, Validate: true, MaxBody: maxBody,
		Fallbacks: vocab.Fallbacks})
	if err != nil {
		return nil, err
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !Loopback(r.Host) {
			http.Error(w, "this server answers only on this computer", http.StatusForbidden)
			return
		}
		h.ServeHTTP(w, r)
	}), nil
}

// Loopback reports whether host, with or without a port, is 127.0.0.1,
// localhost or [::1].
func Loopback(host string) bool {
	if h, _, err := net.SplitHostPort(host); err == nil {
		host = h
	}
	return host == "127.0.0.1" || host == "localhost" || host == "::1" || host == "[::1]"
}
