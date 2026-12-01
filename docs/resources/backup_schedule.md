# vdsina_backup_schedule

Manage a single schedule by `service_id` and `type`. For example, to retain
two weekly backups and start the job on Monday at hour 2:

```hcl
resource "vdsina_backup_schedule" "weekly" {
  service_id = vdsina_server.web.id
  type       = "week"
  left       = 2
  day        = 1
  hour       = 2
}
```

`left` accepts 1–7 and `hour` accepts 0–10. Omit `day` for a daily
schedule. Weekly schedules take a weekday from 1–7 and monthly schedules a
day from 1–31. Changing configuration replaces this interval’s schedule.
Destroy selects only the interval belonging to this resource.

Import with `terraform import vdsina_backup_schedule.weekly SERVICE_ID:week`.
