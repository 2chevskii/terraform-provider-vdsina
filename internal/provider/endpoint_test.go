package provider

import (
	"context"
	"testing"

	"github.com/2chevskii/terraform-provider-vdsina/internal/client"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func TestEndpointSelection(t *testing.T) {
	for _, tc := range []struct{ name, env, explicit, want string }{
		{"public default", "", "", "https://userapi.vdsina.com/v1"},
		{"regional override", "https://userapi.vdsina.ru/v1", "", "https://userapi.vdsina.ru/v1"},
		{"explicit wins", "https://env.example/v1", "https://configured.example/v1", "https://configured.example/v1"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("VDSINA_BASE_URL", tc.env)
			p := New()
			config := map[string]interface{}{"api_token": "offline"}
			if tc.explicit != "" {
				config["base_url"] = tc.explicit
			}
			d := schema.TestResourceDataRaw(t, p.Schema, config)
			meta, ds := p.ConfigureContextFunc(context.Background(), d)
			if ds.HasError() {
				t.Fatal(ds)
			}
			if got := meta.(*client.Client).GetHost(); got != tc.want {
				t.Fatalf("base URL %q, want %q", got, tc.want)
			}
		})
	}
}
