# <img src="site/assets/icon.svg" width="32" height="32" alt=""> KinLink 邻通

[English](README.md) · **简体中文** · [官网](https://kinlink.eachroot.org/zh/) · [EachRoot 森邻](https://github.com/eachroot)

**手机写稿，电脑发布。**

在 [KinPage Mobile 邻页移动端](https://github.com/eachroot/kinpage-mobile)选择站点并提交稿件。邻通把请求转给 [Windows 版邻页](https://kinpage.eachroot.org/zh/)，电脑核对权限、执行发布，再把结果传回手机。

**[扫码配对 →](https://docs.eachroot.org/zh/kinlink/pair.html)** · [交稿与查询进度](https://docs.eachroot.org/zh/kinlink/send.html) · [自建中继](#自建中继)

<p align="center"><img src="site/assets/landscape.svg" width="420" alt="湖畔的手机与电脑相连"></p>

## 用官方中继配对

使用官方中继无需部署本仓库。先在 Windows 版邻页创建站点，在手机上安装 [Android 测试版](https://docs.eachroot.org/zh/kinlink/android.html)。配对时让两台设备保持在线。

1. **打开手机远程**　在 Windows 版邻页的「设置 → 更多设置 → 插件」里启用「手机远程」，打开它的设置。独立版 0.2.0 的入口是「设置 → 手机远程」。
2. **连接中继**　地址填 `https://kinlink.eachroot.com`，末尾不要加 `/remote/v1`。连接成功后生成新的配对二维码。二维码和 `kinlink://pair` 链接只供本人使用。
3. **手机扫码**　在 Android 上打开「设置 → 桌面连接 → 与电脑配对」，扫码或粘贴配对链接。核对电脑和中继地址后确认授权。
4. **核对站点**　在手机上选中刚配对的电脑。电脑应显示在线，站点列表里能找到要发布的站点。找不到时，先核对所选电脑和站点发布权限。

旧官方中继已停用。如果还在用旧地址，先在电脑上核对尚未完成的任务，再改用新地址重新扫码。原配对只对原中继地址有效。

## 从交稿到发布

手机上点「发布」，核对目标站点，确认一次后打开「发布任务」。电脑受理后，手机即可断开连接。等任务完成，再打开文章链接检查读者看到的内容。

| 遇到的情况 | 怎么处理 |
| --- | --- |
| 手机没收到回执 | 选中原来的电脑，重新打开原任务。不要改动已确认的稿件，这样重试时就会沿用原操作 ID。重新提交可能导致重复发文。 |
| 电脑离线（`503`） | 重新打开 Windows 版邻页，等中继重连后查询原任务。 |
| 授权失效（`401`） | 重新配对前，先核对电脑上的设备列表和已有任务。手机丢失时，在「手机远程」里撤销该设备的授权。 |
| 电脑不匹配（`412`） | 先核对中继、电脑和当前资料库，再决定是否重试。 |

[找回回执与排查重复发文](https://docs.eachroot.org/zh/kinlink/send.html)

[官方中继健康检查](https://kinlink.eachroot.com/healthz)返回 HTTP `204` 且响应体为空，表示中继可达。要确认配对的电脑是否在线，请在手机上查看它的连接状态。

## 自建中继

Windows 主动建立加密 WebSocket（WSS）连接。手机通过 HTTPS 把请求发往同一个中继。邻通在内存中维护在线连接，电脑管理设备授权、稿件、发布队列和回执。中继会转发设备凭据和请求正文，请选择可信的服务。

为兼容已有部署，程序和容器沿用 `kin-remote` 这个名称。完整的设备联调步骤见[自建指南](https://docs.eachroot.org/zh/hosting/kinlink.html)。

### 构建和测试

使用 [go.mod](go.mod) 指定的 Go 1.27.4，在仓库根目录运行。

```sh
go test ./...
go build -o kin-remote ./cmd/kin-remote
./kin-remote -listen 127.0.0.1:8781
```

另开一个终端运行 `curl -i http://127.0.0.1:8781/healthz`。预期返回 HTTP `204`，响应体为空。健康检查只确认中继进程可用，完整链路还要用测试设备配对验证。

### Docker 部署

[Compose](compose.yaml) 从源码构建镜像。Nginx 和中继要接入同一个已有的私有 Docker 网络。用 `KINLINK_PROXY_NETWORK` 指定网络名，默认是 `my_net`。Nginx 通过这个网络访问 `kin-remote:8781`。

```sh
export RELAY_IMAGE_TAG="$(git rev-parse HEAD)"
docker compose config --quiet
docker compose build
docker compose up -d --no-build
```

1. 按实际部署调整 [Nginx 站点配置](deploy/nginx/kinlink.eachroot.com.conf)中的域名、证书与上游地址。示例使用 Cloudflare 代理，只接受来自 Cloudflare 的回源请求。请按自己的代理环境调整回源规则。
2. 配置 Nginx，直接处理发往中继域名的 HTTPS 和 WSS 请求，保留 `/remote/v1/` 路径、查询参数、授权头、桌面标识、`Idempotency-Key` 和 WebSocket Upgrade。避免跨域跳转、缓存回执或在日志里记录凭据。
3. 安装站点配置，执行 `nginx -t` 后重载 Nginx。用实际域名替换下方示例，预期返回 `204`。

```sh
curl -fsS -o /dev/null -w '%{http_code}\n' https://relay.example.com/healthz
```

在「手机远程」里填写新的 HTTPS 源地址。重启邻页，确认地址仍然正确，再[配对测试手机](https://docs.eachroot.org/zh/kinlink/pair.html)。

## 域名规划与切换验收

**同一地址升级**　先升级中继，再升级手机端和电脑端的邻页。从独立的旧部署切换时，先启动新容器，再将 Nginx 上游指向新容器并重载。公网健康检查通过后再停旧容器。电脑会通过原地址重连，手机可继续使用原配对和任务 ID。回退时，将 `RELAY_IMAGE_TAG` 设为本机保留的上一版镜像标签，运行 `docker compose up -d --no-build`。

**更换中继地址**　Windows 根据中继源地址[派生主机标识](https://github.com/eachroot/kinpage/blob/main/windows/internal/remoteworkspace/host.go)，[设备授权](https://github.com/eachroot/kinpage/blob/main/windows/internal/remoteworkspace/devices.go)也绑定这个地址。切换后手机无法复用原连接。

1. 切换前核对待发稿件和已受理任务，保留原回执，避免重复提交。
2. 配好 DNS、TLS 和代理，确认 `/healthz` 返回 `204`、`/remote/v1/connect` 可建立经过认证的 WebSocket 连接。在电脑上更新中继地址，生成新的配对码并重新扫码。
3. 核对工作区，向测试站点提交一篇带图稿件。模拟回执丢失后使用同一操作 ID 重试，应只产生一个任务、一篇文章。
4. 确认电脑离线时返回 `503`，重连后能查到原任务。撤销测试手机的授权，再用原凭据请求，应返回 `401`。

## /remote/v1 接口

[Windows 版邻页](https://github.com/eachroot/kinpage)通过 `GET /remote/v1/connect` 升级到 WebSocket，使用安装凭据作为 Bearer 令牌。中继用该凭据的 SHA-256 摘要定位目标电脑。

手机在配对前生成设备令牌。配对请求使用 `Authorization: Bearer <device-token>`，后续请求沿用同一个设备令牌。二维码里的临时配对码放在 `POST pair` 的 JSON 请求体中。以下路径均以 `/remote/v1/desktops/{hostId}/` 开头。

| 方法和相对路径 | 用途 |
| --- | --- |
| `POST pair` | 发送 `{"code":"<pairing-code>","name":"<device-name>"}` 申请设备授权 |
| `GET mobile/workspace` · `GET mobile/sites` | 读取工作区和可选站点 |
| `GET mobile/articles` | 获取目标桌面当前的已发布文章与已保存草稿列表 |
| `POST mobile/publish-tasks` | 携带操作 ID 提交已确认的稿件 |
| `GET mobile/publish-tasks` · `GET mobile/publish-tasks/{taskId}` | 列出任务或找回单个任务的回执 |

桌面标识使用 `X-KinLink-Desktop-Id`，过渡期兼容 `X-Kinpage-Desktop-Id`。两者同时出现时值必须相同。同名请求头重复、值含逗号或新旧值冲突时，中继返回 `412` 并停止转发。配对和任务的请求体、操作 ID 与 WebSocket 帧保持不变。

[请求帧](internal/relay/protocol.go)包含 `id`、`method`、`path`、`query`、`credential`、`desktopId`、`operationId` 和 `body`。中继将 `Idempotency-Key` 映射到 `operationId`。桌面核对权限后，用相同的 `id` 返回 `status` 和 `body`。帧中的 `body` 使用 Base64 编码。电脑离线时，[中继](internal/relay/relay.go)返回 `503`。
