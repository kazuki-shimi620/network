# Phase 3　ルーターのどこで ping が止まるか

## 目的
同じタイムアウトでも、IPv4 転送の停止と nftables による破棄を区別できるか確かめる。

## 構成
```text
client 10.203.41.3 → 10.203.41.2 [router] 10.203.42.2 → 10.203.42.3 server
           A /24                                  B /24
```
[Compose](compose.yaml) で各端末に片方の網だけを接続し、相手網への経路を同じ側の .2 経由にする。応答にも戻り経路が必要。今回は ICMP Echo を使い、アプリの待ち受けは不要。外部公開ポートなし。各コンテナに NET_ADMIN を付与し、ホストの経路やフィルタは変更しない。

## 前提と実行
Docker Desktop と WSL2 Ubuntu を起動し、上記2網が既存経路と重複しないことを確認。Ubuntu の docker コマンドで連携案内が出たため、WSL から Windows の docker.exe を使用。Windows ドライブ上のこのディレクトリで実行する。初回ビルドにはネット接続が必要。

```bash
docker.exe compose build router
bash run.sh
```

[スクリプト](run.sh) は毎回新しい環境で各条件につき1回 ping を送る。転送設定は実行中に書き込めなかったため、off の後にルーターを再作成する。internal: true の試行では A 側に要求が見えなかった。最終構成では通常のブリッジで IP マスカレードを無効にし、起動後に各コンテナの既定経路を削除してから測定した。

## 期待結果と確認
[実測ログ](results/trace.txt)　2026-12-22 19:08 JST 開始。tcpdump は UTC。Alpine 3.22、tcpdump 4.99.5、nftables 1.1.3、WSL2 カーネル 6.18.40.1。PASS は3回の ping の終了値を確認する。以下の観測内容はログと照合した。

|条件|A 側|B 側|結果|
|---|---|---|---|
|off 転送停止|要求1|0|応答なし。ip_forward=0|
|allow 転送有効、ICMP 許可|要求と応答|要求と応答|0.133 ms、accept 2件 168バイト|
|deny 要求破棄を先頭に追加|要求1|0|応答なし。drop 1件 84バイト|

期待と一致。allow の id 37 は要求が A → B、応答が B → A の順に通る。両側で同じパケットを観測するので転送カウンターは計2件。deny では id 49 が A で止まり、accept は2件のまま。off と同じ見え方でも、今回は forward チェーンで要求を破棄した証拠がある。次の比較課題は戻り経路だけがない場合の観測。

## 後片付け
終了時に compose down で実験用コンテナと2網を削除する。再実行用イメージ local/network-phase03:lab は残す。
