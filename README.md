# gonionoo

Go wrapper for Onionoo - Tor network status protocol (https://onionoo.torproject.org/)

Written by Eran Sandler (@erans) http://eran.sandler.co.il

Requires Go 1.27 or newer (no third-party dependencies).

## Install

```sh
go get github.com/erans/gonionoo
```

## Usage

```go
package main

import (
	"fmt"
	"log"

	"github.com/erans/gonionoo"
)

func main() {
	summary, lastModified, err := gonionoo.GetSummary(map[string]string{
		"lookup": "00045153816F644E78AD61BD2EDEFC7DA28587A4",
	}, "")
	if err != nil {
		log.Fatal(err)
	}

	for _, relay := range summary.Relays {
		fmt.Println(relay.Nickname, relay.Fingerprint, relay.Running)
	}
	fmt.Println("Last-Modified:", lastModified)
}
```

Other methods: `GetDetails`, `GetBandwidth`, `GetWeights`, `GetClients`, `GetUptime`.
Each takes the query parameters (see the parameter list in the
[protocol](https://metrics.torproject.org/onionoo.html#parameters)) and the
`Last-Modified` value from a previous call to send as `If-Modified-Since`.
Pass an empty string to skip the caching header.

## Supported protocol versions

Supports Onionoo protocol versions 6.1 through 8.3. Read more about the
protocol [here](https://metrics.torproject.org/onionoo.html#versions_4_1).

Compatibility notes:

- Queries use the `lookup` parameter. `fingerprint` was removed in protocol
  v7.0 and is rejected with 400 by current servers.
- Both `as_number` (v6.1) and `as` (v6.2+) are decoded, as are `host_name` and
  its replacements `verified_host_names`/`unverified_host_names`.
- Parameters added after 6.1 (`os`, `as_name`, `first_seen_since`,
  `last_seen_since`) are validated locally but will be rejected by servers
  that predate them.
- Graph history documents are decoded into `map[string]GraphHistory` keyed by
  the time period. Periods removed in v7.0/v8.0 (`1_week`, `3_days`, and the
  `3_months` → `6_months` rename in clients documents) simply won't appear.

# License
See [LICENSE](https://github.com/erans/gonionoo/blob/master/LICENSE)
