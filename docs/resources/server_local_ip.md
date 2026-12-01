# vdsina_server_local_ip

Set `server_id` to the numeric server ID. Creation waits for VDSina to assign
the local `ip`, `netmask` and `mac`. Destroy releases the local address and
waits for its removal. If the server already has a local IP, import it with
`terraform import vdsina_server_local_ip.example SERVER_ID`.
