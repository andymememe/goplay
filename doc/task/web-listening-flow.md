# Milestone 3｜連續播放的網頁曲庫進度

- 使用者於 2026-12-10 核准[實作計畫](../milestone/web-listening-flow.md)，並授權開始實作。
- 實作基線為 `ec90a808e46575b444a7dd8bd3d22149df0363df`。開始時已有 `status.md` 的前兩個 milestone 更新及待提交的本 milestone 計畫。實作前後的 `status.md` 差異雜湊皆為 `ef30b87fb0b57bd50966995c4c0ed04ee6b02e50`。
- 核准的實作路徑為 `library.html`、`library.go`、`library_test.go`、`playlists.go`、`playlists_test.go`、`README.md` 及此進度紀錄。

## Phase 01｜聆聽流程實作及本機檢查（2026-12-10）

Status: Complete

- 曲庫、搜尋、清單總覽及清單內容共用同一個播放器。使用者可以一邊聽歌、一邊切頁或編輯清單。播放器支援滿版檢視、待播及下一首。
- 手動待播可調序和移除。播完手動待播後，依點播時的順序接續來源清單，無可播項目時停止。網頁重新整理後播放與待播狀態重置。
- Verification: `gofmt -w library.go library_test.go playlists.go playlists_test.go` PASS。Verification: `go test ./...` PASS，`go test -race ./...` PASS，`go vet ./...` PASS（Windows、Go 1.27.5）。
- Verification: `git diff --check` PASS。
- Verification: `validate_harness.py --stage retrospective` PASS。將實際變更的 8 個規劃及實作檔與基線比對，檢查在暫存 Git checkout 執行。工作樹原有的 `status.md` 差異以實作前後雜湊另行核對。
- Verification: `node smoke.cjs` PASS。以 Playwright 驅動 Edge 158.0.4370.61，使用桌面與 Pixel 7 模擬的獨立瀏覽器環境。腳本在工作站的 `%TEMP%/goplay-listening-6360a9ecc00b46c39d38895f20aff00e`，用 FFmpeg 產生帶歌曲標籤的 MP3，並啟動同目錄的 `goplay.exe`。A 有內嵌封面。測試用瀏覽器的音訊進度跳到每首尾段，讓歌曲自然結束以檢查接播。

### 本機瀏覽器結果

| 操作 | 結果 |
| --- | --- |
| 桌面以歌手搜尋，使用鍵盤點播 A，播放中建立清單並加入 A、B，再用上一頁與下一頁切換搜尋。暫停後再進入清單。 | 音訊元件與歌曲來源保持相同。播放中的進度持續，暫停進度保留，可從同一位置繼續。 |
| Pixel 7 模擬用同一清單網址播放 A，展開檢查內嵌封面，再收合返回清單。 | 封面成功載入，頁面無水平溢出。A 接播 B 時，桌面仍在原歌曲，兩邊各自播放。 |
| 桌面從清單點播 A，在搜尋結果加入 C、D、E，用鍵盤開啟待播，將 D 上移並移除 E。 | 待播顯示 D、C，來源清單的下一首為 B。實際順序為 A → D → C → B，播完停止。共用清單仍只有 A、B。 |
| 播放 A 時從清單移除 B，將 E 加入待播後暫時移走 E 檔案。 | 待播仍保有點播當下的 B。接播時畫面顯示 E 無法播放，接著播 B。 |
| 將暫存曲庫的清單檔路徑暫時換成資料夾，嘗試改名後復原路徑，再成功改名。 | 實際寫入失敗時，原清單和播放器保留並顯示錯誤。成功改名後，另一個瀏覽器環境重新載入看到新名稱及剩餘歌曲。 |
| 取消後再確認刪除，從兩個環境查看清單總覽或舊清單網址，再從曲庫單獨點播 A。 | 取消時保留清單。確認後總覽移除清單，舊網址顯示找不到清單。曲庫可繼續播放 A，單曲播完停止。另確認搜尋無結果的提示，以及手動切歌後保留待播並可用「下一首」切入。 |

## Milestone 驗收

- 使用者確認本機測試成功。區網測試站使用合成音檔與獨立暫存曲庫，電腦已確認清單網址回應 HTTP 200 且包含 A、B。
- 電腦改接 Wi‑Fi 後，已從電腦驗證 Wi‑Fi 位址上的測試站同樣回應 HTTP 200，且清單包含 A、B。實體手機仍無法連入，手機端的網路連通性與操作仍未驗證。
- 使用者於 2026-12-10 核准以本機實測與 Pixel 7 瀏覽器模擬作為本次驗收依據，並確認 milestone 驗收完成。
