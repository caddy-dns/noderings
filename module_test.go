package noderings

import (
	"testing"

	"github.com/caddyserver/caddy/v2/caddyconfig/caddyfile"
	"github.com/libdns/noderings"
)

func TestUnmarshalCaddyfile(t *testing.T) {
	cases := []struct {
		name, input     string
		token, org, url string
		wantErr         bool
	}{
		{name: "inline token", input: `noderings tok123`, token: "tok123"},
		{name: "block", input: "noderings {\n api_token {env.NODERINGS_API_TOKEN}\n organization_id org-1\n base_url https://api.example\n}", token: "{env.NODERINGS_API_TOKEN}", org: "org-1", url: "https://api.example"},
		{name: "token from environment", input: `noderings`},
		{name: "token twice", input: "noderings tok {\n api_token other\n}", wantErr: true},
		{name: "unknown option", input: "noderings {\n zone example.com\n}", wantErr: true},
		{name: "missing value", input: "noderings {\n organization_id\n}", wantErr: true},
		{name: "extra argument", input: `noderings a b`, wantErr: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			p := Provider{new(noderings.Provider)}
			err := p.UnmarshalCaddyfile(caddyfile.NewTestDispenser(c.input))
			if c.wantErr {
				if err == nil {
					t.Fatal("want an error")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if p.APIToken != c.token || p.OrganizationID != c.org || p.BaseURL != c.url {
				t.Fatalf("got token=%q org=%q url=%q", p.APIToken, p.OrganizationID, p.BaseURL)
			}
		})
	}
}
