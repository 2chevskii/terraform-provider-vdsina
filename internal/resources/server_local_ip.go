package resources

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/2chevskii/terraform-provider-vdsina/internal/client"
	"github.com/2chevskii/terraform-provider-vdsina/internal/models"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

func LocalIPResource() *schema.Resource {
	return &schema.Resource{
		Description:   "Manage the local IP of a server. Import by server ID.",
		CreateContext: localIPCreate, ReadContext: localIPRead, DeleteContext: localIPDelete,
		Importer: &schema.ResourceImporter{StateContext: schema.ImportStatePassthroughContext},
		Schema: map[string]*schema.Schema{
			"server_id": {Type: schema.TypeInt, Required: true, ForceNew: true, ValidateFunc: validation.IntAtLeast(1)},
			"ip":        {Type: schema.TypeString, Computed: true}, "netmask": {Type: schema.TypeString, Computed: true}, "mac": {Type: schema.TypeString, Computed: true},
		},
	}
}

func localIPPath(id string) (string, error) {
	server, err := strconv.Atoi(id)
	if err != nil || server <= 0 {
		return "", fmt.Errorf("invalid server ID %q", id)
	}
	return fmt.Sprintf("/server.ip.local/%d", server), nil
}

func getLocalIP(ctx context.Context, c *client.Client, path string) (models.ServerIPLocal, error) {
	var address models.ServerIPLocal
	err := c.ServiceRequest(ctx, "GET", path, nil, nil, &address)
	if client.IsNotFound(err) {
		return address, nil
	}
	return address, err
}

func waitLocalIP(ctx context.Context, c *client.Client, path string, present bool) error {
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()
	for {
		row, err := getLocalIP(ctx, c, path)
		if err != nil {
			return err
		}
		if (row.IP != "") == present {
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
		}
	}
}

func localIPCreate(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	id := strconv.Itoa(d.Get("server_id").(int))
	path, err := localIPPath(id)
	if err != nil {
		return diag.FromErr(err)
	}
	c := meta.(*client.Client)
	row, err := getLocalIP(ctx, c, path)
	if err != nil {
		return diag.FromErr(err)
	}
	if row.IP != "" {
		return diag.Errorf("local IP already exists; import server ID %s", id)
	}
	if err = c.ServiceRequest(ctx, "POST", path, nil, nil, nil); err != nil {
		return diag.FromErr(err)
	}
	d.SetId(id)
	if err = waitLocalIP(ctx, c, path, true); err != nil {
		return diag.FromErr(err)
	}
	return localIPRead(ctx, d, meta)
}

func localIPRead(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	path, err := localIPPath(d.Id())
	if err != nil {
		return diag.FromErr(err)
	}
	row, err := getLocalIP(ctx, meta.(*client.Client), path)
	if err != nil {
		return diag.FromErr(err)
	}
	if row.IP == "" {
		d.SetId("")
		return nil
	}
	id, _ := strconv.Atoi(d.Id())
	for k, v := range map[string]interface{}{"server_id": id, "ip": row.IP, "netmask": row.Netmask, "mac": row.MAC} {
		if err := d.Set(k, v); err != nil {
			return diag.FromErr(err)
		}
	}
	return nil
}

func localIPDelete(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	path, err := localIPPath(d.Id())
	if err != nil {
		return diag.FromErr(err)
	}
	c := meta.(*client.Client)
	err = c.ServiceRequest(ctx, "DELETE", path, nil, nil, nil)
	if err != nil && !client.IsNotFound(err) {
		return diag.FromErr(err)
	}
	if err == nil {
		if err = waitLocalIP(ctx, c, path, false); err != nil {
			return diag.FromErr(err)
		}
	}
	d.SetId("")
	return nil
}
