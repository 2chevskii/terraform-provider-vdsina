package resources

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/2chevskii/terraform-provider-vdsina/internal/client"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

func PTRResource() *schema.Resource {
	return &schema.Resource{
		Description:   "Manage a PTR record within an IP pool address or subnet. Import as ip_id:ptr_id.",
		CreateContext: ptrCreate, ReadContext: ptrRead, UpdateContext: ptrUpdate, DeleteContext: ptrDelete,
		Importer: &schema.ResourceImporter{StateContext: schema.ImportStatePassthroughContext},
		Schema: map[string]*schema.Schema{
			"ip_id": {Type: schema.TypeInt, Required: true, ForceNew: true, ValidateFunc: validation.IntAtLeast(1)},
			"ip":    {Type: schema.TypeString, Required: true, ForceNew: true, ValidateFunc: validation.IsIPAddress},
			"host":  {Type: schema.TypeString, Required: true},
		},
	}
}

func ptrCreate(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	pool := d.Get("ip_id").(int)
	var result struct{ ID int }
	err := meta.(*client.Client).ServiceRequest(ctx, "POST", fmt.Sprintf("/ip.ptr/%d", pool), nil, map[string]interface{}{"ip": d.Get("ip"), "host": d.Get("host")}, &result)
	if err != nil {
		return diag.FromErr(err)
	}
	if result.ID <= 0 {
		return diag.Errorf("PTR creation acknowledged without a record ID; inspect the IP before retrying")
	}
	d.SetId(fmt.Sprintf("%d:%d", pool, result.ID))
	return ptrRead(ctx, d, meta)
}

func ptrIDs(id string) (int, int, error) {
	parent, child, ok := strings.Cut(id, ":")
	pool, e1 := strconv.Atoi(parent)
	record, e2 := strconv.Atoi(child)
	if !ok || e1 != nil || e2 != nil || pool <= 0 || record <= 0 {
		return 0, 0, fmt.Errorf("expected ip_id:ptr_id, got %q", id)
	}
	return pool, record, nil
}

func ptrRead(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	pool, id, err := ptrIDs(d.Id())
	if err != nil {
		return diag.FromErr(err)
	}
	var records []struct {
		ID       int
		IP, Host string
	}
	err = meta.(*client.Client).ServiceRequest(ctx, "GET", fmt.Sprintf("/ip.ptr/%d", pool), nil, nil, &records)
	if err != nil && !client.IsNotFound(err) {
		return diag.FromErr(err)
	}
	for _, record := range records {
		if record.ID == id {
			if err := d.Set("ip_id", pool); err != nil {
				return diag.FromErr(err)
			}
			if err := d.Set("ip", record.IP); err != nil {
				return diag.FromErr(err)
			}
			return diag.FromErr(d.Set("host", record.Host))
		}
	}
	d.SetId("")
	return nil
}

func ptrUpdate(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	_, id, err := ptrIDs(d.Id())
	if err != nil {
		return diag.FromErr(err)
	}
	err = meta.(*client.Client).ServiceRequest(ctx, "PUT", fmt.Sprintf("/ip.ptr/%d", id), nil, map[string]string{"host": d.Get("host").(string)}, nil)
	if err != nil {
		return diag.FromErr(err)
	}
	return ptrRead(ctx, d, meta)
}

func ptrDelete(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	_, id, err := ptrIDs(d.Id())
	if err != nil {
		return diag.FromErr(err)
	}
	err = meta.(*client.Client).ServiceRequest(ctx, "DELETE", fmt.Sprintf("/ip.ptr/%d", id), nil, nil, nil)
	if err != nil && !client.IsNotFound(err) {
		return diag.FromErr(err)
	}
	d.SetId("")
	return nil
}
