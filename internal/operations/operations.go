// Package operations exposes the individual operations of VDSina's public API.
package operations

import (
	"context"
	"crypto/sha256"
	_ "embed"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"regexp"

	"github.com/2chevskii/terraform-provider-vdsina/internal/client"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

//go:generate python3 generate.py
//go:embed catalog.json
var catalog []byte

type operation struct {
	Name, Method, Path, Summary string
	Fields                      []field
}

type field struct {
	Key, Name, Location, Kind, Description, Pattern string
	Required                                        bool
	Enum                                            []string
	Minimum, Maximum                                *int
}

func Register(p *schema.Provider) {
	var ops []operation
	if err := json.Unmarshal(catalog, &ops); err != nil {
		panic(err)
	}
	for _, op := range ops {
		r := op.resource()
		if op.Method == http.MethodGet {
			p.DataSourcesMap[op.Name] = r
		} else {
			p.ResourcesMap[op.Name] = r
		}
	}
}

func (op operation) resource() *schema.Resource {
	write := op.Method != http.MethodGet
	r := &schema.Resource{
		Description: op.Summary + " (" + op.Method + " " + op.Path + ").",
		Schema: map[string]*schema.Schema{
			"response_json": {Type: schema.TypeString, Computed: true, Sensitive: true, Description: "Complete JSON acknowledgement or query response."},
		},
	}
	for _, f := range op.Fields {
		attr := &schema.Schema{Required: f.Required, Optional: !f.Required, ForceNew: write, Description: f.Description, Sensitive: f.Key == "password" || f.Key == "code"}
		switch f.Kind {
		case "integer":
			attr.Type = schema.TypeInt
		case "number":
			attr.Type = schema.TypeFloat
		case "string":
			attr.Type = schema.TypeString
		case "integers":
			attr.Type = schema.TypeList
			attr.Elem = &schema.Schema{Type: schema.TypeInt}
		default:
			panic("unsupported OpenAPI field type: " + f.Kind)
		}
		if len(f.Enum) > 0 {
			attr.ValidateFunc = validation.StringInSlice(f.Enum, false)
		}
		if f.Pattern != "" {
			attr.ValidateFunc = validation.StringMatch(regexp.MustCompile(f.Pattern), "")
		}
		if f.Minimum != nil && f.Maximum != nil {
			attr.ValidateFunc = validation.IntBetween(*f.Minimum, *f.Maximum)
		}
		r.Schema[f.Name] = attr
	}
	if write {
		r.Description += " Submits once at create. Refresh and destroy make no remote changes."
		r.CreateContext = op.invoke
		r.ReadContext = schema.NoopContext
		r.DeleteContext = func(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
			d.SetId("")
			return nil
		}
	} else {
		r.ReadContext = op.invoke
	}
	return r
}

var pathSlot = regexp.MustCompile(`\{[^}]+\}`)

func (op operation) invoke(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	path := op.Path
	query := map[string]string{}
	var body map[string]interface{}
	for _, f := range op.Fields {
		value := d.Get(f.Name)
		if !f.Required {
			// Raw config distinguishes explicit zero/empty values from omitted inputs.
			raw := d.GetRawConfig()
			if raw.IsNull() {
				if _, ok := d.GetOkExists(f.Name); !ok {
					continue
				}
			} else if raw.GetAttr(f.Name).IsNull() {
				continue
			}
		}
		switch f.Location {
		case "path":
			// Each VDSina path has at most one slot. For PTR update/delete the spec
			// calls the slot ipID and the actual parameter ptrID.
			path = pathSlot.ReplaceAllStringFunc(path, func(string) string { return url.PathEscape(fmt.Sprint(value)) })
		case "query":
			query[f.Key] = fmt.Sprint(value)
		case "body":
			if body == nil {
				body = make(map[string]interface{})
			}
			body[f.Key] = value
		}
	}
	c := meta.(*client.Client)
	var payload interface{}
	if body != nil {
		payload = body
	}
	request := c.NewRequest(op.Method, path, payload).SetQueryParams(query)
	var response json.RawMessage
	if err := request.Do(ctx, &response); err != nil {
		return diag.FromErr(err)
	}
	var envelope struct {
		Status  string
		Message string `json:"status_msg"`
	}
	if err := json.Unmarshal(response, &envelope); err != nil {
		return diag.FromErr(err)
	}
	if envelope.Status != "ok" {
		return diag.Errorf("%s: %s (%s)", op.Name, envelope.Message, envelope.Status)
	}
	key := fmt.Sprintf("%s %s %s %s", op.Method, path, fmt.Sprint(query), op.Name)
	d.SetId(fmt.Sprintf("%x", sha256.Sum256([]byte(key))))
	return diag.FromErr(d.Set("response_json", string(response)))
}
