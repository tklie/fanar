package server

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"fanar-app/internal/store"
)

const (
	defaultListLimit  = 50
	truncateContentAt = 2000
)

// newMCPHandler exposes the feed over the Model Context Protocol (streamable
// HTTP, stateless) so AI assistants can read what the Fanar window currently
// shows, e.g.: claude mcp add --transport http fanar http://localhost:23517/mcp
func (s *Server) newMCPHandler() http.Handler {
	srv := mcp.NewServer(&mcp.Implementation{Name: "fanar", Version: "0.1.0"}, nil)

	mcp.AddTool(srv, &mcp.Tool{
		Name: "get_payloads",
		Description: "List the debug payloads currently shown in the Fanar window " +
			"(logs, dumps, exceptions, SQL queries, requests, measures), newest first. " +
			"Content longer than 2000 characters is truncated unless full_content is set; " +
			"get_payload returns a single payload in full.",
	}, s.mcpGetPayloads)

	mcp.AddTool(srv, &mcp.Tool{
		Name:        "get_payload",
		Description: "Fetch a single Fanar payload by id, with full untruncated content.",
	}, s.mcpGetPayload)

	mcp.AddTool(srv, &mcp.Tool{
		Name:        "clear_payloads",
		Description: "Clear all payloads from the Fanar feed (same as the Clear button in the app).",
	}, s.mcpClearPayloads)

	return mcp.NewStreamableHTTPHandler(
		func(*http.Request) *mcp.Server { return srv },
		&mcp.StreamableHTTPOptions{Stateless: true},
	)
}

// loopbackOnly rejects requests from other hosts: the payload API is exposed
// on all interfaces so remote apps can send payloads, but the MCP endpoint is
// meant only for assistants running on this machine.
func loopbackOnly(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host, _, err := net.SplitHostPort(r.RemoteAddr)
		if ip := net.ParseIP(host); err != nil || ip == nil || !ip.IsLoopback() {
			http.Error(w, "forbidden: MCP is local-only", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}

type getPayloadsArgs struct {
	Type        string `json:"type,omitempty" jsonschema:"only return payloads of this type: log, object, exception, query, measure or request"`
	Search      string `json:"search,omitempty" jsonschema:"case-insensitive substring match on label, content, type, origin file and project"`
	Limit       int    `json:"limit,omitempty" jsonschema:"maximum number of payloads to return, newest first (default 50)"`
	FullContent bool   `json:"full_content,omitempty" jsonschema:"return full content instead of truncating at 2000 characters"`
}

type getPayloadsResult struct {
	Total    int             `json:"total"`
	Matched  int             `json:"matched"`
	Payloads []store.Payload `json:"payloads"`
}

func (s *Server) mcpGetPayloads(_ context.Context, _ *mcp.CallToolRequest, args getPayloadsArgs) (*mcp.CallToolResult, getPayloadsResult, error) {
	all, err := s.store.List()
	if err != nil {
		return nil, getPayloadsResult{}, err
	}
	matched := filterPayloads(all, args.Type, args.Search)
	res := getPayloadsResult{Total: len(all), Matched: len(matched)}

	limit := args.Limit
	if limit <= 0 {
		limit = defaultListLimit
	}
	if len(matched) > limit {
		matched = matched[:limit]
	}
	if !args.FullContent {
		for i := range matched {
			truncateContent(&matched[i])
		}
	}
	res.Payloads = matched
	return nil, res, nil
}

type getPayloadArgs struct {
	ID string `json:"id" jsonschema:"the payload id, as returned by get_payloads"`
}

func (s *Server) mcpGetPayload(_ context.Context, _ *mcp.CallToolRequest, args getPayloadArgs) (*mcp.CallToolResult, store.Payload, error) {
	all, err := s.store.List()
	if err != nil {
		return nil, store.Payload{}, err
	}
	for _, p := range all {
		if p.ID == args.ID {
			return nil, p, nil
		}
	}
	return nil, store.Payload{}, fmt.Errorf("no payload with id %q", args.ID)
}

type clearPayloadsResult struct {
	Cleared int `json:"cleared"`
}

func (s *Server) mcpClearPayloads(_ context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, clearPayloadsResult, error) {
	all, err := s.store.List()
	if err != nil {
		return nil, clearPayloadsResult{}, err
	}
	if err := s.clearPayloads(); err != nil {
		return nil, clearPayloadsResult{}, err
	}
	return nil, clearPayloadsResult{Cleared: len(all)}, nil
}

// filterPayloads returns the payloads matching type and search, newest first
// (store.List returns oldest first). Search mirrors the feed UI: label,
// content, type, origin file and project.
func filterPayloads(all []store.Payload, typ, search string) []store.Payload {
	q := strings.ToLower(search)
	out := make([]store.Payload, 0, len(all))
	for i := len(all) - 1; i >= 0; i-- {
		p := all[i]
		if typ != "" && p.Type != typ {
			continue
		}
		if q != "" && !matchesSearch(p, q) {
			continue
		}
		out = append(out, p)
	}
	return out
}

func matchesSearch(p store.Payload, q string) bool {
	project := ""
	if p.Project != nil {
		project = *p.Project
	}
	return strings.Contains(strings.ToLower(p.Label), q) ||
		strings.Contains(strings.ToLower(p.Content), q) ||
		strings.Contains(strings.ToLower(p.Type), q) ||
		strings.Contains(strings.ToLower(p.Origin.File), q) ||
		strings.Contains(strings.ToLower(project), q)
}

// truncateContent caps p.Content at truncateContentAt bytes (respecting rune
// boundaries) and appends a hint on how to fetch the full payload.
func truncateContent(p *store.Payload) {
	if len(p.Content) <= truncateContentAt {
		return
	}
	total := len(p.Content)
	cut := truncateContentAt
	for cut > 0 && !utf8.RuneStart(p.Content[cut]) {
		cut--
	}
	p.Content = fmt.Sprintf(
		"%s… [truncated %d of %d bytes — call get_payload with id %q for the full content]",
		p.Content[:cut], total-cut, total, p.ID,
	)
}
