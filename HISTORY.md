# asql 実装履歴 (Project History)

これまでに完了した主要な機能・マイルストーンの記録。

## v0.12.10 — 到達可能な脆弱性の解消（go 1.26.12）
**PR**: #132
**実装**: 週次の `govulncheck`（2026-12-14）が、前週に通っていた同じコミットで失敗するようになった。新たに公開された GO-2026-7049（HTTPS プロキシ経由の HTTP/2 接続が宛先の authority でプールされる）・GO-2026-7051（`net/http` の IDNA 処理での CPU 過剰消費）・GO-2026-7052（`net/http/httputil` の ReverseProxy で多数の trailer 転送時の CPU 過剰消費）（いずれも go1.26.12 で修正）に、`ai.Client.GenerateSQL` → `http.Client.Do` などの経路で到達していたため。`go` ディレクティブを 1.26.11 → 1.26.12 に上げて解消。コード変更・機能追加なし。

---

## v0.12.9 — 品質監査（2026-11-12）の指摘対応
**PR**: #125, #126, #128
**実装**: Issue #124 の 14 件（優先 1〜7・次点 8〜13・要仕様確認 14）の修正。機能追加なし。「見送り」の項目には手を付けていない。

**データ消失（#126, 項目 1）**: `profiles.yaml` / `snippets.yaml` の解析に失敗しても、警告だけ出して空リストに Upsert して保存していたため、構文エラーのあるファイルに `--save-profile` を 1 回実行すると既存項目が全消失した（CLI で再現済み）。「ファイルなし」と「読み込み失敗」を区別し、CLI は既存ファイルを残してエラー終了、TUI は読み込みに失敗したファイルへの保存を拒否する。ファイルがない場合は従来どおり新規保存できる。

**CI・露出（#125, 項目 2〜7）**: 通常接続の MySQL / PostgreSQL 統合テストが読む環境変数を CI と同じ `ASQL_TEST_*_DSN` に揃え、常にスキップされていたのを解消（項目 2）。`MaskDSN` が `sslpassword` と、同じキーの 2 番目以降の値も伏せるようにした（項目 3。`?password=&password=secret` が素通しだった）。統合テスト用 compose のポートを `127.0.0.1:` に限定（項目 4）。AI 応答の読み込みを 1 MiB までにし、エラー応答が上限を超えたときはステータスコードだけを返す（項目 5）。AI エラーを `sanitize` してから描画（項目 6）。CLAUDE.md / NOTES.md の監査出力先を `docs/ai-audit.md` に修正（項目 7）。

**観察結果の正しさ（#125, 項目 8〜13）**: 混在型の並べ替えと min/max に全順序を定めた — 「数値 → 時刻 → テキスト」の順で、比較は同じ種類どうしの中だけ。NaN は数値の最後（PostgreSQL と同じ）。等しい値（`42` と `42.0`）は文字列で決め、行の順序に左右されない（項目 8。1 万行で約 29ms → 31ms）。Compare の差分と Distinct で `Kinds` を使い、表示文字列では区別できない NULL / 空 / blob を区別する。INT と TEXT のような型の違いだけでは差分にしない（DB 間比較で全セルが光るため）。ソートで表示用コピーの `Kinds` を捨てていたのもやめた（項目 9）。`x`（切替 + 再実行）は選択時点の SQL を `connSwitchedMsg` に載せて運ぶ（項目 10）。切替待ち中に現在の接続を選び直すと `switchSeq` を進め、先行の切替が後から適用されないようにした（項目 11）。SQLite の接続寿命を無期限にした — `:memory:` だけでなく TEMP テーブル・ATTACH・PRAGMA も接続単位で消えるため全 SQLite 接続が対象で、bring 側の個別の上書きは削除（項目 12）。空プレフィックスの列補完で初回 Tab に候補が出なかったのを、保留状態を bool で別に持って修正（項目 13）。

**Compare の DETAIL（#128, 項目 14）**: Compare 中に左（固定）ペインにフォーカスして `Enter` を押しても、DETAIL は右（アクティブ）ペインの行を開いていた。仕様を「DETAIL はフォーカス中のペインを読む」に決め（2026-12-09、「左ペインでは DETAIL を開かない」案と比べてユーザーが選択）、`n`/`N` もそのペインのカーソルを動かす。開けるかどうかもフォーカス中のペインの行数で判定する。DETAIL が左ペインを表示している間は、新しい結果が届いても閉じず、フィールドカーソルもクランプしない（左は固定スナップショットのため）。端末を狭めて Compare が閉じたときは NORMAL に戻す（同じカーソル位置で右の行を見せないため）。

