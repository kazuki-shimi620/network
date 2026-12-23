# Phase 5　鍵共有とサーバー認証を結び付ける

## 目的
Phase 4 の署名対象を交換した一時公開鍵と証明書に変える。サーバーの身元と鍵の一致を確かめてから架空の注文番号 LAB-001 を送る。

## 構成・処理フロー
[実装](cmd/lab/main.go)は同じプロセス内の2者を IPv4 ループバックの空きポートで接続する。[一時 CA](cmd/lab/identity.go) をクライアントだけの信頼ストアに登録する。

```mermaid
sequenceDiagram
 participant C as Client
 participant S as Server
 C->>S: ClientHello (X25519)
 S->>C: ServerHello (X25519), cert, signature, server Finished
 Note over C: Verify server.test, signature and Finished
 C->>S: client Finished
 S->>C: acceptance
 C->>S: AES-GCM request
 S->>C: AES-GCM echo
```

|入力|処理・出力|目的|
|---|---|---|
|両者の一時公開鍵と証明書 DER|この順に連結して SHA-256 で T を計算|両端が同じ交換記録を参照|
|自分の一時秘密鍵と相手の公開鍵|X25519 の共有秘密から T を salt に HKDF で鍵を導出|交換内容に鍵を結び付ける|
|証明書と T の RSA-PSS 署名|CA、名前、有効期間、署名を確認|交換に参加したサーバーを認証|
|T と署名、先行する確認値|役割別の鍵で HMAC-SHA256 を照合|同じ鍵を導出できたか確認。クライアントの本人確認は行わない|
|LAB-001 と T|方向別の鍵で AES-256-GCM。T を追加認証データとして使用|各方向1件だけ送信して応答を照合|

## 前提・実行
WSL2 Ubuntu、Go 1.26。ここで実行する。Docker は不要。

```bash
go run ./cmd/lab
go vet ./...
go test -v -count=1 ./...
```

## 期待結果・確認
[2026-12-22 の実測](results/tests.txt)（Go 1.26.8、127.0.0.1、[テスト](cmd/lab/main_test.go)）は全6件が期待と一致。正常時は最後に AES-256-GCM echo verified: LAB-001 と表示する。

|条件|注文送信|停止箇所|
|---|---|---|
|正常|あり|応答を復号して終了|
|ホスト名違い、署名変更、サーバー Finished 変更|なし|クライアント側の該当検証|
|クライアント Finished 変更|なし|サーバーが拒否し、受理確認を返さず切断|
|暗号文変更|あり|受信側の GCM 認証で拒否、応答なし|

EOF は相手が接続を閉じた結果。原因を特定するには相手側の検証エラーも確認する。

## TLS 1.3 との差と次の課題
[依拠した比較資料 RFC 8446 §4・§7](https://www.rfc-editor.org/rfc/rfc8446.html)。TLS 1.3 では ServerHello 後の証明書なども暗号化し、規格の鍵導出とメッセージ形式を使う。この教材は証明書・署名・確認値を平文で送り、証明書の長さを事前共有する。暗号方式は固定で、独自の受理確認を1件追加した。TLS との互換性はなくローカル学習専用。Phase 6 では通信処理を分離し、2つのサンプルで共通のテストを行う。

## 後片付け
接続とリスナーは終了時に閉じる。秘密鍵や共有秘密をファイルに書き出さず、OS の信頼ストアは変更しない。
