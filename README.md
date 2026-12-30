# wang-elasticsearch

Synchronous Elasticsearch HTTP/JSON client written in Wang. Version 0.1.0 is a
bounded, verified plaintext transport subset, not a complete production driver.
For use with trusted development clusters only.

## Example

```wang
import "../wang-elasticsearch/src/Lib.wang" as elastic;

fn main() {
    var client = elastic.NewClient("127.0.0.1", 9200, 1048576, 3000);
    var result = elastic.Index(client, "games", "battle-1", r#"{"name":"Arena"}"#);
    Assert(result.Ok);
    var stored = elastic.Get(client, "games", "battle-1");
    Assert(stored.Ok);
    Io.Println(stored.Body);
    var search = elastic.Search(client, "games", r#"{"query":{"match_all":{}}}"#);
    Assert(search.Ok);
    Io.Println(search.Body);
}
```

* Typed Get, Index (PUT), Search (POST). Index names use a conservative ASCII
  lowercase subset and document IDs are percent-encoded as one UTF-8 path
  segment. No raw URL/query/header injection API.
* Request/response JSON object validation with bounded scanner. JSON bodies
  and Content-Length use byte length. Responses preserve HTTP status and JSON
  body for API errors. Malformed/unsupported responses return explicit codes.
* HTTP/1.1 Content-Length or simple chunked framing; reject conflicting
  lengths, duplicate Content-Length and unsupported encodings.
* Limits: 16 MiB maximum configurable down, 8 KiB per line, 32 KiB combined
  headers, 64 header entries, 4096 chunks, 64 JSON nesting depth and one
  million JSON tokens. No connection pooling; one request owns one socket.

## Limitations

Plain HTTP only, no TLS/HTTPS, credentials, API keys, Bearer auth or redirects.
No automatic fallback from TLS. No host URL/path acceptance, IPv6 or
proxy support. Modern Elasticsearch deployments commonly require TLS and
authentication; this driver cannot connect to such defaults.
The address must explicitly identify a trusted plaintext broker/cluster.
No production transport retries, streaming bulk API, compression, chunk
extensions or trailers. Responses require explicit length or chunked; no
close-delimited responses, informational responses or HTTP/2. Net I/O errors
may trap before recoverable results; initial connect/total request duration
are not bounded by the socket timeout. This is a synchronous single connection
interface with a simple bytewise header reader.

## Verification (2026-12-28)

Wang 1.0.9 release compiler, Apple Silicon: `wang test . --strict -j 1`
6 passed; `wang test . --strict --native -j 1` 6 passed, 0 unsupported.
Tests include localhost TCP peer with actual request bytes, JSON/error statuses,
chunked responses, content-length smuggling rejection, response bounds,
percent-encoding and unsupported compression. No real Elasticsearch cluster,
WBC, Linux or Windows verification performed. Uses PascalCase @Test and
only var declarations, compatible with the upcoming const/var migration.

Reference: [Elasticsearch API](https://www.elastic.co/docs/api/elasticsearch/).

MIT license.

### Shared operation planning

`PlanGet(index,id,limit)`, `PlanIndex(index,id,document,limit)` and
`PlanSearch(index,query,limit)` are pure typed method/path/body descriptors
using the same validation as the original plaintext request builders. No
caller plan is accepted as transport authority. `CheckedJsonObject` validates
bounded whole UTF-8 object grammar and unique decoded keys, depth64,
262144 tokens and 4096 keys per object without a numeric DOM coercion.
The legacy plaintext helpers retain their original behavior. Targeted
strict ownership and stock0 VM/native plan1/1 and existing6/6 each passed.

Optional [verified HTTPS child](https/README.md) provides fixed-index Get/Index/Search
with explicitly trusted name, numeric dial endpoint and DER CA, caller-issued
ApiKey/Bearer after verified TLS, no redirect/retry/downgrade; root remains local
plaintext compatibility. Actual exact cold stock0 installed synthetic native22/22 (Linux amd64 target guest on physical AArch64 Kiri), four-row lock unchanged, no external archive/toolchain or real cluster; see child exact receipt.

## Canonical migration receipt

Current source requires PascalCase aliases `Elasticsearch`, `ElasticsearchHttps`, `WangHttp`, `WangHttps`. Historical lower-alias dependency examples and old HTTP pins above remain historical proof only; current exact HTTP source efa2511f6d8a63b89f3a1be14b043e4e487c2206. CWANG=0 Mac retirement compiler19f2689062bb: root strict ownership clean, 7/7 existing local synthetic VM tests, optional HTTPS local same-candidate graph 10/340/52 ownership clean. No actual cloud/service or new native/TLS peer acceptance.