---

## v0.12.8 — 到達可能な脆弱性の解消（go 1.26.11）
**PR**: #123
**実装**: 週次の `govulncheck`（2026-11-16）が、前週に通っていた同じコミットで失敗するようになった。新たに公開された GO-2026-6859（`net/http` の MaxBytesReader のヘッダ競合による HTTP/1 サーバのクラッシュ、go1.26.11 で修正）に `ai.Client.GenerateSQL` → `http.Client.Do` などの経路で到達していたため。`go` ディレクティブを 1.26.10 → 1.26.11 に上げて解消。コード変更・機能追加なし。

---

## v0.12.7 — 到達可能な脆弱性の解消（go 1.26.10）
**PR**: #121
**実装**: 週次の `govulncheck`（2026-10-26）が、前週に通っていた同じコミットで失敗するようになった。新たに公開された GO-2026-6809（`crypto/x509` の侵害された中間証明書の不信任化、go1.26.10 で修正）に `main.go` → `fmt.Fprintf` 経由で到達していたため。`go` ディレクティブを 1.26.9 → 1.26.10 に上げて解消。コード変更・機能追加なし。

---

## v0.12.6 — 到達可能な脆弱性の解消（go 1.26.9・x/text）
**PR**: #120
**実装**: 週次の `govulncheck`（2026-10-12）が、前週に通っていた同じコミットで失敗するようになった。新たに公開された脆弱性に到達していたため。`go` ディレクティブを 1.26.8 → 1.26.9 に上げて標準ライブラリの 9 件（GO-2026-6603, -6605, -6607, -6608, -6610, -6611, -6612, -6613, -6617）を、`golang.org/x/text` を v0.39.0 → v0.41.0 に上げて GO-2026-6629 を解消。コード変更・機能追加なし。

---

## v0.12.5 — メンテナンス期 第 3 巡の追補（#118 のマージ後レビュー）
**PR**: #119
**実装**: #118 のマージ後レビューで見つかった問題の修正。機能追加なし。

**UI の整合性（#119）**: #118 で読み取り専用の文の後は `Tables()` を再取得しなくなったため、起動時などにテーブル一覧の取得が一度失敗すると、DDL/DML を実行するか接続を切り替えるまでサイドバーとテーブル名補完が空のままになっていた（#118 以前は次の SELECT で回復していた。#118 で Codex が指摘していたが未対応のままマージされた）。失敗を `sidebar.loadFailed` に記録し、失敗が残っている間はクエリ種別を問わず再取得する。再取得が重なったとき古い方の結果が後から届いて状態を巻き戻さないよう、テーブル一覧の読み込みに接続内の seq（`sidebar.loadSeq`）を持たせ、最新以外は捨てる（#119 の Codex 指摘）。`TestQueryExecuted_RetriesTableLoadAfterFailure` / `TestTablesLoaded_DiscardsSupersededLoad` を追加。

**性能（#119）**: `e` キーが列の有無を見るためだけに全行をソートし、エクスポート時に再ソートしていたのを、ペイン選択だけを行う `exportPane` に分けて解消。

---

## v0.12.4 — メンテナンス期 第 3 巡の完了（#90 の残り 7 件）
**PR**: #118
**実装**: Issue #90 の残り 7 件の修正。機能追加なし。これで #90 は全 12 件対応済み。

**UI の整合性**: 履歴ナビ中に履歴エントリを実行してもドラフトが消えないようにした。エクスポートが表示中のペインとソート順を反映するようにした。AI 送信に専用の cancel / seq を持たせ、実行中クエリを黙ってキャンセルしないようにした。STATS の行の折り返しで下端が欠けるのを、各行を contentWidth で切って修正。DETAIL の scroll を `updateDetail` で確定し、長い値で下端が欠けるのを修正。

**性能**: `readonly.Check` が読み取り専用と判定した文の後は `Tables()` を再取得しない（副作用: 別クライアントによるテーブルの作成・削除は、asql 側で DDL/DML を実行するか接続を切り替えるまで反映されない）。ソートを decorate-sort-undecorate にし、列ごとのセル最大幅をキャッシュ（1 万行で 68.7ms → 30.3ms）。

---

## v0.12.3 — メンテナンス期 第 3 巡の追補（#116 のレビュー指摘）
**PR**: #117
**実装**: #116 のレビュー指摘 1 件の修正。機能追加なし。

