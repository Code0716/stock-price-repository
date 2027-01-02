# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## プロジェクト概要

Go 1.26 製の株価データ収集システム。**j-Quants API** を主軸に Yahoo Finance API からデータを取得し MySQL に保存する。REST API / gRPC API / CLI の3つの実行形態を持つが、**コアはデータ収集 CLI**。Raspberry Pi 上で常時稼働する想定。モジュールパス: `github.com/Code0716/stock-price-repository`。

**応答言語**: コード説明・レビュー・提案はすべて日本語で行う。

**手法の提案**: 新しい手法を提案する前に [`docs/graveyard.md`](docs/graveyard.md) を確認する。手法を不採用にしたら追記する。

---

## 必須コマンド

```bash
# セットアップ
make install-tools          # wire, goimports, golangci-lint, air, govulncheck をインストール

# コード生成 — モデル・インターフェース変更後は必ずこの順序で実行
make gen                    # GORM Gen → gen_model/ と gen_query/ を再生成（DB接続必要）
make mock                   # mockgen → mock/ を全削除して再生成
make di                     # wire gen → di/wire_gen.go を再生成

# ローカル起動
make cli command=<name>     # CLIコマンド実行 (例: make cli command=health_check)
make api                    # HTTP API サーバー (air ホットリロード, port 8080)
make grpc-server            # gRPC サーバー (air ホットリロード, port 50051)
docker compose up           # フルスタック (MySQL + Redis + api + grpc-server)

# DB マイグレーション
make migrate-file name=<名前>  # 新規マイグレーションファイル作成
make migrate-up                # 未適用マイグレーションを全適用
make migrate-down              # 直近1件をロールバック

# DB 直接確認（コンテナ名: stock-price-repository-db）
docker exec stock-price-repository-db mysql -u root -proot -e "SHOW INDEX FROM stock_price_repository.<テーブル名>;"
docker exec stock-price-repository-db mysql -u root -proot -e "SELECT * FROM stock_price_repository.<テーブル名> LIMIT 10;"
docker exec stock-price-repository-db mysql -u root -proot stock_price_repository -e "<SQL>"

# テスト・品質管理
make test                   # unit + e2e + 脆弱性スキャン（CI相当）
make test-unit              # ユニットテストのみ (ENVCODE=unit)
make test-e2e               # E2Eテストのみ (ENVCODE=e2e, Docker MySQL 必要)
make lint                   # golangci-lint
make coverage-check         # make test-unit 後、カバレッジが下限（COVERAGE_MIN）以上か確認（CI でも実行）
make review-stats           # AI レビューゲートの記録を集計（since=YYYY-MM-DD で期間指定）

# 個別テスト実行
ENVCODE=unit go test -v -run TestStockBrandInteractor_FindAll ./usecase/
ENVCODE=e2e  go test -v -run TestE2E_CommandName ./test/e2e/...

# Proto（別リポジトリ: Code0716/stock-price-proto）
make proto-setup            # 初回のみ proto-definitions/ をクローン
make proto-pull             # proto 定義を最新に更新
make proto-gen              # buf generate → pb/ を再生成
```

---

## アーキテクチャ構成

Clean Architecture。依存方向: `entrypoint → usecase → repositories (interface) ← infrastructure (実装)`

```
entrypoint/
  cli/            urfave/cli/v2 CLI、Wire でブートストラップ
  api/            HTTP ハンドラー + ルーター
  grpc/           gRPC サーバーエントリポイント + server/ 実装
usecase/          ビジネスロジック（オーケストレーション）
repositories/     インターフェース定義のみ（実装なし）
infrastructure/
  database/       repositories インターフェースの GORM 実装
    gen_model/    GORM Gen 自動生成 DB 構造体（編集禁止）
    gen_query/    GORM Gen 自動生成クエリ層（編集禁止）
  gateway/        外部 API クライアント（j-Quants, Yahoo Finance, Slack）
  cli/            CLI コマンド実装
models/           ドメインエンティティ（gen_model とは別）
driver/           DB / Redis / ロガー初期化
di/               Wire DI 設定（wire.go + 生成された wire_gen.go）
mock/             自動生成モック（ソースのパッケージ構造をミラー）
_gorm_gen/        GORM Gen ジェネレータスクリプト
sql/
  _init_sql/      初期スキーマ DDL
  migrations/     golang-migrate の .up.sql / .down.sql ペア
pb/               生成された protobuf Go コード（編集禁止）
test/
  e2e/            Docker MySQL を使った E2E テスト
  helper/         SetupTestDB, TruncateAllTables などの共通ヘルパー
```

