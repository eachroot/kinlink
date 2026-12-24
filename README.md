<a name="kinlink--设备中继"></a>

# <img src="site/assets/icon.svg" width="32" height="32" alt=""> KinLink

**English** · [简体中文](README.zh-CN.md) · [Website](https://kinlink.eachroot.org/) · [EachRoot](https://github.com/eachroot)

**Write on Android. Publish on Windows.**

Choose a site and send a draft from [KinPage Mobile](https://github.com/eachroot/kinpage-mobile). KinLink forwards it to [KinPage on Windows](https://kinpage.eachroot.org/). Your computer checks permissions, runs the publishing task and sends the result back to your phone.

**[Pair your devices →](https://docs.eachroot.org/kinlink/pair.html)** · [Send a draft](https://docs.eachroot.org/kinlink/send.html) · [Run your own relay](#run-your-own-relay)

<p align="center"><img src="site/assets/landscape.svg" width="420" alt="A phone and a desktop connected across a lake"></p>

## Pair with the official relay

You can use the hosted relay without deploying this repository. Create a site on Windows, install the [Android build](https://docs.eachroot.org/kinlink/android.html) and keep both devices online.

1. **Windows** — Enable **Mobile Remote** in **Settings → More Settings → Plugins** and open its settings. In the standalone 0.2.0 app, use **Settings → Mobile Remote**.
2. **Relay** — Set `https://kinlink.eachroot.com` as the relay address. Use the origin alone, without `/remote/v1`. Once connected, generate a fresh QR code. Keep the code and `kinlink://pair` link private.
3. **Android** — Open **Settings → Desktop connection → Pair desktop**. Scan the QR code or paste the link. Check the computer and relay before confirming.
4. **Check the connection** — Select the paired computer. It should be online and list your site. If the site is missing, check the selected desktop and its publishing permissions before sending a draft.

If you used the retired relay, check your pending tasks on Windows first. Set the new address and pair again. A saved pairing belongs to the original relay address.

## Follow a draft to publication

Choose **Publish** on Android, confirm the target site once, then open **Publish Tasks**. Once Windows accepts the draft, the phone can disconnect. Wait for the final result and open the article link to check what readers see.

| What you see | What to do |
| --- | --- |
| The phone lost the receipt | Reopen the original task on the same desktop. Keep the confirmed draft unchanged so a retry can reuse the operation ID. Starting a new submission can create a second article. |
| Desktop offline (`503`) | Reopen KinPage on Windows. Wait for it to reconnect, then check the same task. |
| Authorization failed (`401`) | Check the Windows device list and existing tasks before pairing again. Revoke a lost phone in Mobile Remote. |
| Desktop mismatch (`412`) | Check the relay, computer and selected library before resending. |

[Recover a receipt or check for duplicates](https://docs.eachroot.org/kinlink/send.html)

The [official relay health check](https://kinlink.eachroot.com/healthz) returns HTTP `204` with an empty body when the relay is reachable. Check the paired computer’s status separately on your phone.

## Run your own relay

Windows opens an outbound WebSocket over TLS (WSS). Android sends HTTPS requests to the same relay. KinLink keeps live connections in memory. Windows manages device permissions, drafts, the queue and receipts. Use a relay you trust because it forwards the device credential and request body.

The executable and container retain the name `kin-remote` for existing deployments. See the [self-hosting guide](https://docs.eachroot.org/hosting/kinlink.html) for a full connection test.

<a name="构建和测试"></a>

### Build and test locally

Use Go 1.27.4 as specified in [go.mod](go.mod). Run from the repository root.

```sh
go test ./...
go build -o kin-remote ./cmd/kin-remote
./kin-remote -listen 127.0.0.1:8781
```

In a second terminal, run `curl -i http://127.0.0.1:8781/healthz`. Expect HTTP `204` and an empty body. This checks the relay process. Pair test devices to check the full path.

<a name="docker-部署"></a>

### Deploy with Docker

[Compose](compose.yaml) builds the image from source. Put Nginx and the relay on the same existing private Docker network. Set `KINLINK_PROXY_NETWORK` to that network's name (default `my_net`). Nginx reaches `kin-remote:8781` over this network.

```sh
export RELAY_IMAGE_TAG="$(git rev-parse HEAD)"
docker compose config --quiet
docker compose build
docker compose up -d --no-build
```

1. Adapt the [Nginx virtual host](deploy/nginx/kinlink.eachroot.com.conf) to your hostname, certificate and upstream. The example expects proxied Cloudflare DNS and restricts origin traffic to Cloudflare. Match these rules to your own proxy setup.
2. Serve HTTPS and WSS directly on the relay host. Preserve `/remote/v1/` paths, queries, authorization, desktop IDs, `Idempotency-Key` and WebSocket upgrades. Avoid cross-host redirects, caching and credential logging.
3. Install the configuration, run `nginx -t` and reload Nginx. Replace the example host below. Expect `204`.

```sh
curl -fsS -o /dev/null -w '%{http_code}\n' https://relay.example.com/healthz
```

Enter the new HTTPS origin in Mobile Remote. Restart KinPage, check that it kept the address and [pair a test phone](https://docs.eachroot.org/kinlink/pair.html).

<a name="域名规划与切换验收"></a>

## Upgrade or change relay addresses

**Same address.** Upgrade the relay before either client. When moving from a separate legacy deployment, bring up the new container first, point Nginx at it and reload. Confirm public health before stopping the old container. Windows reconnects at the same origin, so the phone can keep its pairing and task IDs. To roll back, point `RELAY_IMAGE_TAG` at the previous local image tag and run `docker compose up -d --no-build`.

**New address.** Windows [derives the host identity](https://github.com/eachroot/kinpage/blob/main/windows/internal/remoteworkspace/host.go) from the relay origin and [binds permissions](https://github.com/eachroot/kinpage/blob/main/windows/internal/remoteworkspace/devices.go) to it. The previous phone connection cannot be reused.

1. Reconcile pending drafts and accepted jobs before switching. Keep their original receipts to avoid duplicate submissions.
2. Configure DNS, TLS and the proxy. Check `/healthz` for `204` and an authenticated WebSocket upgrade at `/remote/v1/connect`. Change the address on Windows, generate a new code and pair again.
3. Verify the workspace and submit a post with a picture to a test site. Simulate a lost receipt and retry with the same operation ID. Expect one task and one article.
4. Check for `503` while the desktop is offline. Reconnect and retrieve the task, then revoke the test phone and confirm that its credential returns `401`.

<a name="remotev1-接口"></a>

## Relay protocol

[KinPage for Windows](https://github.com/eachroot/kinpage) upgrades `GET /remote/v1/connect` to a WebSocket using its installation credential as a Bearer token. KinLink uses the SHA-256 digest of that credential to route requests.

Android generates a device token before pairing. It sends `Authorization: Bearer <device-token>` for the pairing request and reuses the same token for subsequent requests. The temporary code from the QR link goes in the JSON body of `POST pair`. All paths below are relative to `/remote/v1/desktops/{hostId}/`.

| Method and relative path | Purpose |
| --- | --- |
| `POST pair` | Send `{"code":"<pairing-code>","name":"<device-name>"}` to authorize the device. |
| `GET mobile/workspace` · `GET mobile/sites` | Read the desktop workspace and available sites |
| `GET mobile/articles` | Read the current list of published posts and saved drafts for the selected desktop |
| `POST mobile/publish-tasks` | Submit a confirmed post with an operation ID |
| `GET mobile/publish-tasks` · `GET mobile/publish-tasks/{taskId}` | List tasks or recover one receipt |

Use `X-KinLink-Desktop-Id`. During migration the relay also accepts `X-Kinpage-Desktop-Id`. If both appear, their values must match. Duplicate, comma-separated or conflicting values return `412` before forwarding. Pairing bodies, task bodies, operation IDs and WebSocket frames are unchanged.

[Request frames](internal/relay/protocol.go) contain `id`, `method`, `path`, `query`, `credential`, `desktopId`, `operationId` and `body`. The relay maps `Idempotency-Key` to `operationId`. Windows checks permissions and replies with the same `id`, a `status` and a `body`. Frame bodies use Base64. The [relay implementation](internal/relay/relay.go) returns `503` if the selected desktop is offline.