**UI の整合性（#117）**: #116 で入れた「新しい結果で STATS/DETAIL を閉じる」処理が、viewport を再構築する `applyResult` の後に走っていたため、STATS 表示中にクエリが完了したとき・DETAIL 表示中に空の結果が返ったときに、選択中カラムのヘッダーハイライトがない状態のまま次の入力まで残っていた。`resetResultOverlays` を `applyResult` の前に移した（`m.lastResult` はこの時点で更新済み）。`TestNewResultResetsStatsAndDetail` / `TestEmptyResultLeavesDetailMode` でハイライトの描画を assert。

---

## v0.12.2 — メンテナンス期 第 3 巡（toolchain・依存更新と #90 の一部）
**PR**: #116
**実装**: go 1.26.8 と直接依存 5 件（sqlite / pgx / mysql / x/ansi / runewidth）の更新、Issue #90 の 12 件のうち 5 件の修正。機能追加なし。

**永続化**: `AtomicWrite` が rename の前に一時ファイルを fsync するようにした（電源断で rename だけが残り空ファイルになるのを防ぐ）。親ディレクトリの fsync はベストエフォート — 拒否するファイルシステム（ネットワークマウント・WSL drvfs）で、書き込み済みの操作をエラー扱いにしないため。CSV エクスポートも `os.WriteFile` 直書きから `AtomicWrite` に。

**UI の整合性**: 補完が入力済みの綴りを残して接尾辞だけ足していた（`FROM US` → `USers`）のを、入力済みプレフィックスを候補の綴りで置換するよう修正。新しい結果が届いたとき、STATS の古い統計・計算中の結果を破棄して NORMAL に戻し、DETAIL のカーソルを新しい列数にクランプ（行が 0 なら NORMAL に戻す）。

**残り**: #90 は 7 件（履歴ドラフト消失・エクスポートがソート順を無視・AI 送信が実行中クエリをキャンセル・毎クエリの `Tables()` 再取得・ソートの ParseFloat・STATS/DETAIL のレイアウト 2 件）が未対応。

---

## v0.12.1 — メンテナンス期 第 2 巡（ホストなし DSN の露出とパネル寸法）
**PR**: #114, #115
**実装**: v0.12.0 以降のバグ修正 2 件。機能追加なし。

**認証情報の露出（#114, Issue #113）**: ホストを持たない DSN（`postgres://alice:secret@/db` など）では `DisplayName` が生の DSN にフォールバックし、パスワードがステータスバーと compare ペインのラベルに出ていた。pgx は Unix ソケット、go-sql-driver は 127.0.0.1 で実際に接続できるため、壊れた DSN だけの経路ではない。フォールバックを `MaskDSN(dsn)` にした（`localhost` 表示はソケット経由であることを隠すため採らない）。

**UI の寸法（#115）**: lipgloss v1 の `Width`/`Height` は枠線を含まないため、枠付きパネルが割り当てより 2 セル大きく描かれ、結果パネルの右・下の枠が常に欠け、compare の右ペインが画面外にはみ出していた。枠込みで w×h に収める `framedPanel` を導入し、サイドバー幅・ステータスバー（常に 1 行、ヒントから先に `…` で切る）・高さ計算（JoinVertical 分として引いていた 2 行を戻す）を合わせて直した。`TestViewFitsTerminal` / `TestStatusBarStaysOneRow` で端末サイズちょうどに収まることを固定。

---

## v0.12.0 — メンテナンス期 第 1 巡（レビュー指摘の解消と readonly 層2 の拡張）
**PR**: #60〜#64, #69, #73〜#78, #92〜#103, #106〜#112
**実装**: v0.11.0 以降、メンテナンス期に入って 3 回の監査・全体レビュー（2026-08-30 / 08-31 / 09-07）で再現した指摘を 1 件 1 PR で解消した。機能追加は readonly 層2 の拡張だけ。

**2026-08-30 の監査（#60〜#64, #69, #73〜#78）**: JSON エクスポートの重複キー除去で元ヘッダを保持（#60）、MySQL の DSN を文字列連結ではなく driver の `Config` で組み立て（#61）、接続切替後の古いテーブル一覧ロードを破棄（#62）、数値に見える BLOB を数値昇格の前に BLOB と分類（#63）、`govulncheck` を PR・main・週次で CI 実行（#64）。Stats overlay と各 overlay の幅計算をルーン数ではなくセル幅で行い（#69, #73, #74, #75）、サイドバーのテーブル名をサニタイズ（#77）、active な bring DB への bring 後にテーブル一覧を再読込（#76）、Windows コンソールで Ctrl+Enter が効かない旨を README に明記（#78）。