---

## 重要な規約

### 1. エラーハンドリング — 必ず `github.com/pkg/errors`

```go
// 正しい
return errors.Wrap(err, "StockBrandRepositoryImpl.FindAll error")

// 禁止
return err                        // スタックトレースが失われる
return fmt.Errorf("...: %w", err) // パッケージ違い
_ = riskyCall()                   // エラー無視禁止
```

### 2. DB トランザクション — `TxOrDefault(ctx, q)` パターン

書き込みを行う全リポジトリメソッドでトランザクションを引き継ぐ:

```go
func (r *MyRepositoryImpl) Write(ctx context.Context, ...) error {
    tx := TxOrDefault(ctx, r.query)
    // r.query ではなく tx を使用する
}
```

`TxOrDefault` は `GetTxQuery(ctx)` のフォールバック定型（`infrastructure/database/transaction.go`）を集約したヘルパー。

トランザクションの開始は **usecase 層のみ**（`tx.DoInTx`）。repository や infrastructure では開始しない。

### 3. モデル分離 — ドメイン vs DB

- `models/` = ドメインエンティティ（usecase 以上でのみ使用）
- `infrastructure/database/gen_model/` = GORM DB 構造体
- 変換は repository 実装内の `convertToDomainModel` / `convertToDBModel` で行う
- **usecase 層が `gen_model` をインポートしてはいけない**

### 4. 命名規則

| 対象 | 規則 | 例 |
|------|------|----|
| インターフェース | `-er` サフィックス | `StockBrandRepository`, `StockAPIClienter` |
| 実装 | `Impl` サフィックス | `StockBrandRepositoryImpl` |
| 未エクスポート | camelCase | `createDailyStockPrice` |
| エクスポート定数 | PascalCase | `JQuantsMarketCodePrime` |

### 5. `//go:generate` ディレクティブ

モック化可能なインターフェースを定義する全ファイルに記述:

```go
//go:generate mockgen -source=$GOFILE -package=mock_$GOPACKAGE -destination=../../mock/$GOPACKAGE/$GOFILE
```

`make mock` は `mock/` を全削除してから再生成する。

### 6. DI 登録

新規コンポーネント追加時:
1. `di/wire.go` の該当 `var xxxSet` にコンストラクタを追加
2. `make di` で `di/wire_gen.go` を再生成
3. `wire_gen.go` の手動編集は禁止

---

## コード生成ワークフロー

DB テーブル・ドメインモデル・インターフェースを変更したら **必ずこの順序**で実行:

```bash
make gen    # 1. GORM Gen（DB接続が必要）
make mock   # 2. mockgen
make di     # 3. Wire
```

順序を守らないとコンパイルエラーが発生する。

---

## テスト

### ユニットテスト構造

`fields` 構造体の各フィールドは `func(ctrl *gomock.Controller) Interface` 型とし、テストケースごとに必要なモックのみ初期化する。使用しないフィールドは `nil` で省略する:

