# ネットワークと暗号通信の実験室

情報セキュリティマネジメント試験で学んだ概念を、Go のコード・パケット・ログを照合して説明できるようにする。まず [環境調査と構築手順](phase01-environment/README.md) を参照。[Phase 2](phase02-sockets/README.md)、[Phase 3](phase03-routing/README.md)、[Phase 4](phase04-crypto/README.md) に続き、[Phase 5](phase05-handshake/README.md) の実測まで完了。

## ロードマップ

各行のディレクトリを独立した実験単位にする。[Phase 5 の実験結果](phase05-handshake/README.md)まで確認済み。Phase 6 以降は構成案。

|段階・配置案|実験の流れ|完了の目安|
|---|---|---|
|01 phase01-environment/|Windows → WSL2 → Ubuntu → Docker の順に確認|導入状況、権限、動作確認結果を記録|
|02 phase02-sockets/|Go の TCP サーバーを起動 → クライアントから送信 → 応答 → 切断。UDP でも比較|接続・終了を pcap で特定し、TCP の読み書きとパケットが一対一でない理由を説明|
|03 phase03-routing/|Compose で 2 網を構築 → 経路追加 → 転送 → nftables で許可・遮断|両側のキャプチャとルールのカウンターから到達・遮断箇所を説明|
|04 phase04-crypto/|Go 標準ライブラリで RSA 署名・証明書検証、ECDHE → HKDF → AES-GCM を個別に実験|双方の鍵の一致、同一鍵での nonce 非再利用、改ざん・不正証明書の拒否をテスト|
|05 phase05-handshake/|Hello 交換 → 鍵共有・導出 → 証明書と署名の検証 → ハンドシェイク確認 → 暗号化通信|入力・出力・目的を追跡し、認証失敗時の停止と実際の TLS 1.3 との差異を記録|
|06 phase06-library/|通信処理を Go パッケージに分離 → 2 つのサンプルから利用|正常系と改ざん拒否のテストを共通化|

## 構成と記録の方針

- 各段階に README.md、必要な図、results/（観測記録）を置く。Go を用いる段階は個別の go.mod と cmd/ を持たせ、前段のプロセスや生成物に依存させない。Compose 定義は Phase 3 内に置く。
- README は「目的 → 構成・処理フロー → 前提 → 実行 → 期待結果 → 確認 → 後片付け」の順。結果には日時、バージョン、観測点、実測、期待との差、考察、次の課題を書く。
- 実験は管理下のローカル環境限定。秘密鍵、共有秘密、生のキャプチャをリポジトリに含めない。独自プロトコルは学習専用で、本番・実データには使わない。

## Phase 3 の構成

```mermaid
flowchart LR
  C[Client] --- A[内部網 A] --- R[Router / nftables] --- B[内部網 B] --- S[Server / ICMP]
```

既存経路と重ならないサブネットを選ぶ。両網に参加するのはルーターだけ。両端に相手網への経路を設定し、転送とフィルタはルーターの名前空間内に限定する。外部公開ポートは不要。

## Phase 7 以降の構想

[ネットワーク構成図・用語集・監視演習](NETWORK-LAB.md) を参照。