**readonly 層2 を MySQL / PostgreSQL に拡張（#103）**: Docker の実サーバ（`mysql:8.4` / `postgres:17`）で「DSN パラメータがプール内の全コネクションに効く」ことを計測してから入れた。MySQL は `transaction_read_only=1`、PostgreSQL は `default_transaction_read_only=on`。ただし SQLite の `mode=ro` と違い、どちらもセッション自身が `SET` で外せるので**強度は揃っていない**。外す文を拒否するのは層1 で、層1 が防御の本体であることは変わらない。変数を知らないサーバ（MariaDB 11.1 未満・プーラー配下）ではパラメータなしで再接続する。統合テストは `testdata/compose.yaml` + `//go:build integration`（`go.mod` は不変）。

**認証情報の露出（#93, #106）**: `mysql://` / `postgres://` の URL パースエラーが `*url.Error` を `%w` で保持し、パスワードを stderr と TUI に出していた。`db.URLParseError` に集約して元エラーを包まない形にし、`MaskDSN` の malformed 経路も監査して 3 件（パスワード中の `/`、短すぎるマッチ、大文字の `?PASSWORD=`）を塞いだ。過剰マスク側に倒したため #93 の期待値を 1 件反転している。正常系のホストなし DSN の漏洩は #113 に分離。

**UI の正確性（#92, #95〜#102, #107〜#111）**: スニペット/プロファイル削除時のリストコピー（#92）、補完 prefix を表示幅ではなくルーン列で索引（#95）、キャンセル時の `querySeq` bump（#96）、`?` を含む SQLite パス（#97）、`time.Time` のサブ秒精度と時刻対応の比較（#98）、viewport の rebuild-skip cache 復活（#99）、compare の paneHeight クランプ（#100）、補完ポップアップのオーバーレイ化（#101）、接続切替の世代ガードと `Prepare`/`Activate` 分離（#102）。2026-09-07 の巡では、ヒストグラムの bin 添字を `[0,1]` 正規化から求めて amd64 の panic を止め（#107。arm64 では panic せず 1 bin に潰れるため、テストは bin ごとの件数を assert する）、compare ペイン切替で table の Focus も移し（#108）、ペインのラベルを結果の出所 `lastConn` に（#109）、全テーブル列補完を 1 Cmd の一括取得にしてキャッシュ上限は補完後に効かせ（#110。65 テーブル以上で取得ループが止まらなかった）、2^53 超の整数を厳密比較（#111。float64 で同点のときだけ `big.Rat`）。

**SQL 分類（#94, #112）**: MySQL の `Schema()` がビューで失敗する問題（#94）。`LeadingKeyword` の境界を空白から識別子の終わりに変え、`SELECT(1)` / `VALUES(1)` の結果が Exec 経路で捨てられる問題を修正（#112）。readonly の分類表への影響は「先頭識別子が許可キーワードで直後に非識別子文字が来る文」が新たに許可されるだけで、新たに拒否されるものはない。

---

## readonly mode (`--readonly`)

**実装**: 本番DBを観察用途で開くための読み取り専用セッション。守る対象は「意図しない書き込み」であって「意図的な書き込み」ではなく、完全なSQLサンドボックスは非目標（`docs/readonly-design.md`）。

二層構成。**層1（主）**は `internal/db/readonly` の `DBAdapter` ラッパで、`Query` の先頭で文を分類する。ここが SQL の唯一の実行経路なので、SQLエディタ・スニペット・履歴・サイドバーの生成SELECT・AI が書き込んだSQLがすべて追加対応なしに同じ制約を受ける。`Tables`/`Columns`/`Schema` はアダプタ内部の固定クエリなので素通し。分類は許可リスト方式で、**未知のキーワードは拒否**する。

先頭キーワードだけでは足りない3つの経路を個別に塞いだ。(a) **データ変更CTE** — `WITH gone AS (DELETE FROM t RETURNING *) SELECT * FROM gone` は `CteBodyKeyword` が `select` を返すため本体だけ見ると通る。`dbutil.CteTermKeywords` を追加し、`AS (` で始まる全項（入れ子含む）の先頭キーワードを検査する。(b) **`EXPLAIN ANALYZE`** — PostgreSQL は対象文を実際に実行する。`dbutil.StripExplain` で対象文を取り出し、同じ分類を再帰適用する（`ANALYZE` を特別扱いしない形）。(c) **複文** — `SELECT 1; DELETE FROM t` は先頭が `select`。`dbutil.HasMultipleStatements` で末尾以外の区切りを拒否する。PRAGMA は「`=` の有無」ではなくスキーマ参照系の許可リストで判定する（SQLite は関数構文の setter `PRAGMA query_only(0)` を受け付けるため）。

