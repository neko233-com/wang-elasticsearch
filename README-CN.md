# wang-elasticsearch

纯 Wang 实现的同步 Elasticsearch HTTP/JSON 客户端初版，
支持按类型构造 Get、Index（PUT）、Search（POST）请求。
路径安全转义，拒绝非法索引名及原始 URL 注入，限制响应大小；
支持 Content-Length 与基本 chunked 响应、保留 HTTP 状态及 JSON 错误体。

本轮使用 Apple Silicon 上的 Wang 1.0.9 release 编译器，
VM 与 native 定向测试均 6/6 通过。使用真实 localhost TCP
模拟服务端验证请求与响应，不等于真实 Elasticsearch 集群互操作。
只支持可信开发集群的明文 HTTP，尚不支持 HTTPS、认证、重定向、
连接池、Bulk、跨平台与 WBC 正式验收。详细边界见英文 README。

新增纯 `PlanGet`、`PlanIndex`、`PlanSearch` 方法/路径/正文描述，与既有明文请求构建共用校验，不接受可编辑描述作为网络授权。`CheckedJsonObject` 验证完整有界 UTF-8 对象、解码后唯一键、深度64/262144 token/每对象4096键，不转成浮点 DOM。原明文兼容行为保留。严格 ownership 及 stock0 VM/native 定向1/1、既有6/6各通过。

可选 [HTTPS 子包](https/README.md) 独立可信主机名/数字连接端点/DER CA，固定单索引 Get/Index/Search，显式 ApiKey/Bearer 仅在 TLS 信任之后发送，无自动重试、重定向或明文降级。根保留明确选择的本地明文兼容；实际 stock0 精确 v3 四行冷安装原生22/22，锁不变，严格12/428/61；AArch64 Kiri 上 Linux amd64 guest，独立合成 TLS 验证真实路径/正文/鉴权、信任、媒体/编码/trailer/JSON 重复和超限/超时/截断、无重放；无用户外部 archive/工具链、无真实集群、无物理 x64 性能或 WBC TLS 验收。详情见子包英文精确收据。

## Canonical migration receipt

Current source requires PascalCase aliases `Elasticsearch`, `ElasticsearchHttps`, `WangHttp`, `WangHttps`. Historical lower-alias dependency examples and old HTTP pins above remain historical proof only; current exact HTTP source efa2511f6d8a63b89f3a1be14b043e4e487c2206. CWANG=0 Mac retirement compiler19f2689062bb: root strict ownership clean, 7/7 existing local synthetic VM tests, optional HTTPS local same-candidate graph 10/340/52 ownership clean. No actual cloud/service or new native/TLS peer acceptance.
