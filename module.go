// Package noderings is a Caddy module for NodeRings DNS. It lets Caddy solve
// ACME DNS-01 challenges (for example wildcard certificates) and manage
// records in zones hosted on NodeRings.
package noderings

import (
	"fmt"
	"os"
	"strings"

	"github.com/caddyserver/caddy/v2"
	"github.com/caddyserver/caddy/v2/caddyconfig/caddyfile"
	"github.com/libdns/noderings"
)

// Provider lets Caddy read and manipulate DNS records hosted by NodeRings.
type Provider struct{ *noderings.Provider }

func init() {
	caddy.RegisterModule(Provider{})
}

// CaddyModule returns the Caddy module information.
func (Provider) CaddyModule() caddy.ModuleInfo {
	return caddy.ModuleInfo{
		ID:  "dns.providers.noderings",
		New: func() caddy.Module { return &Provider{new(noderings.Provider)} },
	}
}

// Provision replaces placeholders such as {env.NODERINGS_API_TOKEN} in the
// configuration. Implements caddy.Provisioner.
func (p *Provider) Provision(ctx caddy.Context) error {
	repl := caddy.NewReplacer()
	p.Provider.APIToken = strings.TrimSpace(repl.ReplaceAll(p.Provider.APIToken, ""))
	p.Provider.OrganizationID = strings.TrimSpace(repl.ReplaceAll(p.Provider.OrganizationID, ""))
	p.Provider.BaseURL = strings.TrimSpace(repl.ReplaceAll(p.Provider.BaseURL, ""))
	if p.Provider.APIToken == "" && os.Getenv(noderings.EnvAPIToken) == "" {
		return fmt.Errorf("noderings: api_token is not set (and %s is empty)", noderings.EnvAPIToken)
	}
	return nil
}

// UnmarshalCaddyfile sets up the DNS provider from Caddyfile tokens. Syntax:
//
//	noderings [<api_token>] {
//	    api_token       <api_token>
//	    organization_id <organization_id>
//	    base_url        <base_url>
//	}
//
// The API token defaults to $NODERINGS_API_TOKEN when it is not given.
func (p *Provider) UnmarshalCaddyfile(d *caddyfile.Dispenser) error {
	for d.Next() {
		if d.NextArg() {
			p.Provider.APIToken = d.Val()
		}
		if d.NextArg() {
			return d.ArgErr()
		}
		for nesting := d.Nesting(); d.NextBlock(nesting); {
			var target *string
			switch d.Val() {
			case "api_token":
				if p.Provider.APIToken != "" {
					return d.Err("API token already set")
				}
				target = &p.Provider.APIToken
			case "organization_id":
				target = &p.Provider.OrganizationID
			case "base_url":
				target = &p.Provider.BaseURL
			default:
				return d.Errf("unrecognized subdirective '%s'", d.Val())
			}
			if !d.NextArg() {
				return d.ArgErr()
			}
			*target = d.Val()
			if d.NextArg() {
				return d.ArgErr()
			}
		}
	}
	return nil
}

// Interface guards
var (
	_ caddyfile.Unmarshaler = (*Provider)(nil)
	_ caddy.Provisioner     = (*Provider)(nil)
)