**PR #52 レビュー対応**: Codex の指摘で `SELECT ... INTO` の穴を塞いだ。PostgreSQL の `SELECT * INTO backup FROM t` はテーブルを作って埋め、MySQL の `SELECT ... INTO OUTFILE` はサーバにファイルを書くが、どちらも先頭キーワードが `select` のため素通りしていた（実測で確認）。許可対象の文でも裸の `INTO` を含むものは拒否する。

**スキャナの方針転換（レビュー3巡の結果）**: 当初は方言ごとの字句規則を実装したが、1つ直すたびに次が出た。3巡で計6件、すべて「読み取り文に見える書き込み」— `#`（MySQL では行コメント / PostgreSQL ではビット XOR 演算子）、`--`（MySQL だけ後ろに空白が必要）、`\'`（終端が `NO_BACKSLASH_ESCAPES` / `standard_conforming_strings` / `ANSI_QUOTES` というサーバ設定次第）、`/*! ... */`（MySQL/MariaDB は中身を実行する）。これは設計文書が非目標に挙げた「方言ごとの全構文を追いかける作業」そのもので、続ける限り穴は「まだ見つかっていないだけ」になる。

そこで**スキャナから方言を外し、移植可能な部分集合だけを読む形に反転させた**（`dbutil.UnlexableReason`）。読むのは引用符の二重化で閉じる `'...'` / `"..."` / `` `...` ``、`[...]`、空白必須の `-- `、素の `/* ... */` のみ。外れるものは接続先に関わらず拒否する。`Dialect` の追加フラグ5つと専用関数3つが1規則に畳まれ、`readonly.Check` は DB 種別を取らなくなった。失うのは方言固有の書き方だけで、移植可能な綴り方（引用符の二重化、ダッシュの後の空白）は常に使える。

**層2（従）**は SQLite のみ。`file:<path>?mode=ro` で開き、`PRAGMA query_only(0)` を実行しても書き込みが戻らないことをテストで固定した。MySQL / PostgreSQL は実サーバで検証できないため層1のみで出荷。したがってこの2つでは層1が唯一の防御であり、上記 (a)(b) は「あれば良い」ではなく必須。

**配線**: スコープはセッション全体 `--readonly` のみ（`profiles.yaml` のキーと `ASQL_READONLY` は用意しない）。`connManager` がフラグを持ち、セッション中に開く接続も `opener.OpenReadonly` を通す。`Register` 経由のローカル bring DB は writable のまま残し、readonly セッションでも Bring & Join が使える。ステータスバーは接続ごとに `prod:SQLITE ro` と表示する（bring DB に切り替えると `ro` は消える＝無い保護を主張しない）。拒否メッセージは何が拒否されたかを名指しする（`readonly: DELETE is not allowed (asql --readonly)`）。

---

## Phase 3: Bring & Join — 型情報保持と provenance
**実装**: `QueryResult` に `Kinds [][]db.Kind`（NULL/Empty/Int/Float/Blob/Text）を追加し、スキャン時点でセルごとの意味を記録。`bring.Materialize` はこれを使って (a) 列ごとに SQLite affinity を宣言（INTEGER/REAL/TEXT/BLOB、混在列は型無し宣言＝BLOB affinity で各値の storage class を保持）、(b) 各セルを int64/float64/[]byte/string/NULL として bind する。数値ソート・JOINが文字列比較にならず、SQL NULL と文字列 `"NULL"`、空文字と `""` が区別可能になった。`Rows [][]string` は不変なので描画・ソート・エクスポート・比較の各経路は無改修、NULL/空文字の表示仕様も維持。`Kinds` が nil の `QueryResult` は従来の全TEXT挙動にフォールバックする。
併せて `bring.Source`（持ち寄り順・ローカル表名・取得元接続・元クエリ）を導入し、bring DB 内の `_asql_bring` テーブルへデータと同一トランザクションで記録。行数・列数・truncated フラグも保持する。専用モードやオーバーレイは追加せず、既存のクエリ経路で `SELECT * FROM _asql_bring` として観察できる。ステータスバーは `(local bring: N tables)` を表示。
Stats overlay の NULL 率も表示文字列一致ではなく kind で判定するようになり、値が文字列 `"NULL"` の列でも正確になった。
**PR #50 レビュー対応**: (1) 整数と浮動小数が混在する列の `REAL` 宣言を撤回。SQLite の REAL affinity は bind した整数を浮動小数へ強制変換するため `9007199254740993` が `9007199254740992` に壊れていた。型無し宣言なら各値の storage class が保たれ、`ORDER BY` の数値順と `integer 3 = real 3.0` の JOIN も成立する。(2) `[]byte` の UTF-8 妥当性ではなく driver 報告の列型でバイナリ判定するよう変更。中身がたまたま UTF-8 妥当な BLOB 列が TEXT として持ち寄られ `X'"'"'616263'"'"'` との比較が外れていた。go-sql-driver は charset で `TEXT`/`BLOB` を分けるため MySQL の文字列データには影響しない。(3) provenance のクエリを `queryHistory` 末尾ではなく `queryExecutedMsg.query` 経由で受理された結果に紐付け（履歴は実行前に追記される「試行の記録」のため、後続クエリの失敗時に誤ったクエリが記録されていた）。(4) bring DB に接続中の持ち寄りでステータスバーの件数が更新されない問題を修正。

