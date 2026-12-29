# カバレッジの詳細

[英語版](coverage.md) | **日本語**

[README のカバレッジの表](../README.ja.md#カバレッジ) を仕様ごとに補足する。`scc` が何を調べ、何を runtime の話として対象外にしているかをまとめた。

## WIT-SVID

[WIT-SVID](https://github.com/spiffe/spiffe/blob/main/standards/WIT-SVID.md) は 2026 年 7 月に spec set へ追加された 3 つ目の SVID 型。IETF WIMSE の Workload Identity Token を SPIFFE 向けにサブプロファイル化したもので、`cnf` claim に載せた workload の公開鍵をその SPIFFE ID に束ねる JWS 署名付き JWT。JWT-SVID と違って bearer token ではないため規約がいくつも反転する。一番わかりやすいのは `aud` で、JWT-SVID では必須、WIT-SVID では禁止。

`scc` が見るのはトークンの形だけ。WIT-SVID の提示時に必ず伴う proof of possession は runtime の話なのでスコープ外、署名検証も同様。

`WIT-SVID.md` は `spiffe/spiffe` 上で **Stability: Incubating** に分類されている。破壊的変更は避けられるが、実装からのフィードバック次第では入りうる、という段階。`SPIFFE_Filesystem_Delivery.md`、`SPIFFE_Broker_Endpoint.md`、`SPIFFE_Workload_API.md` の WIT-SVID Profile (§7) も Incubating で、[カバレッジの表](../README.ja.md#カバレッジ) のほかの仕様は Stable。

trust bundle 側では WIT の署名鍵が `use` を `wit-svid` にした JWK entry として公開される (`WIT-SVID.md` §6.1)。`scc bundle` は `x509-svid` / `jwt-svid` に加えてこの値を受理し、該当 entry に `kid` を要求し、鍵付き entry 間で `kid` が衝突していないかを検査する。

Workload API の `FetchJWTBundles` と `FetchWITBundles` が返す bundle は SPIFFE bundle ではなく、ただの JWK Set (SPIRE は `use` を付けない)。これには `scc workload-bundle --profile jwt|wit` を使う。

## Bundle Map

[SPIFFE Bundle Map](https://github.com/spiffe/spiffe/blob/main/standards/SPIFFE_Trust_Domain_and_Bundle.md#5-spiffe-bundle-map) (`SPIFFE_Trust_Domain_and_Bundle.md` §5) は trust domain 名をキーに bundle を並べた `trust_domains` オブジェクト。`scc bundle-map` は内包する各 bundle に対して `scc bundle` と同じ検査を丸ごと走らせ、どの trust domain 由来の assertion かを各行に明示した上で、map 自身の句を上乗せする。

- `trust_domains` は MUST で必須。ただし空でもよい。
- 各キーは有効な trust domain 名でなければならない。§5.1.1 がその判断を `SPIFFE-ID.md` §2 に委ねているので、SPIFFE ID の authority を検査するのと同じ句をそのままキーに適用している。
- trust domain 名は一意でなければならない。ここは素直に JSON を unmarshal しただけでは検出できない唯一の句で、Go を含む多くのパーサは重複キーの最後のものを黙って採用してしまう。そのため `scc` は生バイト列を token レベルで走査し直している。§6.3 が理由を書いている通り、名前が重複すると誤った trust anchor で SVID が検証されうる。
- map の中の bundle は `spiffe_refresh_hint` を SHOULD で省略する。単体の bundle とは逆向きの要求で、refresh hint は map 全体に掛かるものだから。

`kid` の一意性は bundle 単位のままなので、別々の trust domain が同じ `kid` を使っていても衝突扱いにはならない。

## Federation

[SPIFFE Federation](https://github.com/spiffe/spiffe/blob/main/standards/SPIFFE_Federation.md) は、ある trust domain が別の trust domain の trust bundle を手に入れるための仕組み。相手側が *bundle endpoint* に bundle を公開し、こちらの client がそれを取りに行く。この仕様のほとんどは runtime の話 — TLS ハンドシェイク、証明書検証、HTTP GET、リダイレクト追従 — なのでスコープ外。`scc federation` が見るのは接続が始まる前に存在しているもの、つまり **bundle endpoint 設定** そのもの。§5.1 が「bundle を取得する前に client が持っていなければならない」と定めているパラメータ群。

仕様はそのパラメータを定義しているが、シリアライズ形式は定義していない。だから `scc federation` はファイルではなくフラグを取る。設定ファイル形式を勝手に決めれば、仕様が一度も規定していない shape を検査することになってしまう。

```bash
# Figure 4 の例: self-serving でない https_spiffe endpoint
scc federation \
  --url 'https://example.com/production/bundle.json' \
  --profile https_spiffe \
  --trust-domain prod.example.com \
  --endpoint-spiffe-id 'spiffe://example.com/spiffe-bundle-server'
```

チェックする内容:

- §5.1 の 3 パラメータが揃っているか。欠けている場合は usage error ではなく report 上の compliance 違反として出す。欠けていること自体が違反している要求そのものだから。
- trust domain 名が trust domain 名として妥当か。bundle map がキーに適用しているのと同じ `SPIFFE-ID.md` §2 の句を使う。
- profile が §5.2 の定義する 2 つのいずれかか。bundle の `use` が未知の値だった場合は §4.2.2 が「consumer は無視せよ」と書いているので SHOULD 止まりだが、profile にはその逃げ道がない。transport と認証方式そのものを指す名前なので、知らない profile では接続自体が成立しない。
- endpoint URL の scheme が `https` で、authority に userinfo が入っていないか (§5.2.1.1 と §5.2.2.1 が両 profile に対して同じ文言で要求している)。
- `https_spiffe` では endpoint server の SPIFFE ID が設定されているか (§5.2.2.2)。設定されていればその ID に `scc id` と同じ検査を丸ごと掛ける。
- `https_web` なのに `https_spiffe` 用のパラメータを持っている場合は WARN。§5.2.1.2 の MUST NOT が縛っているのは profile であって設定を書く運用者ではないので failure にはしない。ただし `https_web` に endpoint SPIFFE ID が付いているのはほぼ確実に profile の設定ミスで、client は気づかないまま Web PKI で endpoint を認証してしまう。
- **self-serving** な endpoint — 自分が配る bundle と同じ trust domain に自分の SPIFFE ID が属している endpoint — には、初回取得用の bootstrap bundle が要る。渡されていればそれを trust bundle として full の検査に掛ける。self-serving *でない* 場合、§5.2.2.2 は endpoint の trust domain を別途設定すると書いており、それは設定 1 件からは確認しようがないので、`scc` は空虚な結果を出さず黙る。

## Workload Endpoint

[SPIFFE Workload Endpoint](https://github.com/spiffe/spiffe/blob/main/standards/SPIFFE_Workload_Endpoint.md) は workload が SVID を取りに行く先。仕様のほぼ全部は runtime の話 (gRPC、`workload.spiffe.io` メタデータヘッダ、エラーコード、server reflection) でスコープ外。例外が §4 で、`SPIFFE_ENDPOINT_SOCKET` で workload に渡すアドレスには決まった URI の shape があり、間違っていれば dial する前の段階で壊れている。

```bash
scc workload-endpoint 'unix:///run/spire/agent/public/api.sock'
scc workload-endpoint 'tcp://127.0.0.1:8000'

# 引数なし: この workload が実際に使う値を検査する。§4 はクライアントに
# SPIFFE_ENDPOINT_SOCKET へのフォールバックを課しているので、scc も同じにしてある。
scc workload-endpoint
```

チェック内容:

- scheme が `unix` か `tcp` であること。`/tmp/agent.sock` のような素のパスはソケットの場所ではあっても URI ではないので、ここで落ちる。生のスペースや非 ASCII バイトも同様。Go の URL パーサは通してしまうが、RFC 3986 では percent-encode が必須。
- `unix`: authority を持たず、ソケットの絶対パスを持つこと。スラッシュが 1 本足りない `unix://tmp/agent.sock` は定番の typo で、`tmp` が authority 扱いになるのをそのまま報告する。
- `tcp`: host が IP アドレス (`localhost` のようなホスト名は不可) で、port が TCP ポート番号であること。§4 自身が不正例に挙げる `tcp://127.0.0.1:8000/foo` は、scheme / host / port 以外を持てないので落ちる。
- `tcp` の host が loopback でも link-local でもなければ WARN。§3 は送信元 IP で workload を強く認証できない限り TCP を禁じているが、SDN ポリシーのような「その他の強いネットワークレベルの保証」も認めていて、それはアドレスからは見えない。だから failure ではなく warning にしている。`0.0.0.0` / `::` はもっと直接的な理由で WARN になる: listener 側のワイルドカードで、クライアントが dial できるアドレスではない。

## Broker Endpoint

[SPIFFE Broker Endpoint](https://github.com/spiffe/spiffe/blob/main/standards/SPIFFE_Broker_Endpoint.md) は *broker* が SVID を取りに行く先。broker は複数の workload に代わって動くコンポーネントで、workload ごとの sidecar を置き換えたノード単位の proxy などがこれに当たる。Workload Endpoint と同じく仕様のほぼ全部は runtime の話 (gRPC、`broker.spiffe.io` メタデータヘッダ、mutual TLS、認可) でスコープ外。§4 が Workload Endpoint のアドレス規則を `SPIFFE_BROKER_SOCKET` 向けに言い直していて、`scc broker-endpoint` はその値を同じやり方で検査する。引数なしなら環境変数にフォールバックするのも同じ。

```bash
scc broker-endpoint 'tcp://broker.example.com:8443'
scc broker-endpoint   # SPIFFE_BROKER_SOCKET を読む
```

`scc workload-endpoint` との違いは 2 つで、どちらも broker がネットワーク越しに提供されてよく、相互認証されることから来ている:

- `tcp` の host には IP アドレスに加えて DNS 名も使える。名前は RFC 1123 のホスト名であること。`999.0.0.1` のように最後のラベルが数字だけのものは IPv4 アドレスの打ち間違いとみなして FAIL にする。
- ルーティング可能な host でも WARN にしない。Workload Endpoint の §3 にある TCP の制限は broker 側には無い。

`SPIFFE_Broker_Endpoint.md` は **Stability: Incubating**。

## Filesystem Delivery

[SPIFFE Filesystem Delivery](https://github.com/spiffe/spiffe/blob/main/standards/SPIFFE_Filesystem_Delivery.md) は、Workload API の代わりにディスクから credential を読むアプリケーション向けの仕様。provisioning system が *credential folder* に書き込む形で、Kubernetes の Pod Certificates / Cluster Trust Bundles がそのまま対応している。§2 がこのフォルダの shape を決めていて、`scc credential-folder` が検査するのはそこ。アプリケーションがファイルを読み込み・更新し・検証に使う方法 (§3) は runtime の話でスコープ外。provisioning system 側の atomic な更新やディスクに残さないことに関する SHOULD も同様。

```bash
scc credential-folder /var/run/secrets/spiffe
```

チェック内容:

- フォルダに `credential-bundle.private-key.x509.pem` と、1 つ以上の `<trust-domain>.spiffe-trust-bundle.x509.pem` があること。§2 が認めている通りそれ以外のファイルやサブディレクトリは無視する。symlink は辿るので、Kubernetes の projected volume も普通のディレクトリと同じように検査できる。必須ファイルがないときは、`example.org.trust-bundle.pem` のような惜しい名前のファイルを FAIL の詳細で指摘する。そのファイル自体は違反ではない。仕様の名前に当てはまらないファイルは単なる「その他のファイル」だから。
- 空ファイルは redaction (§2.3) として PASS 扱いにし、中身は検査しない。credential bundle が *存在しない* 場合は FAIL。redaction はファイルを消すのではなく空にして示す、という §2.3 の規則も合わせて表示する。
- credential bundle: 先頭が PKCS#8 の `PRIVATE KEY` ブロックで、残りは `CERTIFICATE` ブロックのみ。leaf が先頭で、issuer → subject で連鎖していること。leaf が秘密鍵と対応していること。chain が leaf 自身の trust bundle にある anchor の直下で止まっていること。chain が trust anchor を含まないこと。trust anchor は自己署名のものも、フォルダ内の trust bundle にある証明書も対象にする (§2.2 は intermediate を anchor にすることも認めている)。
- 全ファイル共通: 他の PEM ブロック種別なし、PEM ヘッダなし、ブロック間に空白以外のデータなし。`encoding/pem` は余計なテキストどころか壊れたブロックまで黙って読み飛ばすので、ブロック間の隙間は `scc` が自前で測っている。
- 各 trust bundle が parse できる `CERTIFICATE` ブロックを 1 つ以上持つこと。ファイル名の `<trust-domain>` 部分には bundle map のキーと同じ `SPIFFE-ID.md` の trust domain 句をかける。§3.2 で peer の bundle をこの名前で引くため。
- leaf 自身の trust domain の trust bundle があること。
- leaf は X.509-SVID であるべき (SHOULD)。SHOULD でしかないので、`X509-SVID.md` の検査結果は 1 つの WARN にまとめ、違反した句をそこに列挙する。句ごとの結果が欲しければ同じファイルに `scc x509-svid` をかければよい。最初の `CERTIFICATE` ブロックを読む。

chain の順序は名前だけで確認する。chain に沿った署名検証は path validation で、アプリケーション側の仕事。

`SPIFFE_Filesystem_Delivery.md` は `WIT-SVID.md` と同じく **Stability: Incubating**。
