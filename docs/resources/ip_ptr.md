# vdsina_ip_ptr

Manage one reverse DNS record. Set `ip_id` to the IP pool ID from
`vdsina_ips`, `ip` to the address within that subnet, and `host` to its
reverse DNS hostname. Changing the hostname updates the record in place.
Changing the parent or address replaces the record.

Import with `terraform import vdsina_ip_ptr.example IP_POOL_ID:PTR_RECORD_ID`.
The PTR record ID comes from `vdsina_api_get_ip_ptr_records`.