---

## bubbles/table の ANSI 幅バグ修正（vendor + 2行パッチ）
**実装**: `bubbles/table` v1.0.0 は `runewidth.Truncate` でセル幅を測るが、`runewidth.StringWidth` は ANSI エスケープのバイトを表示幅として数える。列幅が約27セル未満だとスタイル付き文字列がエスケープの途中で切断され、端末が残りを飲み込むため、**カラム型注釈が不可視**になり、**比較モードの差分セルは内容ごと消える**状態だった（幅の広い列では正常に描画されるため長期間気づかれなかった）。
上流の修正 charmbracelet/bubbles#884（`ansi.Truncate` への2行変更）はマージ先が v2 系のみで、v1 向け同一 PR #883 は未マージのまま閉鎖。bubbles v2 移行は bubbletea v2 / lipgloss v2 を巻き込むため見合わないと判断し、`internal/ui/table/` に v1.0.0 の `table.go`（450行・MIT、LICENSE 同梱）を vendor して上流と同じ2行だけを適用した。`x/ansi` は既に間接依存のため新規依存はゼロ。上流のテストスイートは vendor せず、パッチ対象の挙動だけを覆う `table_test.go` を自前で用意（未修正コードで落ちることを確認済み）。型注釈・選択カラムの reverse 強調・差分セルのハイライトがすべて色付きのまま復活。

---

## ドキュメント同期
**実装**: README.md の AI 設定 Examples がフラット形式（`ai_endpoint:` をトップレベル）で書かれており、`internal/config` が期待するネスト形式（`ai:` 配下）と食い違っていた問題を修正。両 README に Stats overlay（`d` キー、NULL率・distinct・min/max・sparkline・histogram・10k行スキップ）と Bring & Join（`b`/`J` の手順、型保持、`_asql_bring` の列定義）の節を追加。キーバインド表に欠けていた `d` と STATS モードを追加。README.ja.md に AI の環境変数オーバーライド表を追加。

---

## 定期メンテナンス — 依存更新と到達脆弱性の解消
**PR**: #48, #49
**実装**: 直接依存を更新（`jackc/pgx/v5 v5.10.0`、`go-sql-driver/mysql v1.10.0`、`modernc.org/sqlite v1.53.0`）し、`govulncheck ./...` が検出した到達可能な脆弱性 GO-2026-5004（pgx のプレースホルダ混同による SQL インジェクション）を解消。`go vet` / `go test` が全パスでも `govulncheck` は独立に回す必要があることを確認した（LESSONS.md「定期メンテナンス」）。依存更新時は `go.mod` の `go`/`toolchain` ディレクティブが意図せず引き上げられていないか diff で確認する。

---

## TUI レイアウト・モード遷移の堅牢化
**PR**: #43, #44
**実装**: 極端に狭い端末での描画崩れとモード遷移の不整合を修正。`overlay.go` の `calcModalWidth` の下限を実画面幅でクランプし、モーダルが画面外へはみ出さないようにした。AI / Snippet / Profile / SearchHistory の各 overlay で `textinput.Width` が固定値のまま `modalWidth` の縮小に追従していなかった問題は、`View()` 内での状態変異ではなく `resize()` への集約で解決した（「`View()` は純粋関数として保つ」ルール。PR #44 のレビューで 4 箇所の違反を指摘され追加コミットで是正）。

