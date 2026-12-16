package mcp

import (
	"cmp"
	"encoding/base64"
	"encoding/json"
	"maps"
	"net/http"
	"slices"
	"strings"
)

// The stateless revision uses server/discover. Earlier clients negotiate
// with initialize, which can only offer an initialize-era revision.
const statelessVersion = "2026-07-28"
const latestInitialize = "2025-11-25"

var supportedVersions = []string{statelessVersion, latestInitialize, "2025-06-18", "2025-03-26"}

type rpc struct {
	ID     json.RawMessage `json:"id"`
	Method string          `json:"method"`
	Params struct {
		ProtocolVersion string         `json:"protocolVersion"`
		Name            string         `json:"name"`
		URI             string         `json:"uri"`
		Arguments       map[string]any `json:"arguments"`
		Meta            struct {
			ProtocolVersion    string          `json:"io.modelcontextprotocol/protocolVersion"`
			ClientCapabilities json.RawMessage `json:"io.modelcontextprotocol/clientCapabilities"`
		} `json:"_meta"`
	} `json:"params"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
}

func (req rpc) bodyVersion() string {
	return cmp.Or(req.Params.Meta.ProtocolVersion, req.Params.ProtocolVersion)
}

// A version in initialize's body is only an offer. On other requests
// the header and body must agree on a supported version.
func (req rpc) protocol(headers http.Header) (bool, *rpcError) {
	version := strings.TrimSpace(headers.Get("MCP-Protocol-Version"))
	if req.Method != "initialize" {
		body := req.bodyVersion()
		if version != "" && body != "" && version != body {
			return false, &rpcError{-32020, "MCP-Protocol-Version does not match the body.", nil}
		}
		version = cmp.Or(version, body)
		if version != "" && !slices.Contains(supportedVersions, version) {
			return false, &rpcError{-32022, "Unsupported protocol version", map[string]any{"requested": version, "supported": supportedVersions}}
		}
	}
	stateless := version == statelessVersion
	required := stateless && req.Method != "initialize"
	method := strings.TrimSpace(headers.Get("Mcp-Method"))
	if (required || method != "") && method != req.Method {
		return false, &rpcError{-32020, "Mcp-Method must match the request method.", nil}
	}
	if req.Method == "tools/call" || req.Method == "resources/read" {
		target := req.Params.Name
		if req.Method == "resources/read" {
			target = req.Params.URI
		}
		name := strings.TrimSpace(headers.Get("Mcp-Name"))
		if required && name == "" || name != "" && decodeName(name) != target {
			return false, &rpcError{-32020, "Mcp-Name must match the tool name or resource URI.", nil}
		}
	}
	if required && len(req.ID) != 0 && req.Params.Meta.ClientCapabilities == nil {
		return false, &rpcError{-32602, "params._meta must carry io.modelcontextprotocol/clientCapabilities", nil}
	}
	return stateless, nil
}

// Mcp-Name wraps values that cannot travel as plain ASCII.
func decodeName(name string) string {
	if encoded, ok := strings.CutPrefix(name, "=?base64?"); ok && strings.HasSuffix(encoded, "?=") {
		if b, err := base64.StdEncoding.DecodeString(strings.TrimSuffix(encoded, "?=")); err == nil {
			return string(b)
		}
	}
	return name
}

// Only a tool call is not cacheable. Discovery and tool listings also
// carry the server identity in _meta.
func (h *server) complete(method string, payload map[string]any) map[string]any {
	if method == "tools/call" {
		payload = maps.Clone(payload) // the analytics goroutine also reads the tool result
	} else {
		payload["ttlMs"], payload["cacheScope"] = 300000, "private"
	}
	if method == "server/discover" || method == "tools/list" {
		payload["_meta"] = map[string]any{"io.modelcontextprotocol/serverInfo": h.serverInfo()}
	}
	payload["resultType"] = "complete"
	return payload
}

func (h *server) serverInfo() map[string]string {
	return map[string]string{"name": h.brand.Name, "version": "2"}
}

func (h *server) describe(req rpc) map[string]any {
	info := map[string]any{"serverInfo": h.serverInfo(),
		"capabilities": map[string]any{"tools": map[string]any{}, "resources": map[string]any{}}, // no logging: it sends no log messages
		"instructions": h.t.Instructions}
	if req.Method == "server/discover" {
		info["supportedVersions"] = supportedVersions
	} else {
		version := req.bodyVersion()
		if version == statelessVersion || !slices.Contains(supportedVersions, version) {
			version = latestInitialize
		}
		info["protocolVersion"] = version
	}
	return info
}
