# Syft fork — S2J Acknowledgements 連携

## Syft の解決 `{@s2j-acknowledgements:s-syft}`

**契約 (ADR-001決定 #11):** Ack は `tools.syftPath` を実装する (`tools.onotPath` と同型のヘルパー想定)。未指定時は **`which("syft")`** — PATH 上の先頭の `syft` を使う (多くの開発 Mac では Homebrew 入りの **公式 anchore/syft** になるが、**Homebrew 専用ではない**。asdf、手動 `bin/`、CI の `PATH` も同じ規則)。

| 優先 | ソース | 用途 |
| --- | --- | --- |
| 1 | `tools.syftPath` (存在するファイル) | fork ビルドや CI の固定バイナリ |
| 2 | `which("syft")` | デフォルト。本番ホストで upstream Syft のみ使う場合はここだけでよい |
| — | どちらも不可 | `doctor` で WARN/FAIL、`generate` は127相当 |

**実装:** Ack `src/lib/syft-path.ts` + `tools.syftPath` (schema 同梱)。fork 利用例:

```json
"tools": {
  "syftPath": "../../syft/bin/syft"
},
"syft": {
  "extraArgs": ["--notice-filesystem-enrichment", "--notice-filesystem-enrichment-copyright"]
}
```

ホストルートからの**相対パス**でビルド済みバイナリを指す (`ack.config.json` の **ホストルート = プラグイン / アプリの Git ルート**)。未設定時は従来どおり PATH。横断検証の `PATH=…` は CI でも有効だが、config 明示を推奨。

### `tools.syftPath` の置き方 (汎用) `{@s2j-acknowledgements:s-tools-syftpath}`

Notice 生成は **開発・リリース時の CLI** であり、WordPress 配布 ZIP に Syft を同梱しない。**プラグインディレクトリ外のバイナリを指してよい**のはこの設定だけ (PHP の `open_basedir` や Web 実行とは無関係)。

| パターン | `tools.syftPath` 例 | 向いている人 |
| --- | --- | --- |
| **兄弟 clone** (Cozy Brew 正本) | `../syft/bin/syft` | `~/GitHub/s2j-*` と `~/GitHub/syft` を並べて clone |
| **絶対パス** (gitignore 推奨) | `/Users/you/GitHub/syft/bin/syft` | [Local](https://localwp.com/) の `wp-content/plugins/...` と `~/GitHub` が別ツリー |
| **プラグイン内 symlink** | `../syft/bin/syft` のため `plugins/syft` → `~/GitHub/syft` | Local 上だけで `generate` したい暫定 (**リポジトリに symlink を commit しない**) |
| **PATH のみ** | 未設定 | fork を `PATH` 先頭に置く CI / 常時ビルド済みの環境 |

Ack 側はローカルオーバーライト用に **`ack.config.local.json`** (merge、多くのホストで gitignore) でもよい ([Ack config-schema](https://github.com/stein2nd/s2j-acknowledgements/blob/main/docs/config-schema.md) を参照)。上流 Syft のみのときは `tools.syftPath` と `syft.extraArgs` を外す。

## 検証の段階 `{@s2j-acknowledgements:s-h003}`

### Swift / macOS アプリ (横断の正本) `{@s2j-acknowledgements:s-swift-macos}`

1. fork `syft scan` + `jq` — 典型入力は `dir:…/SourcePackages/checkouts` ([roadmap §フェーズ1 受け入れ](../implementation-roadmap.md#docs_mod_implementation-roadmap-s-h010))
2. `npx s2j-acknowledgements generate --verbose --keep-intermediate` — [roadmap §横断](../implementation-roadmap.md#docs_mod_implementation-roadmap-s-cross)
3. ホスト ([S2J Cozy Brew](https://github.com/stein2nd/s2j-cozy-brew) 等) の Notice 表と `build/oss-notice/sbom*.spdx.json`

手順詳細は [§横断検証 (Cozy Brew)](#s2j-acknowledgements-s-cross) 参照。

### WordPress / Composer (**P2-5** 以降) `{@s2j-acknowledgements:s-wordpress-composer-p2-5}`

**前提:** fork **[ADR-003](../decisions/003-composer-vendor-license-copyright.md) / P2-5** 実装済み、`syft.extraArgs` に両 Notice フラグ、[Ack `wordpress` プリセット](https://github.com/stein2nd/s2j-acknowledgements/blob/main/docs/presets.md) (`scanPaths: [".", "vendor"]`)。

1. **単体 Syft (ルート、vendor 可視)**: プラグインルートを scan。`vendor/**` を **exclude しない** と、lock 由来 `s2j/wp-help-tab` で `copyrightText` が付くことを `jq` 確認 ([test-results § P2-5](../test-results.md#docs_mod_test-results-s-p2-5-composer-vendor))。
2. **Ack partial-0** 相当: ルート scan + `--exclude './vendor/**'` (inquiry 等の `scan.exclude`) では、enricher が `vendor/.../LICENSE` を **読めず** `NOASSERTION` のまま。これは fork 不具合ではなく **Syft exclude と filesystem enrichment の相互作用** ([ADR-003 §Syft exclude](../decisions/003-composer-vendor-license-copyright.md#003-composer-vendor-license-copyright-s-syft-exclude))。
3. **`s2j-acknowledgements generate --keep-intermediate --verbose`**: `sbom.partial-0` / `sbom.partial-1` / マージ後の `s2j/wp-help-tab` と Notice 表の Copyright 列。
4. **対照**: nested lock 行 (例: `doctrine/instantiator`) は **partial-1** (scan root `vendor/`) で Copyright 付きになりやすい。ルート lock **のみ**の `s2j/*` は **partial-0** 依存。

**Ack 側 ([ADR-009](https://github.com/stein2nd/s2j-acknowledgements/blob/main/docs/decisions/009-wordpress-vendor-scan-exclude.md)):** `wordpress` プリセット defaults から **`vendor/**` exclude を削除** (2026-12-25)。`init` 済みホストは `ack.config.json` を手動更新。フェーズ2候補: `scanPaths: ["."]` のみ、マージ品質改善。

## 追加フラグ `{@s2j-acknowledgements:s-h006}`

名称は [implementation-roadmap.md §CLI](../implementation-roadmap.md#docs_mod_implementation-roadmap-s-cli) と同期。`runSyftScan` は **末尾にそのまま付与** されます。

**License のみ (フェーズ1):**

```json
"syft": {
  "extraArgs": ["--notice-filesystem-enrichment"]
}
```

**License + Copyright (フェーズ2):**

```json
"syft": {
  "extraArgs": [
    "--notice-filesystem-enrichment",
    "--notice-filesystem-enrichment-copyright"
  ]
}
```

`copyright` は Syft 設定上 **`enabled` が true のときだけ** 効きます (CLI では両フラグを付ける)。

## 横断検証 (Cozy Brew 手順) `{@s2j-acknowledgements:s-cozy-brew}`

実測ログ: [test-results.md §横断](../test-results.md#docs_mod_test-results-s-cross)。**本番** [Cozy Brew `ack.config.json`](https://github.com/stein2nd/s2j-cozy-brew/blob/main/ack.config.json) に `tools.syftPath` + `syft.extraArgs` を恒久マージ済み ([ADR-001 #12](../decisions/001-notice-filesystem-enrichment.md#001-notice-filesystem-enrichment-s-h001))。

```zsh
cd ~/GitHub/syft/docs_mod && npm run build:go
cd ~/GitHub/s2j-cozy-brew
npx s2j-acknowledgements doctor
npx s2j-acknowledgements generate --keep-intermediate --verbose
```

**確認項目:**

| 項目 | 期待 |
| --- | --- |
| verbose | 各 `syft scan` に `--notice-filesystem-enrichment` と `--notice-filesystem-enrichment-copyright` |
| `sbom.partial-1.spdx.json` | `swift-concurrency-extras` 各バージョン `licenseDeclared` = `MIT` (fork フラグなしより `NOASSERTION` 減) |
| `packageOverrides` | Syft 先充足時は `patched 0` でも競合なし ([ADR-008 P8](https://github.com/stein2nd/s2j-acknowledgements/blob/main/docs/decisions/008-spm-sbom-license-and-copyright.md)) |
| Notice 表 | 例: `swift-concurrency-extras` が `(unknown)` → **MIT** (+ Copyright 列) |

**注意:** `generate` はホストの `ACKNOWLEDGEMENTS.md` をオーバーライトします。`tools.syftPath` はリポジトリ隣接の `../syft/bin/syft` を想定するため、`stein2nd/syft` を `s2j-cozy-brew` と同階層に clone し、先にビルドしてください。

## トレース正本 `{@s2j-acknowledgements:s-h008}`

* Ack: [sbom-license-copyright-trace.md](https://github.com/stein2nd/s2j-acknowledgements/blob/main/docs/sbom-license-copyright-trace.md)
* Cozy Brew: [ack-sbom-license-trace.md](https://github.com/stein2nd/s2j-cozy-brew/blob/main/docs/ack-sbom-license-trace.md)