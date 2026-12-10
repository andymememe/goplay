# Milestone 4｜網頁音樂播放器介面改版進度

- 使用者於 2026-12-10 核准[實作計畫](../milestone/web-player-redesign.md)。
- 實作基線為 `7fc8764451a7cb48136da3d85c8243190d42d1b9`。工作樹原有的 `status.md` 差異在實作前後的雜湊皆為 `22bdaa5c41b335217de1188573c6de5abe4c65a2`。

## Phase 01｜介面改版及本機檢查（2026-12-10）

Status: Complete

- 曲庫、搜尋及共用清單採用深靛底和淡紫主色。桌面使用左側導覽，手機使用頂部導覽。歌曲列使用固定尺寸的封面和圖示，保留歌名、歌手及必要的操作文字。
- 底部播放器沿用瀏覽器原生音訊控制。在同一頁瀏覽或修改清單時繼續播放，並支援滿版封面及待播管理。
- Verification: `gofmt -w playlists_test.go` PASS。Verification: `go test ./...` PASS（8 個測試，Windows、Go 1.27.5）。清單測試可驗證含圖示的連結仍指向正確清單並保有名稱。
- Verification: `node smoke.cjs` PASS（Edge 158.0.4370.61）。使用 FFmpeg 合成的暫存曲庫，包括 A–E、A 的內嵌封面、無封面歌曲與不含空白的長曲名。
- Verification: `git diff --check` PASS。以 sRGB 相對亮度計算五組文字與背景配色，對比為 7.78:1 至 13.86:1。
- Verification: `validate_harness.py --stage retrospective` PASS。以暫存 Git checkout 核對本次五個檔案、核准計畫與完成證據。原有的 `status.md` 差異另以雜湊核對。

### 本機瀏覽器結果

| 操作 | 結果 |
| --- | --- |
| 在 320、375、768、1024、1440 CSS px 檢查長曲名、最後一列及鍵盤焦點。 | 曲庫區未水平溢出。底部播放器未遮擋最後一列的焦點。歌曲選單與導覽圖示的實測觸控區至少 44 × 44 CSS px。 |
| 以鍵盤搜尋、點播、開關歌曲選單與待播、展開滿版後按 Escape。 | 焦點可見，搜尋後焦點到達結果標題，退出滿版後回到展開按鈕。瀏覽器可以透過可存取名稱辨識控制。開啟減少動態效果後，導覽過場時間為 0 秒。 |
| 在底部音訊控制暫停、點擊進度列跳到 6 秒後再播放。在播放中搜尋、切換清單並使用上一頁與下一頁。 | 暫停、進度跳轉與恢復播放成功。切頁沿用同一音訊元件與來源，播放進度繼續，暫停進度也可保留。 |
| 在 Pixel 7 模擬用觸控點播、展開與收合播放器。 | 內嵌封面載入，收合回原清單。手機模擬從 A 接播 B 時，桌面播放來源未改變。 |
| 在清單播放 A，加入 C、D、E，將 D 上移並移除 E。 | 實際順序為 A → D → C → B，播完停止。共用清單仍是 A、B。另驗證下一首、缺曲提示及跳過、單曲播完停止。 |
| 建立、加歌、移除、改名、取消刪除及確認刪除，在第二個瀏覽器環境重載驗證。 | 更新後兩個環境看到同一份清單。暫存曲庫寫入失敗時顯示錯誤，保留原清單和播放器。確認刪除後舊網址顯示找不到清單。 |

腳本與桌面、手機清單、手機滿版截圖保存在本機 `%TEMP%/goplay-redesign-feece1c73a75443aa422ab13b55055ce`，其中 `smoke.cjs` 使用前一 milestone 的 `playwright-core`。

### 歌曲列圖示對齊

- 修正行內 SVG 的基線空間，使歌曲列播放及暫停圖示和按鈕垂直置中。
- Verification: `node smoke-alignment.cjs` PASS。修正前實測桌面暫停圖示高出按鈕中心 3 CSS px。修正後桌面播放、暫停及 Pixel 7 暫停圖示的中心偏差均在 0.5 CSS px 以內，原有瀏覽器流程也通過。更新截圖檔名含 `-centered`。
- Verification: `go test ./...` PASS（8 個測試）。

## Phase 02｜長文字與播放中跑馬燈（2026-12-10）

Status: Complete

- 使用者核准[驗收回饋](../milestone/web-player-redesign.md#驗收回饋長文字與播放中跑馬燈)後，從 `e6075e1219265fe7dfcf1f2f883e0fc955c7ef93` 開始實作。`status.md` 的既有差異雜湊仍為 `22bdaa5c41b335217de1188573c6de5abe4c65a2`。
- 歌曲列、播放清單、待播與播放器的長文字使用單行省略。只有正在播放且超出欄寬的曲目文字捲動，完整名稱保留在頁面及可存取名稱中。
- Verification: `node smoke-marquee.cjs` PASS。Edge 桌面與 Pixel 7 模擬皆驗證靜態省略、實際捲動、操作圖示位置固定、暫停及續播、切歌、搜尋後的播放列、播畢與減少動態效果。另核對長清單名稱的省略與完整可存取名稱，既有播放、待播和清單流程皆通過。腳本及 `desktop-marquee.png`、`mobile-marquee.png` 位於上述暫存目錄。
- Verification: `go test ./...` PASS（8 個測試），`git diff --check` PASS。
- Verification: `validate_harness.py --stage retrospective` PASS，核對本次三個檔案、計畫與完成證據。

## Milestone 驗收

- 已完成本機操作及 Pixel 7 模擬。實體手機為 `UNVERIFIED`。嘗試啟動僅含合成曲目的 Wi-Fi 測試服務時，命令遭執行環境政策拒絕。
- 使用者於 2026-12-10 確認長曲名省略與播放中的跑馬燈符合預期，同意以 Pixel 7 瀏覽器模擬結果作為本次手機端驗收依據，並確認 Milestone 4 驗收通過、授權開啟 PR。
