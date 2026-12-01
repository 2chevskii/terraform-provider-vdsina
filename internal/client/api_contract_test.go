package client

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/2chevskii/terraform-provider-vdsina/internal/models"
)

func TestDNSPriorityWireFormat(t *testing.T) {
	priority := 0
	for _, v := range []interface{}{models.DNSRecordCreateRequest{Priority: &priority}, models.DNSRecordUpdateRequest{Priority: &priority}} {
		data, err := json.Marshal(v)
		if err != nil || !strings.Contains(string(data), `"priority":"0"`) {
			t.Fatalf("invalid priority: %s (%v)", data, err)
		}
	}
	for _, value := range []string{`"10"`, `10`} {
		var r models.DNSRecord
		if err := json.Unmarshal([]byte(`{"priority":`+value+`}`), &r); err != nil || r.Priority.String() != "10" {
			t.Fatalf("decode %s: %v", value, err)
		}
	}
}

func TestBackupOrderIdentification(t *testing.T) {
	const old = `{"id":11,"server":{"id":7},"status":"new"}`
	const created = `{"id":12,"server":{"id":7},"status":"active"}`
	for _, tc := range []struct {
		name, after string
		ambiguous   bool
	}{
		{"already active", old + "," + created, false},
		{"concurrent external order", created + `,{"id":13,"server":{"id":7}}`, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			posted := false
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch {
				case r.Method == "POST" && r.URL.Path == "/backup/7" && !posted:
					posted = true
					w.WriteHeader(202)
					fmt.Fprint(w, `{"status":"ok"}`)
				case r.Method == "GET" && r.URL.Path == "/backup":
					rows := old
					if posted {
						rows = tc.after
					}
					fmt.Fprintf(w, `{"status":"ok","data":[%s]}`, rows)
				default:
					http.Error(w, "unexpected request", 400)
				}
			}))
			defer server.Close()
			c, err := NewClient(server.URL, "test")
			if err != nil {
				t.Fatal(err)
			}
			backup, err := c.CreateBackup(context.Background(), 7)
			if tc.ambiguous {
				if err == nil || !strings.Contains(err.Error(), "multiple new backups") {
					t.Fatalf("expected ambiguity, got %v", err)
				}
			} else if err != nil || backup.ID != 12 {
				t.Fatalf("got %#v, %v", backup, err)
			}
		})
	}
}
