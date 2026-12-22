# Phase 1：環境調査と構築手順

[全体ロードマップ](../README.md) — 2026-12-21 時点。WSL 本体を更新済み。以下の変更候補は対象と影響を提示し、承認後に限り実施する。

## 1. 再起動・更新後の確認（2026-12-21）

再起動後に一覧取得は復旧。Ubuntu は応答せず。承認後の wsl --update は終了コード 1 だったが、Windows の登録と wsl --version はともに 3.0.1.0。Ubuntu 26.04.1 LTS が起動し、複数回のコマンド実行に成功。カーネル 6.18.40.1-microsoft-standard-WSL2、実行ユーザー root。ネットワーク再割り当ての警告あり。eth0 は 172.30.126.190/20。

- Python 3.14.4、Git 2.53.0、OpenSSL 3.5.5、iproute2 6.19.0、OpenBSD netcat 1.234-1 を確認。
- 承認後に apt-get update と apt-get install を実施。/usr/bin/go 1.26.8、/usr/sbin/tcpdump 4.99.6、/usr/sbin/nft 1.1.6、/usr/bin/dig 9.20.24 の起動を確認。ldconfig は libcuda.so.1 がシンボリックリンクでないと警告。インストール終了コードは 0。
- 20:57:55、root で tcpdump -D に lo を確認。tcpdump -ni lo -c 1 udp port 49012 で nc からの 127.0.0.1:48081 → 127.0.0.1:49012（UDP 4 バイト）を1件観測。カーネルドロップ 0。
- Docker Desktop 起動後、Windows の Client / Server はともに 24.0.6、Compose v2.23.0-desktop.1。Ubuntu は /var/run/docker.sock がなく docker と Compose は統合案内を表示。既定ディストリビューション統合は有効、個別指定は空。既定は docker-desktop-data。その後、稼働コンテナがないことを確認し、settings.json をバックアップ。承認後に Ubuntu の個別統合を有効化して Desktop を再起動。Ubuntu の docker version で Client / Server ともに 24.0.6、docker compose version で v2.23.0-desktop.1 を確認。docker ps も成功（稼働 0 件）。

### 更新前の調査結果

|対象|実測|判断|
|---|---|---|
|Windows|Windows 11 Home 26H2、ビルド 26300|VS Code と Windows Git のコマンドあり。Python は WindowsApps の入口のみ確認|
|WSL|本体 1.2.5.0、表示カーネル 5.15.90.1、Ubuntu は登録上 WSL2|WSL 本体の版とディストリビューションの世代は別|
|Ubuntu|一覧取得と Ubuntu 内コマンドが応答待ち。WslService、vmcompute は稼働|OS 版、稼働カーネル、下表の全ツールは未判定。サービス稼働だけでは起動成功といえない|
|Windows Docker|Desktop 4.25.0、CLI 24.0.6、Compose v2.23.0-desktop.1|導入済み。Desktop プロセスは見当たらず、docker_engine パイプなし。Engine の版・稼働、Ubuntu 統合は未確認|
|Wireshark|Windows の標準配置、PATH、確認したアンインストール一覧で未検出|別の場所への導入は未確認。最初は tcpdump だけでも可|

## 2. WSL の応答を確認する

2026-12-21 再起動試行：承認後に `wsl.exe --shutdown` を実行したが応答なし。続けて WslService の通常再起動を試したところ、`sc.exe queryex WslService` は STOP_PENDING、vmmemWSL は同一 PID のままだった。原因は未確定。停止中は再起動要求を重ねず、復旧後に以下の確認から再開する。

PowerShell で一つずつ確認。応答しない場合は Ctrl+C でその照会を中断し、繰り返し起動しない。

```powershell
wsl.exe --version
wsl.exe --list --verbose
wsl.exe -d Ubuntu -- cat /etc/os-release
```

期待値は Ubuntu の VERSION が 2、最後に PRETTY_NAME が表示されること。停止が続く場合の候補は、作業保存後の `wsl.exe --shutdown` と Ubuntu 再起動。全ディストリビューションと Docker 関連の実行中処理が停止するので事前承認が必要。登録解除や再インストールは行わない。

## 3. Ubuntu 内の棚卸し

PowerShell で `wsl.exe -d Ubuntu` を開き、以下は Ubuntu の Bash で実行。Windows 由来のパスと Linux 版を区別する。

```bash
uname -r
ip -br link
ip route
for tool in go python3 git docker dockerd docker-compose tcpdump openssl ip nft nc dig; do
  type -a "$tool" || echo "$tool: PATH上に見つからない"
done
dpkg-query -W -f='${db:Status-Abbrev} ${Package} ${Version}\n' |
  grep -E '^ii +(golang|python3 |git |docker|containerd|tcpdump |openssl |iproute2 |nftables |netcat|dnsutils |bind9-dnsutils )'
go version
python3 --version
git --version
tcpdump --version
openssl version
ip -V
nft --version
nc -h
dig -v
docker context show
docker version
docker compose version
```

|用途|不足時の Ubuntu パッケージ候補|
|---|---|
|Go、Python、Git|golang-go、python3、git|
|観測、暗号、経路|tcpdump、openssl、iproute2|
|フィルタ、疎通、DNS|nftables、netcat-openbsd、bind9-dnsutils|
|Docker Engine / Compose|既存 Desktop の WSL 統合を優先。Ubuntu に別の Engine を追加しない|

コマンドと導入履歴の両方を確認し、手動導入や PATH 不備を除外。候補は `apt-cache policy パッケージ名` で版を確認する。特に Go は後続の標準 API 要件と照合。承認後のみ apt の索引を更新し、確定した不足分を導入、上記を再実行する。

## 4. Docker とネットワークの注意点

- [Docker 公式の現行要件](https://docs.docker.com/desktop/features/wsl/)は WSL 本体 2.1.5 以上。更新前は下回っていたが、旧 Desktop の接続失敗原因とは断定しない。WSL 更新後も Desktop の起動確認が必要。各変更後に再確認する。
- Desktop 起動後、Windows と Ubuntu でそれぞれ `docker version` の Client / Server と `docker compose version` を確認。Windows のみ成功なら Desktop の Settings → Resources → WSL Integration で Ubuntu の状態を確認。設定変更は承認後。統合利用時は Ubuntu 内に dockerd がなくてもよい。
- [WSL2 の既定は NAT](https://learn.microsoft.com/windows/wsl/networking)。実際のモードは未確認。Phase 2 は両端を同じ Ubuntu の 127.0.0.1 に置く。将来の観測例：`sudo tcpdump -ni lo 'tcp port 9000'`。接続時の SYN → SYN/ACK → ACK、データ、終了をログと照合する。
- [Docker Desktop のブリッジは VM 内](https://docs.docker.com/desktop/features/networking/networking-how-tos/)。Ubuntu の lo や Windows の物理 NIC でコンテナ間通信が見えるとは限らない。Phase 3 はルーター内の両 NIC で観測。キャプチャ権限、転送、nftables 対応は実験用名前空間内で検証し、ホストの経路やファイアウォールには触れない。

## 5. 完了チェック

- [x] Ubuntu の版と各ツールの実体・版を記録し、不足分を確定
- [x] 承認済みの変更だけを実施し、再調査で確認
- [x] Ubuntu から Docker Server と Compose が利用可能
- [x] Ubuntu で `tcpdump -D` に lo があり、ローカルのテスト通信を観測できる。権限不足と未導入を区別
