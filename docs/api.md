# JSON API

Available when whatmask runs as a web server (`whatmask --serve` or the Docker image).

```bash
curl "localhost:8080/api/calc?input=/24"
curl "localhost:8080/api/calc?input=192.168.1.0/24"
curl "localhost:8080/api/calc?input=2001:db8::1/48"
```

Rate limit: 60 requests per minute per client.

## `GET /api/calc?input=<value>`

`input` accepts the same values as the command line ([Usage](../README.md#usage)). The `mode` field identifies the result type.

### IPv4 mask: `"mode": "mask"`

Example: `?input=/24`

```json
{
  "mode": "mask",
  "cidr": 24,
  "netmask": "255.255.255.0",
  "hex": "0xffffff00",
  "wildcard": "0.0.0.255",
  "usable": 254
}
```

### IPv4 network: `"mode": "network"`

Example: `?input=192.168.1.100/24`

```json
{
  "mode": "network",
  "address": "192.168.1.100",
  "cidr": 24,
  "netmask": "255.255.255.0",
  "hex": "0xffffff00",
  "wildcard": "0.0.0.255",
  "network": "192.168.1.0",
  "broadcast": "192.168.1.255",
  "first": "192.168.1.1",
  "last": "192.168.1.254",
  "usable": 254
}
```

### IPv6 network: `"mode": "network6"`

Example: `?input=2001:db8::1/48`

```json
{
  "mode": "network6",
  "address": "2001:db8::1",
  "address_full": "2001:0db8:0000:0000:0000:0000:0000:0001",
  "cidr": 48,
  "network": "2001:db8::",
  "network_full": "2001:0db8:0000:0000:0000:0000:0000:0000",
  "last": "2001:db8:0:ffff:ffff:ffff:ffff:ffff",
  "last_full": "2001:0db8:0000:ffff:ffff:ffff:ffff:ffff",
  "total": "1208925819614629174706176",
  "type": "Global Unicast"
}
```

### Errors

Status 400 for invalid input, 429 when the rate limit is exceeded:

```json
{
  "error": "invalid input"
}
```

## `GET /api/version`

Returns the running version:

```json
{
  "version": "v1.2.0"
}
```
