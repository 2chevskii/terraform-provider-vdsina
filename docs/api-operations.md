# VDSina public API operations

The catalog follows [VDSina OpenAPI 1.4.0](https://userapi.vdsina.com/openapi.yaml).
GET operations are data sources. Writes are action resources: creation sends one
request and stores the API acknowledgement. Refresh and destroy only retain or
forget that acknowledgement. Changing an input or replacing the action submits
a new request. For example, replacing an order can create another paid service.
Use the ordinary managed resources when Terraform should own the remote lifecycle.
After a transport failure, check remote state before retrying a mutation.

Every entry exports `response_json`, the complete JSON response including any
service ID, payment link or token. Use `jsondecode(...response_json).data`.
Responses are marked sensitive and are stored in Terraform state. A 202 response
means queued. Use the corresponding GET data source to observe service state.
The provider uses bearer authentication. VDSina documents POST /auth as removed
from production. POST /register requires an existing partner token and code.

Use the attribute names below; required inputs are in **bold**. Backup schedules
have one action per documented shape; pass the matching day/week/month type.
Omitting type from delete_backup_schedule deletes all schedules for the service.
For update/delete PTR use the PTR record ID; list/create take the IP pool ID.

| Terraform type | HTTP operation | Inputs |
|---|---|---|
| `vdsina_api_get_account` | `GET /account` |  |
| `vdsina_api_get_balance` | `GET /account.balance` |  |
| `vdsina_api_get_limits` | `GET /account.limit` |  |
| `vdsina_api_register` | `POST /register` | **`email`**, **`code`** |
| `vdsina_api_get_server_groups` | `GET /server-group` |  |
| `vdsina_api_get_datacenters` | `GET /datacenter` |  |
| `vdsina_api_get_templates` | `GET /template` |  |
| `vdsina_api_get_server_plans` | `GET /server-plan/{groupID}` | **`group_id`** |
| `vdsina_api_get_ssh_keys` | `GET /ssh-key` |  |
| `vdsina_api_create_ssh_key` | `POST /ssh-key` | **`name`**, **`data`** |
| `vdsina_api_get_ssh_key` | `GET /ssh-key/{keyID}` | **`key_id`** |
| `vdsina_api_update_ssh_key` | `PUT /ssh-key/{keyID}` | **`key_id`**, **`name`**, **`data`** |
| `vdsina_api_delete_ssh_key` | `DELETE /ssh-key/{keyID}` | **`key_id`** |
| `vdsina_api_get_isos` | `GET /iso` |  |
| `vdsina_api_download_iso` | `POST /iso` | **`url`** |
| `vdsina_api_get_iso_download_status` | `GET /iso/{KEY}` | **`key`** |
| `vdsina_api_create_iso` | `POST /iso/{KEY}` | **`key`** |
| `vdsina_api_get_iso` | `GET /iso/{isoID}` | **`iso_id`** |
| `vdsina_api_delete_iso` | `DELETE /iso/{isoID}` | **`iso_id`** |
| `vdsina_api_get_servers` | `GET /server` |  |
| `vdsina_api_create_server` | `POST /server` | `name`, **`datacenter`**, **`server_plan`**, `template`, `backup`, `schedule`, `ssh_key`, `iso`, `host`, `cpu`, `ram`, `disk`, `gpu`, `ip4`, `ip_reserve` |
| `vdsina_api_get_server` | `GET /server/{serverID}` | **`server_id`** |
| `vdsina_api_update_server` | `PUT /server/{serverID}` | **`server_id`**, **`name`**, `autoprolong`, `reserve_ip`, `autorun` |
| `vdsina_api_delete_server` | `DELETE /server/{serverID}` | **`server_id`** |
| `vdsina_api_reboot_server` | `PUT /server.reboot/{serverID}` | **`server_id`**, `type` |
| `vdsina_api_reinstall_server` | `PUT /server.reinstall/{serverID}` | **`server_id`**, `template`, `ssh_key`, `host` |
| `vdsina_api_get_server_password` | `GET /server.password/{serverID}` | **`server_id`** |
| `vdsina_api_set_server_password` | `PUT /server.password/{serverID}` | **`server_id`**, **`password`** |
| `vdsina_api_change_server_plan` | `PUT /server.plan/{serverID}` | **`server_id`**, **`server_plan`**, `cpu`, `ram`, `disk`, `gpu` |
| `vdsina_api_prolong_server` | `PUT /server.prolong/{serverID}` | **`server_id`** |
| `vdsina_api_attach_server_iso` | `PUT /server.iso/{serverID}` | **`server_id`**, **`iso`** |
| `vdsina_api_detach_server_iso` | `DELETE /server.iso/{serverID}` | **`server_id`** |
| `vdsina_api_get_server_stats` | `GET /server.stat/{serverID}` | **`server_id`**, `from`, `to` |
| `vdsina_api_get_backups` | `GET /backup` |  |
| `vdsina_api_get_backup` | `GET /backup/{backupID}` | **`backup_id`** |
| `vdsina_api_update_backup` | `PUT /backup/{backupID}` | **`backup_id`**, **`name`**, `autoprolong` |
| `vdsina_api_delete_backup` | `DELETE /backup/{backupID}` | **`backup_id`** |
| `vdsina_api_create_backup` | `POST /backup/{serviceID}` | **`service_id`** |
| `vdsina_api_restore_backup` | `PUT /backup.restore/{backupID}` | **`backup_id`**, **`service`** |
| `vdsina_api_copy_backup` | `POST /backup.copy/{backupID}` | **`backup_id`**, **`datacenter`** |
| `vdsina_api_get_backup_schedule` | `GET /backup.schedule/{serviceID}` | **`service_id`** |
| `vdsina_api_create_backup_schedule_day` | `POST /backup.schedule/{serviceID}` | **`service_id`**, **`type`**, **`left`**, **`hour`** |
| `vdsina_api_create_backup_schedule_week` | `POST /backup.schedule/{serviceID}` | **`service_id`**, **`type`**, **`left`**, **`day`**, **`hour`** |
| `vdsina_api_create_backup_schedule_month` | `POST /backup.schedule/{serviceID}` | **`service_id`**, **`type`**, **`left`**, **`day`**, **`hour`** |
| `vdsina_api_delete_backup_schedule` | `DELETE /backup.schedule/{serviceID}` | **`service_id`**, `type` |
| `vdsina_api_download_backup` | `PUT /backup.download/{backupID}` | **`backup_id`** |
| `vdsina_api_get_server_local_ip` | `GET /server.ip.local/{serverID}` | **`server_id`** |
| `vdsina_api_create_server_local_ip` | `POST /server.ip.local/{serverID}` | **`server_id`** |
| `vdsina_api_delete_server_local_ip` | `DELETE /server.ip.local/{serverID}` | **`server_id`** |
| `vdsina_api_get_ips` | `GET /ip` |  |
| `vdsina_api_get_ip` | `GET /ip/{ipID}` | **`ip_id`** |
| `vdsina_api_get_ip_ptr_records` | `GET /ip.ptr/{ipID}` | **`ip_id`** |
| `vdsina_api_create_ip_ptr_record` | `POST /ip.ptr/{ipID}` | **`ip_id`**, **`ip`**, **`host`** |
| `vdsina_api_update_ip_ptr_record` | `PUT /ip.ptr/{ipID}` | **`ptr_id`**, **`host`** |
| `vdsina_api_delete_ip_ptr_record` | `DELETE /ip.ptr/{ipID}` | **`ptr_id`** |
| `vdsina_api_get_reserved_ip_services` | `GET /ip-reserve` |  |
| `vdsina_api_get_reserved_ip_service` | `GET /ip-reserve/{serviceID}` | **`service_id`** |
| `vdsina_api_delete_reserved_ip_service` | `DELETE /ip-reserve/{serviceID}` | **`service_id`** |
| `vdsina_api_get_additional_ip_services` | `GET /server-ip` |  |
| `vdsina_api_get_server_ips` | `GET /server.ip/{serverID}` | **`server_id`** |
| `vdsina_api_order_server_ips` | `POST /server.ip/{serverID}` | **`server_id`**, **`type`**, **`address_count`** |
| `vdsina_api_delete_server_ips` | `PUT /server.ip/{serverID}` | **`server_id`**, **`type`**, **`delete`** |
| `vdsina_api_get_additional_ip_service` | `GET /server-ip/{serviceID}` | **`service_id`** |
| `vdsina_api_delete_additional_ip_service_addresses` | `PUT /server-ip/{serviceID}` | **`service_id`**, **`delete`** |
| `vdsina_api_delete_additional_ip_service` | `DELETE /server-ip/{serviceID}` | **`service_id`** |
| `vdsina_api_get_dns_services` | `GET /dns` |  |
| `vdsina_api_create_dns_service` | `POST /dns` | **`name`**, `ip` |
| `vdsina_api_get_dns_service` | `GET /dns/{serviceID}` | **`service_id`** |
| `vdsina_api_delete_dns_service` | `DELETE /dns/{serviceID}` | **`service_id`** |
| `vdsina_api_get_dns_records` | `GET /dns.record/{serviceID}` | **`service_id`** |
| `vdsina_api_create_dns_record` | `POST /dns.record/{serviceID}` | **`service_id`**, **`host`**, **`type`**, `priority`, `tag`, **`value`** |
| `vdsina_api_update_dns_record` | `PUT /dns.record/{recordID}` | **`record_id`**, `priority`, `tag`, **`value`** |
| `vdsina_api_delete_dns_record` | `DELETE /dns.record/{recordID}` | **`record_id`** |
| `vdsina_api_get_operations` | `GET /operation` | `from`, `to` |
| `vdsina_api_create_operation` | `POST /operation` | **`summ`** |
| `vdsina_api_get_operation` | `GET /operation/{operationID}` | **`operation_id`** |
| `vdsina_api_delete_operation` | `DELETE /operation/{operationID}` | **`operation_id`** |