---

## Go toolchain の pin
**PR**: #42（closes #41）
**実装**: `go.mod` の toolchain を `go1.26.2` に pin。以降の依存更新でこのディレクティブが意図せず引き上げられていないことを毎回確認する。

---

## CLI インターフェース整備 (v0.6.0)
**実装**: `--help` / `--version` を追加し、README.md / README.ja.md を整備。引数解析は `main.go` の `resolveDSN` / `parseSaveProfile`（手書きパーサ）。

---

## Phase 4: Histogram (4-5)
**PR**: #40
**実装**: Stats overlay (`d` キー) で数値列に Unicode ブロック文字のヒストグラム (▁▂▅█▇▃▁) を表示。等幅 binning（最大 20 bin）、`renderSparklineBars` を再利用。BIGINT UNSIGNED ラベルのオーバーフロー、混合型列（>50% パース失敗で抑制）、NaN/Inf 除外、10,000 行上限のガードを実装。`detectNumericColumn` は word-boundary マッチで INTERVAL/POINT 等の誤検出を回避。

---

## コード品質・パフォーマンス改善
**PR**: #39
**実装**: Codex 静的分析に基づく横断的改善。(A) バグ修正: stats 境界チェック、sparkline panic 除去、AI エラー情報露出制限。(B) 重複解消: DB 接続生成を `opener` パッケージに一本化、`containsReturning` を `dbutil.ContainsReturning` に共通化（~170行削減）。(C) パフォーマンス: ScanRows 10,000行上限、Stats 計算の非同期化。(D) 設計: config 警告を戻り値化。18ファイル、+299/-247行。

---

## Phase 4: Sparkline (4-4)
**PR**: #38
**実装**: Stats overlay でカーソル行の日付/タイムスタンプ列をスパークライン (▁▂▅█▇▃▁) として表示。日次/月次の bucketing、最大幅制限、`truncateTime`/`bucketKey` のフォールバック処理（panic 除去は PR #39）。

---

## Phase 4: Column Statistics Overlay (4-1/4-2/4-3)
**PR**: #36
**実装**: NORMALモードで `d` キーにより各カラムの NULL率・distinct数・min/max をオーバーレイ表示。`lastResult.Rows` からインメモリ計算（DBクエリ不要）。j/k ナビゲーション、スクロール対応。15テスト。

---

## テストカバレッジ拡充 (Issue #14)
**PR**: #35
**実装**: MySQL/PostgreSQL アダプタと UI（insert/sidebar/profile モード）のテストカバレッジ拡充。31テスト関数、+599行。DB アダプタは Type/QuoteIdentifier/Open エラーパスをカバー。UI テストは各モードのキーバインド・状態遷移・境界条件を網羅。レビュー指摘を受け、境界/履歴テストを `t.Run` サブテストにリファクタ。

---

## Phase 2: 差分ハイライト (2-4)
**PR**: #31
**実装**: 比較モードで行位置ベースの差分検出。ラベルに `rows:N`、ステータスバーに件数差サマリ表示。値不一致・片側のみの行/列をセル強調。sentinel は強調対象外。

---

## Phase 2: 複数接続同時保持 (2-1)
**PR**: #26
**実装**: `connManager` による複数DB接続の同時保持。プロファイル切替時に既存接続を再利用し、新規DSNのみ接続。`sync.RWMutex` でデータ競合防止。`MaskDSN` を `net/url.Parse` ベースに刷新（クエリパラメータのパスワードもマスク）。接続切替時の実行中クエリキャンセルと stale msg 無効化。`extractHost` も `url.Parse` ベースに統一。

---

## 多カラムテーブルの表示崩れ修正 (1-13)
**PR**: #24
**実装**: 水平カラムウィンドウイング。画面幅を超える列数のテーブルで、表示可能な列のみを動的に選択して描画。h/l キーでカラムカーソル移動、colOffset ベースで可視範囲を自動調整。ANSI エスケープシーケンス注入対策として sanitize 関数を適用。

## 複数DB接続基盤の構築 (SQLite, MySQL, PostgreSQL)
**期間**: 初期開発フェーズ
**目的**: asql を特定のDB専用ではなく、様々な環境で使える「軽量ハブ」にすること。

### Phase 0: リファクタ
- [x] 0-1. `DBAdapter` に `Type() string` を追加
- [x] 0-2. `internal/db/dbutil/` 共通ユーティリティ作成
- [x] 0-3. SQLite adapter を dbutil 利用にリファクタ
- [x] 0-4. AI プロンプトに DB 種別注入
- [x] 0-5. TUI 初期テキストを DB 種別で分岐
- [x] 0-6. Phase 0 検証

