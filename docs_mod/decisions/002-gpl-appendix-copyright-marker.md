# stein2nd/syft — ADR-002 (docs_mod): GPL 付録マーカー近傍の Copyright 優先

**状態:** 承認 (fork **P2-4** 実装済み、Cozy Brew 手動受け入れ: 2026-12-19)  
**日付:** 2026-12-19  
**関連:** [ADR-001](./001-notice-filesystem-enrichment.md)、[anchore/syft#5775](https://github.com/anchore/syft/issues/5775)、[Cozy Brew ack-sbom-license-trace focus #8](https://github.com/stein2nd/s2j-cozy-brew/blob/main/docs/ack-sbom-license-trace.md)、[test-results § focus #8](../test-results.md#docs_mod_test-results-s-cozy-brew-focus-notice)  
**コード正本:** `syft/pkg/cataloger/noticeenrichment/copyright.go`

## 背景 `{@002-gpl-appendix-copyright-marker:s-h001}`

Notice enrichment は LICENSE 全文から **行頭が `Copyright` (タイトルケース)** の行を拾い `; ` で連結します ([ADR-001 決定 #5](./001-notice-filesystem-enrichment.md#001-notice-filesystem-enrichment-s-h001))。

GPL-3.0の **ルート `LICENSE`** には、典型として下記が同居します。

| 出所 | 例 | 現行ヒューリスティック |
| --- | --- | --- |
| ライセンス本文先頭 | `Copyright (C) 2007 Free Software Foundation, Inc. …` | 採用 |
| 付録「How to Apply…」の記入例 | `<one line…>` の直後の `Copyright (C) 2024 …` | 採用 (順序上後ろ) |
| 対話モード例 (任意) | `S2J About Window  Copyright (C) 2024 …` | **不採用** (行頭が製品名) |
| 未記入テンプレート (他パッケージ) | `Copyright (C) <year>  <name of author>` | 採用 |

[S2J Cozy Brew](https://github.com/stein2nd/s2j-cozy-brew) の `s2j-*` GPL 行では、Components 表の Copyright 列に **FSF 行 + プレースホルダ** が残り、付録で記入済みの **著者年** が主表示にならないことがあります ([test-results](../test-results.md#docs_mod_test-results-s-cozy-brew-focus-notice))。ホスト側の `packageOverrides` で都度直すより、Syft 側で **GPL 付録の意図** に沿った best effort を足します。

## 決定 `{@002-gpl-appendix-copyright-marker:s-h002}`

**採用:** アプローチ **2: マーカー近傍優先** (Syft `extractCopyrightLines` 内)。

1. LICENSE テキストを行分割し、各行について **GPL 付録マーカー** に一致したら、その行の **直後 `lookahead` 行** までを「付録記入ウィンドウ」とみなす。
2. ウィンドウ内で次を **すべて** 満たす行だけを `copyrightText` 候補とする。
   * 既存と同様、トリム後に `looksLikeCopyrightLine` が true
   * **4桁の暦年** を含む (`19xx` / `20xx`)
   * プレースホルダではない (`<year>`、`<name of author>` 等を含まない)
3. 候補が **1件以上** あれば、**それらだけ** を `; ` 連結して返す。**GPL 本文先頭の FSF 行やウィンドウ外の行は出さない**。
4. 候補が **0件** なら、**従来どおり** 全文スキャン (現行 `extractCopyrightLines` のフォールバック)。MIT 単条 LICENSE 等は挙動不変。

**マーカー (初版):** 行文字列が次を **大文字・小文字無視で部分一致** する。

```text
one line to give the program
```

(`GPL-3` の `<one line to give the program's name and a brief idea of what it does.>` および `GPL-2` 近縁表現を同一トリガーに含める)

**定数 (実装):**

| 名前 | デフォルト | 意味 |
| --- | ---: | --- |
| `gplAppendixMarkerSubstring` | 上記文字列 | マーカー判定 |
| `gplAppendixCopyrightLookahead` | **5** | マーカー行の **次の行から** 最大何行まで見るか |

**含めない (スコープ外):**

* 行途中の `…  Copyright (C) 20xx` (対話モード例) の自動採用: **`ADR-002` ではマーカー直後の行頭 `Copyright` のみ**
* 法的な正しさの保証: 引き続き **Notice 向け best effort** ([ADR-001](./001-notice-filesystem-enrichment.md))
* 新しい CLI フラグ: copyright フラグ ON 時に常に適用 (GPL でマーカーがないファイルはフォールバック)

## 受け入れ基準 `{@002-gpl-appendix-copyright-marker:s-h003}`

### ユニットテスト (`copyright_test.go`) `{@002-gpl-appendix-copyright-marker:s-copyrighttest-go}`

| ケース | 期待 `copyrightText` |
| --- | --- |
| 既存 MIT 抜粋 | 変更なし (`Copyright (c) Apple Inc.` 等) |
| 既存 `gplBoilerplateExcluded` 抜粋 (マーカーなし) | 変更なし |
| `s2j-about-window` 相当 (マーカー + `Copyright (C) 2024  Koutarou Ishikawa`) | **`Copyright (C) 2024  Koutarou Ishikawa` のみ** (FSF 行なし) |

フィクスチャ: `noticeenrichment/testdata/licenses/s2j-about-window-LICENSE` — [s2j-about-window](https://github.com/stein2nd/s2j-about-window) のルート `LICENSE` をコピー (再現用)。

### 手動 (任意、Cozy Brew) `{@002-gpl-appendix-copyright-marker:s-cozy-brew}`

```zsh
npm run build:go   # docs_mod から
syft scan "dir:…/SourcePackages/checkouts/s2j-about-window" -o spdx-json=/tmp/ack.spdx.json \
  --notice-filesystem-enrichment --notice-filesystem-enrichment-copyright
jq -r '.packages[] | select(.name=="s2j-about-window") | .copyrightText' /tmp/ack.spdx.json
```

期待: `Copyright (C) 2024  Koutarou Ishikawa` (セパレータや FSF 接頭辞なし)。

`npm run ack:generate` 後の `ACKNOWLEDGEMENTS.md` で `s2j-about-window` 行の Copyright 列が上記に寄ること ([Cozy Brew trace](https://github.com/stein2nd/s2j-cozy-brew/blob/main/docs/ack-sbom-license-trace.md) に追記)。

## 上流・下流 `{@002-gpl-appendix-copyright-marker:s-h006}`

* **anchore PR2 (`#5729` 系):** マージ後の follow-up コミット、または PR 本文の「Notice heuristic」注記として [upstream-pr/001](../upstream-pr/001-notice-filesystem-enrichment.md) に追記可。
* **Ack / Cozy Brew:** `packageOverrides` は **監査・例外用** のまま ([ADR-001 #9](./001-notice-filesystem-enrichment.md))。本 ADR 充足後は `s2j-about-window` の override **不要** が目標。
* **リスク:** マーカー文言がない GPL 派生物はフォールバックのまま FSF 行が残る。マーカーはあるが、年がないテンプレートだけのパッケージは、フォールバック。

## 実装チェックリスト `{@002-gpl-appendix-copyright-marker:s-h007}`

- [x] `copyright.go`: `extractGplAppendixCopyrightNearMarker` + `extractCopyrightLines` 分岐
- [x] `copyright_test.go` + `testdata/licenses/s2j-about-window-LICENSE`
- [x] `implementation-roadmap.md` § P2-4
- [x] `CHANGELOG.md` unreleased
- [x] `test-results.md`: 単体 + Cozy Brew 全文 (2026-12-19)
- [x] `status.md`: `P2-4` 進捗