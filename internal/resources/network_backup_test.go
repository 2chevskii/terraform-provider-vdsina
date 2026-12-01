package resources

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/2chevskii/terraform-provider-vdsina/internal/client"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

type wireStep struct{ method, path, body, data string }

func TestNetworkAndScheduleLifecycles(t *testing.T) {
	for _, tc := range []struct {
		name, id string
		resource *schema.Resource
		config   map[string]interface{}
		steps    []wireStep
	}{
		{"ptr", "3:51", PTRResource(), map[string]interface{}{"ip_id": 3, "ip": "192.0.2.1", "host": "ptr.example"},
			[]wireStep{
				{"POST", "/ip.ptr/3", `{"host":"ptr.example","ip":"192.0.2.1"}`, `{"id":51}`},
				{"GET", "/ip.ptr/3", "", `[{"id":51,"ip":"192.0.2.1","host":"ptr.example"}]`},
				{"GET", "/ip.ptr/3", "", `[{"id":51,"ip":"192.0.2.1","host":"ptr.example"}]`},
				{"PUT", "/ip.ptr/51", `{"host":"new.example"}`, "null"},
				{"GET", "/ip.ptr/3", "", `[{"id":51,"ip":"192.0.2.1","host":"new.example"}]`},
				{"DELETE", "/ip.ptr/51", "", "null"},
			}},
		{"schedule", "3:week", BackupScheduleResource(), map[string]interface{}{"service_id": 3, "type": "week", "hour": 0, "left": 2, "day": 1},
			[]wireStep{
				{"GET", "/backup.schedule/3", "", `{"day":{"type":"day","hour":1,"left":1}}`},
				{"POST", "/backup.schedule/3", `{"day":1,"hour":0,"left":2,"type":"week"}`, "null"},
				{"GET", "/backup.schedule/3", "", `{"week":{"type":"week","hour":0,"left":2,"day":1}}`},
				{"GET", "/backup.schedule/3", "", `{"week":{"type":"week","hour":0,"left":2,"day":1}}`},
				{"DELETE", "/backup.schedule/3?type=week", "", "null"},
			}},
		{"local IP", "3", LocalIPResource(), map[string]interface{}{"server_id": 3},
			[]wireStep{
				{"GET", "/server.ip.local/3", "", "null"},
				{"POST", "/server.ip.local/3", "", "null"},
				{"GET", "/server.ip.local/3", "", `{"ip":"10.0.0.4"}`},
				{"GET", "/server.ip.local/3", "", `{"ip":"10.0.0.4"}`},
				{"GET", "/server.ip.local/3", "", `{"ip":"10.0.0.4"}`},
				{"DELETE", "/server.ip.local/3", "", "null"},
				{"GET", "/server.ip.local/3", "", "null"},
			}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			httpServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if calls >= len(tc.steps) {
					http.Error(w, "extra call", 400)
					return
				}
				step := tc.steps[calls]
				calls++
				body, err := io.ReadAll(r.Body)
				if err != nil || r.Method != step.method || r.URL.RequestURI() != step.path || string(body) != step.body {
					t.Errorf("step %d: %s %s %s", calls, r.Method, r.URL, body)
				}
				_, _ = io.WriteString(w, `{"status":"ok","data":`+step.data+`}`)
			}))
			defer httpServer.Close()
			ctx := context.Background()
			c, err := client.NewClient(httpServer.URL, "test")
			if err != nil {
				t.Fatal(err)
			}
			d := schema.TestResourceDataRaw(t, tc.resource.Schema, tc.config)
			if ds := tc.resource.CreateContext(ctx, d, c); ds.HasError() || d.Id() != tc.id {
				t.Fatalf("create: %v, id %q", ds, d.Id())
			}
			d = schema.TestResourceDataRaw(t, tc.resource.Schema, map[string]interface{}{})
			d.SetId(tc.id)
			states, err := tc.resource.Importer.StateContext(ctx, d, c)
			if err != nil {
				t.Fatal(err)
			}
			d = states[0]
			if ds := tc.resource.ReadContext(ctx, d, c); ds.HasError() {
				t.Fatal(ds)
			}
			for k, v := range tc.config {
				if got := d.Get(k); got != v {
					t.Errorf("import %s = %v, want %v", k, got, v)
				}
			}
			if tc.resource.UpdateContext != nil {
				if err := d.Set("host", "new.example"); err != nil {
					t.Fatal(err)
				}
				if ds := tc.resource.UpdateContext(ctx, d, c); ds.HasError() {
					t.Fatal(ds)
				}
			}
			if ds := tc.resource.DeleteContext(ctx, d, c); ds.HasError() || d.Id() != "" {
				t.Fatalf("delete: %v, id %q", ds, d.Id())
			}
			if calls != len(tc.steps) {
				t.Errorf("calls %d, want %d", calls, len(tc.steps))
			}
		})
	}
}