### Phase 1: MySQL 対応
- [x] 1-1. 依存追加
- [x] 1-2. MySQL adapter 実装
- [x] 1-3. main.go に DSN 自動判定追加
- [x] 1-4. ステータスバーに DB 種別表示
- [x] 1-5. ドキュメント更新
- [x] 1-6. Phase 1 検証

### Phase 2: PostgreSQL 対応
- [x] 2-1. 依存追加
- [x] 2-2. PostgreSQL adapter 実装
- [x] 2-3. main.go の PostgreSQL 分岐有効化
- [x] 2-4. ドキュメント更新
- [x] 2-5. Phase 2 検証

---

## Core Observation UX (Phase 1 初期)
**目的**: Data Observation CLI としての基本的な見やすさと操作性の確保。

- [x] 1-1. 列幅自動調整 (データの長さに合わせる。無駄な余白を排除)
- [x] 1-8. エクスポート機能 (CSV/JSON/Markdown クリップボード・ファイル保存)

---

## Phase 0: Infrastructure
**目的**: 品質ゲートとコードベースの健全性を確保し、以降の開発速度を上げる。

- [x] 0-1. CI: GitHub Actions にテスト自動実行 (`go test ./...` + `go vet ./...`)
- [x] 0-2. refactor: model.go のモード別分割 (normal/insert/sidebar/ai/export に分離)
- [x] 0-3. security: DSN セキュリティ (環境変数 `ASQL_DSN` / `DATABASE_URL` 対応、パスワードマスキング)

---

## Phase 1 P0: Core Observation UX
**目的**: データへの気づきを増やす基本的な見やすさと操作性。

- [x] 1-1. NULL / 空文字 / 0 の視覚的な区別
- [x] 1-2. 型情報表示 (ヘッダに `name text` 形式)
- [x] 1-3. ソート (h/l でカラム選択、s でトグル ASC/DESC/None)
- [x] 1-4. ページング位置表示 (`col:name 1/100` 形式)
- [x] 1-5. クエリ履歴 (セッション内、Ctrl+P/Ctrl+N ナビゲーション)

---

## Phase 1 P1: Core Observation UX (Should Have)
**目的**: データ観察の利便性をさらに向上。

- [x] 1-6. Detail View Mode (行詳細表示)
  > Enter でオーバーレイ表示。j/k でフィールド移動、n/N で行遷移、q/Esc/Enter で閉じる。sanitize() でANSIエスケープ対策済み。
- [x] 1-12. PgUp/PgDn キーによるテーブル高速スクロール
- [x] 型名短縮表示 (`ShortenTypeName`: INTEGER→int, TIMESTAMPTZ→tstz 等) + dim スタイル適用
- [x] ソート時の行表示バグ修正 (Detail View で `table.Rows()` を参照するよう変更)
- [x] 1-7. 保存クエリ (スニペット機能)
  > `~/.config/asql/snippets.yaml` に名前付きクエリを永続化。NORMAL モードで `S` でブラウズ、`Ctrl+S` で保存（INSERT モードからも可）。モーダル内で Enter:ロード、d:削除、a:追加。`internal/snippet/` パッケージで永続化層を分離。
- [x] 1-10. クエリ履歴のインクリメンタル検索
  > Ctrl+R でモーダル検索。インクリメンタルフィルタ、C-p/C-n/C-r でナビゲーション。
- [x] 1-11. TUIエディタ操作の洗練
  > Ctrl+L でエディタクリア。
- [x] 1-9. テーブル名・カラム名の入力補完
  > `DBAdapter.Columns()` 追加（SQLite/MySQL/PostgreSQL）。SQL 文脈判定で FROM→テーブル / SELECT→カラムを切替。`tablename.` ドットプレフィックス対応。候補1つで即確定、複数でスクロール付きポップアップ表示。
- [x] 1-8. 接続プロファイル管理の永続化
  > `~/.config/asql/profiles.yaml` に接続プロファイルを永続化（0600パーミッション）。CLI で `--save-profile <name>` で保存、`@name` で接続。引数なし時はプロファイル選択UI表示。TUI 内で `P` キーでプロファイル一覧モーダル（a:追加、d:削除、Enter:DSN表示）。`internal/profile/` パッケージで永続化層を分離。`maskDSN` を `MaskDSN` としてエクスポート。
