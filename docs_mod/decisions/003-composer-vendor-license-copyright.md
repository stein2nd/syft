# stein2nd/syft — ADR-003 (docs_mod): Composer `vendor/` とルート lock 行の License / Copyright

**状態:** 承認 (fork **P2-5** 実装済み、Inquiry Destination 手動未)  
**日付:** 2026-12-24  
**関連:** [ADR-001](./001-notice-filesystem-enrichment.md)、[ADR-002](./002-gpl-appendix-copyright-marker.md)、[implementation-roadmap § P2-5](../implementation-roadmap.md#docs_mod_implementation-roadmap-s-p2-5)、[S2J Acknowledgements pipeline (wordpress `scanPaths`)](https://github.com/stein2nd/s2j-acknowledgements/blob/main/docs/pipeline.md)、実測ホスト [S2J Inquiry Destination](https://github.com/stein2nd/s2j-inquiry-destination)  
**コード正本:** `noticeenrichment/checkouts.go`、`noticeenrichment/composer_vendor.go`、`noticeenrichment/copyright.go`；背景は `syft/pkg/cataloger/php/package.go` (`newComposerLockPackage`)

## 背景 `{@003-composer-vendor-license-copyright:s-h001}`

### ホスト文脈 `{@003-composer-vendor-license-copyright:s-h002}`

* **WordPress プラグイン / テーマ** を [Local by Flywheel](https://localwp.com/) 等のローカル環境 (`…/wp-content/plugins/<slug>/` や `themes/<slug>/`) で開発するケースが増える。
* ランタイム依存は **PHP Composer** で `vendor/` に配置し、Notice 生成は [S2J Acknowledgements](https://github.com/stein2nd/s2j-acknowledgements) の **`wordpress` プリセット** (典型: `scanPaths: [".", "vendor"]`、fork Syft + `syft.extraArgs` で Notice enrichment 両フラグ) で行う。
* 配布 ZIP に `vendor/` を同梱する運用では、**`vendor/<package>/LICENSE`** の GPL 付録や MIT 行頭 `Copyright` を、Swift の SPM checkout と同様に **SPDX `copyrightText` → Notice Components の Copyright 列** に載せたい。

### 現行 enricher の前提 (SwiftPM 寄り) `{@003-composer-vendor-license-copyright:s-enricher-swiftpm}`

[ADR-001](./001-notice-filesystem-enrichment.md) / [roadmap §探索順](../implementation-roadmap.md#docs_mod_implementation-roadmap-s-enrichpackage) どおり、`enrichmentCheckoutDirs` は主に次を試す。

| 探索ディレクトリ (リゾルバ相対) | 想定ホスト |
| --- | --- |
| `<p.Name>` | 平坦 checkout ツリー (`dir:…/checkouts/<name>`) |
| `checkouts/<p.Name>` | SwiftPM `SourcePackages/checkouts/<name>` |

**Swift (例: [S2J Cozy Brew](https://github.com/stein2nd/s2j-cozy-brew))** では `s2j-about-window` などが `checkouts/s2j-about-window/LICENSE` に一致し、[ADR-002](./002-gpl-appendix-copyright-marker.md) と併せて Copyright が付く。

**Composer** ではオンディスク配置が **`vendor/<vendor>/<package>/`** (パッケージ名は `vendor/package` 形式、例: `s2j/wp-help-tab`) であり、**`vendor/` 接頭辞が探索リストにない**。

## 問題 `{@003-composer-vendor-license-copyright:s-h004}`

### 1. ディレクトリヒントの不一致 (scan root = プロジェクトルート) `{@003-composer-vendor-license-copyright:s1}`

| 項目 | Swift SPM 依存 | Composer 直依存 (ルート `composer.lock`) |
| --- | --- | --- |
| パッケージ名 | `s2j-about-window` | `s2j/wp-help-tab` |
| LICENSE の実パス (例) | `…/checkouts/s2j-about-window/LICENSE` | `…/vendor/s2j/wp-help-tab/LICENSE` |
| enricher が試すパス | `s2j-about-window/` ✓ | `s2j/wp-help-tab/` ✗ (実体は `vendor/s2j/wp-help-tab/`) |

`enrichCopyright` は [roadmap § enrichCopyright](../implementation-roadmap.md#docs_mod_implementation-roadmap-s-enrichcopyright) のとおり、まず `p.Licenses` の `Contents` を見てから `enrichmentCheckoutDirs` + `FindInDirs` するが、**ルート lock 由来行は LICENSE 全文が LicenseSet に載らない** ことが多い (下記 §2)。よって **§1だけで失敗** すると `copyrightText` は `NOASSERTION` のまま。

### 2. ルート `composer.lock` 専用パッケージ行の metadata `{@003-composer-vendor-license-copyright:s2}`

upstream Syft の `newComposerLockPackage` は **Primary evidence を `composer.lock` の位置のみ** に付ける (`syft/pkg/cataloger/php/package.go`)。その結果:

* `licenseDeclared` は lock の SPDX 配列から **`GPL-3.0-or-later` 等がすでに宣言済み** → フェーズ1の `needsFilesystemLicenseEnrichment` は **false** (LICENSE ファイル補完ループに入らない)。
* `License.Contents` に **vendor 内 LICENSE 全文がない** → Copyright 第1段 (`copyrightTextFromLicenseSet`) も空。
* Copyright 第2段は **誤った `enrichmentCheckoutDirs`** のみ → **GPL 付録の記入済み `Copyright (C) 20xx …` に届かない**。

GPL 付録抽出ロジック ([ADR-002](./002-gpl-appendix-copyright-marker.md)) は **LICENSE テキストに到達できれば、** 有効ですので、問題は **到達経路** です。

### 3. Ack の **2** partial スキャンとの相互作用 `{@003-composer-vendor-license-copyright:s3}`

[S2J Acknowledgements](https://github.com/stein2nd/s2j-acknowledgements) の `wordpress` プリセットは、ルート `.` (多くは `vendor/**` を exclude) と `vendor/` の **2つの SPDX をマージ** します ([pipeline § SPDX マージ](https://github.com/stein2nd/s2j-acknowledgements/blob/main/docs/pipeline.md))。

**実測 (S2J Inquiry Destination、2026-12-24):**

| partial | Syft scan root | `s2j/wp-help-tab` |
| --- | --- | --- |
| 0 | プラグインルート (`vendor/**` exclude) | `composer.lock` 由来 **1行**、`copyrightText: NOASSERTION` |
| 1 | `vendor/` | **行なし** (当該実行では `vendor/composer/installed.json` 由来の一覧が SPDX に載らず、ルート直依存は **partial-0** に偏る) |

マージ後も **partial-0の1行** が残り、**`vendor/s2j/wp-help-tab/LICENSE` に著者行があっても Notice 表の Copyright 列は空** でした。

**対照 (同じ `vendor/` ツリー内):** PHPUnit 配下の **nested `composer.lock`** 由来行 (例: `doctrine/instantiator`) は **partial-1** に載り、scan root が **`vendor/`** のため `enrichmentCheckoutDirs` の `doctrine/instantiator` が **`vendor/doctrine/instantiator`** と一致し **Copyright が付く**。  
ルート lock **のみ** の依存 (`s2j/wp-help-tab`、`erusev/parsedown` 等) は **partial-0のみ** → 上記 §1のミスマッチが顕在化する。

### 4. ホスト行との区別 `{@003-composer-vendor-license-copyright:s4}`

* **ホストプラグイン** (`s2j-inquiry-destination` / Composer 表示名行) もルート `LICENSE` 付録を載せたい要求があるが、探索失敗メカニズムは **依存と同型** (scan root 直下に `<name>/` がない)。
* Notice 製品の **`Copyright © …` 上文** (onot) はホスト側。本 ADR の主対象は **Components 表の依存行** (`s2j/wp-help-tab` 等) の `copyrightText`。

## 目標 `{@003-composer-vendor-license-copyright:s-h009}`

| 対象 | 期待 |
| --- | --- |
| Composer 名 `vendor/pkg` で、実体が `vendor/vendor/pkg/LICENSE` にある依存 | **ADR-002** どおり、付録または行頭 `Copyright` を `copyrightText` に載せる (best effort) |
| ルート `composer.lock` のみが evidence の行 | 上記と同じく、**ファイルシステム上の vendor ツリー** から LICENSE / Copyright を補完できる |
| Swift SPM / 既存 Cozy Brew 回帰 | `checkouts/<name>` 探索は **維持** (挙動不変) |
| Acknowledgements `scanPaths` | **必須変更としない** (fork 側でカバーするのが第一)。`vendor/` partial が lock 行を重複しない現状でも、**partial-0単独で vendor パスを解決** できれば足りる |

## 決定 (方針) `{@003-composer-vendor-license-copyright:s-h010}`

**採用 (実装は P2-5):** Composer / PHP レイアウト向けに、Notice enrichment の **探索ヒントを拡張** する。

### アプローチ A (必須): `vendor/<composer-name>` を `enrichmentCheckoutDirs` に追加 `{@003-composer-vendor-license-copyright:s-a-vendor-composer-name-enrichmentcheckoutdir}`

* **条件:** `p.Type == pkg.PhpComposerPkg` (または Composer 名に `/` が含まれる) かつ、パッケージ名が `vendor/segment/...` 形式でない場合。
* **追加ディレクトリ:** `path.Join("vendor", p.Name)` を、既存の `<p.Name>` / `checkouts/<p.Name>` と同列に試行 (重複除去、**`p.Name` 一致を先頭** の順序ルールは維持)。
* **scan root = プロジェクトルート** の **partial-0** で `vendor/s2j/wp-help-tab/LICENSE` に到達するのが **第一目的**。
* **scan root = `vendor/`** の **partial-1** では `vendor/s2j/wp-help-tab` は `s2j/wp-help-tab` としてすでに一致する場合があるが、**A は両方で無害**。

### アプローチ B (推奨): `enrichCopyright` に License 側と同等のフォールバック `{@003-composer-vendor-license-copyright:s-b-enrichcopyright-license}`

* `enrichmentCheckoutDirs` + `FindInDirs` で空のとき、**`licenses.RelativeToPackage`** (primary evidence のディレクトリ横) を **Copyright 専用パス** でも試す ([roadmap § enrichCopyright](../implementation-roadmap.md#docs_mod_implementation-roadmap-s-enrichcopyright) は、現状未使用)。
* ホストルートの `composer.json` / lock 隣だけでは **誤った LICENSE** を拾うリスクがあるため、**A を先**、Relative は **Locations が vendor 配下または空のとき** など eligibility を限定する。

### アプローチ C (任意・中期): `installed.json` の `install-path` `{@003-composer-vendor-license-copyright:s-c-installed-json-install-path}`

* `vendor/composer/installed.json` の `"install-path": "../s2j/wp-help-tab"` を cataloger が **パッケージ Location** に反映できれば、Relative / checkout 推論が正確になる。
* スコープは **Syft php cataloger** 変更であり、enricher 単独より広い。**P2-5では A (+ B の限定) を先に**、C は別タスクでもよい。

### 含めない (スコープ外) `{@003-composer-vendor-license-copyright:s-h014}`

* WordPress ホスト2行統合、`LicenseRef-GPL` 正規化 → [S2J Acknowledgements](https://github.com/stein2nd/s2j-acknowledgements) 側 (`packageOverrides` / 将来の製品行折りたたみ)。
* Ack の `wordpress` プリセットに `noticeDenylist` デフォルト追加 → Ack リポジトリ。
* `vendor/composer/installed.json` が **vendor-only スキャンで SPDX に出ない** 件の根治 → upstream cataloger / Acknowledgements マージ戦略 (本 ADR は **partial-0での enrichment 成功** を優先して記録)。

### Syft exclude (`--exclude` と filesystem enrichment) `{@003-composer-vendor-license-copyright:s-h015}`

**`P2-5` 実装後の実測 (2026-12-24):** `enrichmentCheckoutDirs` が `vendor/s2j/wp-help-tab` を試しても、スキャンに **`--exclude './vendor/**'`** が付いているとリゾルバが vendor 配下の LICENSE を読めず、`copyrightText` は **`NOASSERTION` のまま**。**exclude なし** のルート scan では `Copyright (C) 2026 …` まで付く。

| 条件 | `s2j/wp-help-tab` の Copyright 補完 |
| --- | --- |
| ルート scan、vendor ツリー **可視** | **可** (アプローチ A) |
| ルート scan + `exclude './vendor/**'` (Ack **partial-0** 典型) | **不可** (探索パスは正しくてもファイル未索引) |

**含意:** fork だけでは [Ack `scan.exclude`](https://github.com/stein2nd/s2j-acknowledgements/blob/main/docs/pipeline.md) と **両立しない**場合がある。Notice 表まで載せるには Ack 側で **exclude 方針の見直し**、**partial-1で lock 行を vendor 可視とマージ**、または **`packageOverrides`** が必要 ([integration § WordPress / Composer](../integration/s2j-acknowledgements.md#s2j-acknowledgements-s-wordpress-composer-p2-5))。

## 受け入れ基準 `{@003-composer-vendor-license-copyright:s-h016}`

### ユニットテスト (`noticeenrichment/`) `{@003-composer-vendor-license-copyright:s-noticeenrichment}`

| ケース | 期待 |
| --- | --- |
| fake resolver + `vendor/s2j/wp-help-tab/LICENSE` (GPL 付録 + `Copyright (C) 2026 …`) | パッケージ名 `s2j/wp-help-tab`、`Type` Composer、scan root `.` で `copyrightText` が著者行のみ ([ADR-002](./002-gpl-appendix-copyright-marker.md)) |
| 既存 `checkouts/foo` フィクスチャ | **回帰なし** |
| scan root `vendor/` + `doctrine/instantiator` | **回帰なし** (既存どおり Copyright 付与) |

### 手動 (WordPress ローカル開発) `{@003-composer-vendor-license-copyright:s-wordpress}`

前提: fork `bin/syft`、両 Notice フラグ、ホスト `ack.config.json` に `tools.syftPath` + `extraArgs` ([integration/s2j-acknowledgements.md](../integration/s2j-acknowledgements.md))。

1. [S2J Inquiry Destination](https://github.com/stein2nd/s2j-inquiry-destination) (または Local Sites 上の同等ツリー) で `vendor/s2j/wp-help-tab/LICENSE` 付録に記入済み Copyright がある。
2. `s2j-acknowledgements generate --keep-intermediate --verbose`
3. **単体 Syft** (exclude なし) で `copyrightText` が空でないこと。
4. **Ack `generate`** (現行 `scan.exclude` で `vendor/**` あり) — E2E が閉じるかは Ack 設定次第。閉じない場合は [§Syft exclude](#003-composer-vendor-license-copyright-s-syft-exclude) を満たす設定変更後に、`sbom.spdx.json` と `ACKNOWLEDGEMENTS.md` の **`s2j/wp-help-tab` Copyright 列** を確認。

記録先: [test-results.md § P2-5](../test-results.md#docs_mod_test-results-s-p2-5-composer-vendor)。

## 下流・運用 `{@003-composer-vendor-license-copyright:s-h019}`

| 層 | 役割 |
| --- | --- |
| **fork (本 ADR)** | `vendor/<name>` 探索、必要なら Copyright 用 Relative フォールバック |
| **Acknowledgements** | `scanPaths` / マージは現状維持可。ドキュメントで「Composer 直依存は fork **P2-5** 依存」を [sbom-license-copyright-trace](https://github.com/stein2nd/s2j-acknowledgements/blob/main/docs/sbom-license-copyright-trace.md) 等に追記可 |
| **監査の短期回避** | Ack `pipeline.packageOverrides` で `s2j/wp-help-tab@…` の `copyright` ([ADR-001 #9](./001-notice-filesystem-enrichment.md)) |

## 実装チェックリスト `{@003-composer-vendor-license-copyright:s-h020}`

- [x] `checkouts.go` + `composer_vendor.go`: `enrichmentCheckoutDirs` に `vendor/<p.Name>` (`PhpComposerPkg`)
- [x] `copyright.go`: 限定付き `RelativeToPackage` フォールバック (方針 B)
- [x] `checkouts_test.go` / `filesystem_enrichment_test.go` + testdata `composer-project/vendor/s2j/wp-help-tab/LICENSE`
- [x] [implementation-roadmap.md](../implementation-roadmap.md) § P2-5、[status.md](../status.md)、[CHANGELOG.md](../CHANGELOG.md)、[test-results.md](../test-results.md)
- [ ] 手動: S2J Inquiry Destination Notice 表