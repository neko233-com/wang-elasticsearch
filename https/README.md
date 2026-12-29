# wang-elasticsearch-https

Separate optional verified HTTPS adapter; the root remains TLS-free and its
legacy plaintext functions are explicitly selected local/testing APIs, never
a fallback. Official stock `CWANG=0`, compiler-owned TLS provider only.

`NewEndpoint(trustedName,dialEndpoint,index,caDer,timeoutMs,maxResponseBytes)`
accepts independently trusted configuration: exact DNS name, canonical
numeric IPv4:port, fixed single concrete index (not wildcard/multi-index),
explicit copied DER CA, deadline 1–60000ms, response wire cap 128B–4MiB.
No caller-derived URL, hostname lookup, system trust, proxy, redirects,
plaintext fallback, external archive, credentials stored in endpoint or
new endpoint from server messages. Checked private state cannot be accessed
from outside the module; caller must choose trusted scope.

- `GetVerified(endpoint,scheme,token,id)`: fixed GET /{index}/_doc/{id}.
- `IndexVerified(endpoint,scheme,token,id,document)`: fixed PUT exact ID.
- `SearchVerified(endpoint,scheme,token,query)`: fixed POST /{index}/_search.

Only caller's approved runtime `ApiKey` encoded base64 or `Bearer` token68
subset (1–4096 ASCII bytes, trailing padding only) is accepted, no automatic
credential discovery or logging. Request emitted only after verified TLS,
one dispatch, no redirect/replay. Pure root plans share exact path/id escaping;
secure JSON object validates UTF-8 whole grammar, depth64, 262144 tokens,
4096 decoded unique keys/object, request up to1MiB wire (headers included).
No arbitrary SQL/HTTP/path/header/transport descriptor.

`Response.Ok` means expected status (200; Index 200/201) and complete bounded
UTF-8 JSON object with unique keys and accepted application/json media,
identity coding; raw body exact, no numeric coercion, no business/cluster
durability, semantic response-field validation, replication or exactly-once
claim. `TransportOk` indicates complete framed HTTP, not ES success.
After attempted dispatch, malformed/oversize/truncated/timeout is unknown;
unexpected authenticated status on Index conservatively unknown even if
HTTP completed. Failure bodies and raw peer errors discarded, fixed codes
only. Never replay automatically or infer no mutation; explicitly reconcile.
No real ES cluster, external service, credentials, transport TLS VM/WBC,
or unverified platforms.

Exact dependency: HTTP root+HTTPS `94b242b6d8e571b53cdffc1791e47a37dfd76d4a`.
The child and own root share one reviewed exact git snapshot. Consumer v3
install both child aliases/root aliases together; maintain exact four rows.
See `scripts/RunNativeGate.sh` (reviewed absolute compiler, default stock0,
independent prebuilt peer or explicit maintainer offline Go preparation,
Git-only compiler PATH and offline Git after acquisition). Source preflight
strict12/428/61 and stock Linux amd64 crosslink, private certificate external
access rejects. Actual cold package/runtime receipt remains pending until
independent gate; no fake production claim.

Official [authentication](https://www.elastic.co/docs/api/elasticsearch/authentication),
[REST conventions](https://www.elastic.co/docs/reference/elasticsearch/rest-apis/api-conventions),
[Get](https://www.elastic.co/docs/api/elasticsearch/operation/operation-get),
[Index](https://www.elastic.co/docs/api/elasticsearch/operation/operation-index).