```go
func TestService_Method(t *testing.T) {
    type fields struct {
        mainRepo func(ctrl *gomock.Controller) repository.MainRepository
        subRepo  func(ctrl *gomock.Controller) repository.SubRepository // 不要なケースは nil
    }
    tests := []struct {
        name    string
        fields  fields
        args    args
        want    *model.Result
        wantErr bool
    }{
        {
            name: "正常系",
            fields: fields{
                mainRepo: func(ctrl *gomock.Controller) repository.MainRepository {
                    m := mockrepository.NewMockMainRepository(ctrl)
                    m.EXPECT().Find(gomock.Any(), gomock.Eq(uint64(1))).Return(&model.Entity{}, nil)
                    return m
                },
                // subRepo はこのケースで不使用のため省略（nil）
            },
        },
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            ctrl := gomock.NewController(t)
            defer ctrl.Finish()

            s := &service{mainRepo: tt.fields.mainRepo(ctrl)}
            if tt.fields.subRepo != nil {
                s.subRepo = tt.fields.subRepo(ctrl)
            }

            got, err := s.Method(tt.args.ctx, tt.args.id)
            if (err != nil) != tt.wantErr {
                t.Errorf("Method() error = %v, wantErr %v", err, tt.wantErr)
            }
            assert.Equal(t, tt.want, got)
        })
    }
}
```

- プライベート関数を含む全関数に 1対1 でテスト作成
- `gomock.Any()` は避け、`gomock.Eq` / `DoAndReturn` で引数を厳密に検証

### E2E テスト構造

```go
func TestE2E_CommandName(t *testing.T) {
    db, cleanup := helper.SetupTestDB(t)  // ランダム名の専用 DB を作成・全マイグレーション適用
    defer cleanup()

    // Redis は miniredis でモック（github.com/alicebob/miniredis）
    // 外部 API は mock/gateway の MockStockAPIClient を使用

    tests := []struct {
        name    string
        setup   func(t *testing.T)
        wantErr bool
        check   func(t *testing.T)
    }{...}

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            helper.TruncateAllTables(t, db)  // defer ではなくループ先頭で呼ぶ
            if tt.setup != nil { tt.setup(t) }

            err := runner.Run(context.Background(), tt.args.cmdArgs)
            // assert...
            if tt.check != nil { tt.check(t) }
        })
    }
}
```

---

## gateway/ — 外部 API クライアント

`StockAPIClient` (`infrastructure/gateway/stock_api_client.go`) が全メソッドを定義。新規メソッド追加時はインターフェースに先に定義してから実装を書く。

### j-Quants 認証フロー（V2）

全リクエストの `x-api-key` ヘッダに API キー（`J_QUANTS_BASE_URL_V2_API_KEY`）をセットするだけ。

> **廃止済み（V1）**: メールアドレス・パスワードによる `/token/auth_user` → `/token/auth_refresh` → `Authorization: Bearer` フロー、および Redis へのリフレッシュトークン保存は V1 の仕組みであり、本プロジェクトでは使用していない。

### 新規 j-Quants エンドポイント追加手順

1. `stock_api_client.go` にメソッドをインターフェース追加
2. レスポンス型を `stock_api_response_info_models.go` に定義
3. `*StockAPIClientImpl` に実装を追加
4. `make mock` → `make di`
5. 対応する usecase と CLI コマンドを追加

### レート制限

大量銘柄をループ処理する場合は `time.Sleep` や `errgroup` で制御（既存の `newStockBrandDailyPrices` を参考に）。

---

## やってはいけないこと

- `gen_model/`, `gen_query/`, `pb/`, `di/wire_gen.go`, `mock/` 配下を手動編集
- `fmt.Errorf` でエラーラップ — 常に `github.com/pkg/errors`
- usecase 層以上で `gen_model` をインポート
- `infrastructure/` にビジネスロジックを書く
- DB 接続なしで `make gen` を実行（`_gorm_gen/main.go` は実スキーマを参照）
- `make di` なしで Wire プロバイダを追加
- テストで外部 API（j-Quants 等）を実際に呼び出す
- `gorm.DB` を直接クエリに使用（gen_query 層を経由すること）
- `local`/`dev` 以外の環境で gRPC リフレクションを有効化
- Raspberry Pi 向けクロスコンパイル済みバイナリ `entrypoint/cli/spr-cli` をコミット

---

## PR・CI・main 最新化フロー

