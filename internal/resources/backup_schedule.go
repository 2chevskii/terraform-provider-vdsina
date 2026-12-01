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

var scheduleTypes = []string{"day", "week", "month"}

func BackupScheduleResource() *schema.Resource {
	return &schema.Resource{
		Description:   "Own one daily, weekly or monthly schedule for a service. Import as service_id:type.",
		CreateContext: scheduleCreate, ReadContext: scheduleRead, DeleteContext: scheduleDelete,
		Importer: &schema.ResourceImporter{StateContext: schema.ImportStatePassthroughContext},
		Schema: map[string]*schema.Schema{
			"service_id": {Type: schema.TypeInt, Required: true, ForceNew: true, ValidateFunc: validation.IntAtLeast(1)},
			"type":       {Type: schema.TypeString, Required: true, ForceNew: true, ValidateFunc: validation.StringInSlice(scheduleTypes, false)},
			"left":       {Type: schema.TypeInt, Required: true, ForceNew: true, ValidateFunc: validation.IntBetween(1, 7)},
			"hour":       {Type: schema.TypeInt, Required: true, ForceNew: true, ValidateFunc: validation.IntBetween(0, 10)},
			"day":        {Type: schema.TypeInt, Optional: true, ForceNew: true, ValidateFunc: validation.IntBetween(1, 31)},
		},
		CustomizeDiff: func(ctx context.Context, d *schema.ResourceDiff, meta interface{}) error {
			if !d.NewValueKnown("type") || !d.NewValueKnown("day") {
				return nil
			}
			typ := d.Get("type").(string)
			day := d.Get("day").(int)
			if typ == "day" && day != 0 || typ == "week" && (day < 1 || day > 7) || typ == "month" && day < 1 {
				return fmt.Errorf("daily schedules omit day; weekly schedules require day 1–7 and monthly schedules require day 1–31")
			}
			return nil
		},
	}
}

type backupSchedule struct {
	Type            string
	Left, Hour, Day int
}

func schedulePath(id string) (string, string, int, error) {
	parent, typ, _ := strings.Cut(id, ":")
	service, err := strconv.Atoi(parent)
	if err != nil || service <= 0 || (typ != "day" && typ != "week" && typ != "month") {
		return "", "", 0, fmt.Errorf("expected service_id:day, service_id:week or service_id:month; got %q", id)
	}
	return fmt.Sprintf("/backup.schedule/%d", service), typ, service, nil
}

func schedules(ctx context.Context, c *client.Client, path string) (map[string]*backupSchedule, error) {
	var rows map[string]*backupSchedule
	err := c.ServiceRequest(ctx, "GET", path, nil, nil, &rows)
	return rows, err
}

func scheduleCreate(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	service := d.Get("service_id").(int)
	typ := d.Get("type").(string)
	path := fmt.Sprintf("/backup.schedule/%d", service)
	c := meta.(*client.Client)
	rows, err := schedules(ctx, c, path)
	if err != nil && !client.IsNotFound(err) {
		return diag.FromErr(err)
	}
	if rows[typ] != nil {
		return diag.Errorf("schedule already exists; import %d:%s", service, typ)
	}
	body := map[string]interface{}{"type": typ, "left": d.Get("left"), "hour": d.Get("hour")}
	if typ != "day" {
		body["day"] = d.Get("day")
	}
	if err = c.ServiceRequest(ctx, "POST", path, nil, body, nil); err != nil {
		return diag.FromErr(err)
	}
	d.SetId(fmt.Sprintf("%d:%s", service, typ))
	return scheduleRead(ctx, d, meta)
}

func scheduleRead(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	path, typ, service, err := schedulePath(d.Id())
	if err != nil {
		return diag.FromErr(err)
	}
	rows, err := schedules(ctx, meta.(*client.Client), path)
	if err != nil && !client.IsNotFound(err) {
		return diag.FromErr(err)
	}
	row := rows[typ]
	if row == nil {
		d.SetId("")
		return nil
	}
	for k, v := range map[string]interface{}{"service_id": service, "type": typ, "hour": row.Hour, "left": row.Left, "day": row.Day} {
		if err := d.Set(k, v); err != nil {
			return diag.FromErr(err)
		}
	}
	return nil
}

func scheduleDelete(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	path, typ, _, err := schedulePath(d.Id())
	if err != nil {
		return diag.FromErr(err)
	}
	// Omitting the type would delete every schedule for this service.
	err = meta.(*client.Client).ServiceRequest(ctx, "DELETE", path, map[string]string{"type": typ}, nil, nil)
	if err != nil && !client.IsNotFound(err) {
		return diag.FromErr(err)
	}
	d.SetId("")
	return nil
}
