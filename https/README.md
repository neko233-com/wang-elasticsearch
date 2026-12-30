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
access rejects. Actual exact cold package/runtime receipt below; no production claim.

Official [authentication](https://www.elastic.co/docs/api/elasticsearch/authentication),
[REST conventions](https://www.elastic.co/docs/reference/elasticsearch/rest-apis/api-conventions),
[Get](https://www.elastic.co/docs/api/elasticsearch/operation/operation-get),
[Index](https://www.elastic.co/docs/api/elasticsearch/operation/operation-index).

## Actual stock0 installed native receipt

Root/HTTPS source `799a98346f2b7fa48d69bb1a8ea89dec65443db2` plus HTTP
root/HTTPS `94b242b6d8e571b53cdffc1791e47a37dfd76d4a`, exact four-row v3
cold lock SHA256 `fea6d5cfdab5a1a298e0337aa09e0ca75423638871a872d95b9141730c40742d`
unchanged. Strict12/428/61; compiler Wang1.0.10 SHA256
`f7ccb9242241c86021b59973947b904c161ef6453d13c1d9850f3309998db9c6`,
public core8b3b3140. Clean HOME/Git-only PATH, Git network disabled after
acquisition, no external archive/compiler/SDK; actual child only CWANG0
and empty PATH. Static ELF x64
`d6c66a8840ca7a98cde545fca21288f298bdf6f6c7dccf736c545c65ed80a42d`,
independent offline maintainer Go peer SHA256
`c26069b86f21cf7ce6ee5c2a4a3016ecd8f8a03a9654770dd1ceb700cb75bc58`.

Actual cached Ubuntu24.04 Linux amd64 target guest on physical AArch64
Kiri, network-none/1CPU/256MiB, **22/22** synthetic modes: exact GET/index/search
paths/body/ApiKey and Bearer, invalid scope/index/ID/auth/document before dial,
wrong CA/name before application, status/redirect without replay, malformed
and duplicate JSON, wrong/duplicate media/coding, representation trailer,
oversize/stall/truncated. No external service, real credentials, cluster
durability, other platforms, VM/WBC TLS, or physical x64 throughput claim.
The historical HTTP root WBC E_VIRTUAL_SIGNATURE predispatch issue remains
separate; no WBC acceptance claimed here. Owned scratch/container cleaned.

## Canonical migration receipt

Current source requires PascalCase aliases `Elasticsearch`, `ElasticsearchHttps`, `WangHttp`, `WangHttps`. Historical lower-alias dependency examples and old HTTP pins above remain historical proof only; current exact HTTP source efa2511f6d8a63b89f3a1be14b043e4e487c2206. CWANG=0 Mac retirement compiler19f2689062bb: root strict ownership clean, 7/7 existing local synthetic VM tests, optional HTTPS local same-candidate graph 10/340/52 ownership clean. No actual cloud/service or new native/TLS peer acceptance.

## Exact canonical installed receipt

Current immutable public source 9ddbe76f5fd493358c4cc505da98c8802df3dccf, exact application v3 lock 9241a20945b7b3580f9b07dac1bdd49ddf87265d489ea151524f210c0bdf5073 unchanged, strict retirement19f2689 CWANG=0 Git-only PATH with network denied after acquisition: ok: 11 module(s), 341 function(s), 52 struct(s); ownership: ok (single-owner model). No actual live service/new native claim.