```bash
# 1. PR 作成
gh pr create --title "<タイトル>" --body "<説明>"

# 2. CI 通過を確認（全チェックがグリーンになるまで待機）
gh pr checks <PR番号> --watch

# 3. マージ（CI 通過・レビュー承認後）
gh pr merge <PR番号> --squash --delete-branch

# 4. ローカル main を最新化
git checkout main
git pull origin main
```

- CI がすべてグリーンになるまでマージしない
- マージ後は必ず `git pull origin main` でローカル main を最新化する
- feature ブランチはマージ後に削除する（`--delete-branch` オプション）

### commit / PR 作成前の AI レビューゲート（review-gate）

Claude Code 経由の `git commit` / `gh pr create` は、レビュー済みの印が無いとフック（`.claude/hooks/review-gate.sh`）が拒否する。手順は `.claude/skills/review-gate/SKILL.md`。

1. 変更を `git add`（`git add` と `git commit` は同一コマンドに連結しない）
2. `/code-review` を実行し、important 指摘を解消（修正したら再 `git add` して再レビュー）
3. レビュー結果の件数を付けて印を付ける（種別は実際の commit に合わせる: `commit` / `commit-all`（`-a` 時）/ `pr`）:
   `bash "$(git rev-parse --show-toplevel)"/.claude/hooks/review-gate.sh mark commit --findings N --important N --fixed N --dismissed N --rounds N`
   （`--fixed` + `--dismissed` = `--findings`。詳細は SKILL.md）
   — Claude 自身による `mark` は権限判定で拒否されることがあるため、その場合はユーザーが `!` 付きで実行する
4. `git commit` / `gh pr create` を実行

- 「Claude がレビューを忘れること」を防ぐソフトゲート。意図的な迂回の完全防止ではなく、既知の限界は SKILL.md に記載
- `mark` のたびに `.git/review-gate/log.jsonl` へ記録され、`make review-stats` で採用率などを集計できる
- ユーザーが端末から直接実行する git / gh は対象外
- 初回起動時にプロジェクトフックの信頼確認が出る場合がある

### Claude Code のガードレール（`.claude/settings.json`）

レビューゲート以外にも、規約を「お願い」ではなく設定で強制している。

- **deny（実行不可）**: `.env`・`*.pem`・`*.key` の読み取り、生成物（`gen_model/` `gen_query/` `pb/` `mock/` `di/wire_gen.go`）の手編集、`.git/review-gate/` の手編集、force push、main を指定した push
- **main 上での push**: review-gate.sh が現在のブランチを見て、既定ブランチ（main）上の `git push` を refspec の有無に関係なく拒否する（`git push` 単体や `git push origin HEAD` も含む。main 上から別ブランチを push する場合も拒否されるので、そのブランチに checkout してから push する）。main を宛先にした push（`HEAD:main`、`refs/heads/main`、`--all` / `--mirror`）と、`git checkout main && git push` のように同じコマンドで main へ切り替えてからの push も拒否する。現在ブランチの判定はフック実行時点で行うため、解決できない `cd $VAR` の先での push は止まらない
- **ask（毎回確認）**: `.claude/hooks/`・`.claude/settings.json`・`.github/workflows/` の編集、`git reset --hard`、`git clean`
- **PostToolUse フック**（`.claude/hooks/go-postedit.sh`）: `.go` を編集するたびに goimports（無ければ gofmt）で整形し、そのパッケージに `go vet` をかける。構文エラーや vet の指摘は直後に Claude へ返る
- **CI のカバレッジ下限**: `make coverage-check` が `COVERAGE_MIN`（Makefile）未満で失敗する。自動生成の `mock/` `pb/` は分母から除外している。カバレッジが上がったら下限を引き上げ、下げない

Bash の deny ルールはコマンド文字列の一致で判定するため、`git -C . push` や `bash -c '...'` のような別の書き方は止められない。`Read` の deny も Claude の Read ツール向けで、Bash 経由の読み取り（`cat .env` など）は確実には止まらない。意図的な迂回の防止ではなく、うっかり実行の防止として扱う。生成物は `make gen` / `make mock` / `make di`（Bash 経由）で再生成するので deny の影響を受けない。
