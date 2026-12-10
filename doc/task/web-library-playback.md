# Milestone 1｜瀏覽器搜尋與播放本機音樂進度

- 規格見 [Milestone 1](../milestone/web-library-playback.md)，2026-12-10 經使用者核准實作。
- 實作前基線為 `0ca62f8d3c234558075827e48ce7a657cb263e23`。當時工作樹只有待提交的 milestone 規格，規劃檢查已通過。
- 本段變更範圍為 `main.go`、`library.go`、`library.html`、`library_test.go`、`go.mod`、`go.sum`、`README.md`，以及本 milestone 的規格與進度文件。

## Phase 01｜Web 曲庫實作（2026-12-10）

Status: Complete

- 新增 `-music` 與 `-listen`，遞迴掃描 MP3，讀取歌名、歌手及內嵌封面。曲庫頁支援部分文字搜尋和原生播放器。未傳入參數時進入原有的終端機介面。
- 音檔及封面由曲庫的歌曲編號取得，開檔限定於指定的音樂目錄。預設監聽 `127.0.0.1:8080`，跨裝置使用時可指定區域網路位址。
- Verification: `go test -v -run '^TestLibrarySearchAndMedia$' ./...` PASS。涵蓋曲庫掃描、缺少標籤時的顯示、歌名及歌手搜尋、封面、音檔範圍請求與未列入曲庫的檔案。
- Verification: `go test ./...` PASS（Windows、Go 1.27.5）。
- Verification: `go vet ./...` PASS。
- 使用 `go run . -music <不存在的路徑>`，確認退出碼為 1 並顯示 `open music directory` 錯誤。
- Harness 回顧辨識到上述實作與驗證紀錄。核准涵蓋規格內容，實作檔案的逐一核准清單仍標為 `UNVERIFIED`。

## 瀏覽器操作紀錄

使用 FFmpeg 產生兩首各 25 秒的驗收音檔。根目錄的 `first.mp3` 含歌名 `Morning Tide`、歌手 `Echo Band` 及內嵌 PNG 封面，`sub/untitled.mp3` 無標籤及封面。以 `go run . -music <驗收資料夾> -listen 192.168.1.102:18080` 啟動 Windows 本機服務。

| 操作 | Edge 158 桌面 | Edge 158 手機模擬（Pixel 7） |
| --- | --- | --- |
| 開啟同一個網址，免登入看到兩首歌、有標籤的歌名和歌手、內嵌封面及缺少標籤時的替代文字 | 通過 | 通過 |
| 分別輸入 `tIdE` 和 `eChO` 搜尋，結果只有 `Morning Tide` | 通過 | 通過 |
| 點選歌曲，確認播放器進度開始前進。用播放器控制項暫停後再繼續，確認進度從原位置前進 | 通過 | 通過 |
| 播放 `untitled`，確認播放進度開始前進 | 通過 | 通過 |

## 播放狀態回饋（2026-12-10）

- 依驗收回饋，在正在播放的歌曲列顯示高亮與「播放中」，並將該列的播放按鈕切換成暫停。歌曲列與底部播放器的控制項共用播放狀態。
- 本段基線為 `2f8e109d7c822a3ed5c341595025d19a5e91f809`，開始前工作樹乾淨。變更範圍為 `library.html` 及本進度紀錄。
- Verification: `go test ./...` PASS。
- Verification: `go vet ./...` PASS。
- 在同一測試網址用 Edge 158 桌面及 Pixel 7 模擬重新操作。兩種模式均確認播放中只標記一首歌、歌曲列可暫停和繼續、底部播放器操作同步、換歌時標記移至新歌曲，以及播放結束時清除標記。用同一組測試音檔重新檢查搜尋、封面和播放，均通過。

## 全螢幕播放器（2026-12-10）

- 依核准的補充規格，在播放控制區加入「全螢幕」和「返回歌曲清單」。兩個畫面使用同一個播放器，全螢幕介面顯示目前歌曲及可用的內嵌封面。
- 規劃基線為 `0f7ac2ba52a95b39dc0fdaf3920ba91ff595b0fd`。實作前，工作樹只有已核准的補充規格。這次變更限於 `library.html`、`doc/milestone/web-library-playback.md` 和此進度紀錄。
- Verification: `go test ./...` PASS。
- Verification: `go vet ./...` PASS。
- 在原本的本機測試網址使用 Edge 158 桌面驗證原生全螢幕，並分別模擬 Pixel 7 缺少全螢幕 API 與桌面瀏覽器拒絕全螢幕請求，確認兩種情況都會顯示網頁內滿版播放器。
- 從 `Echo` 搜尋結果播放 `Morning Tide`，進入全螢幕後暫停，再返回清單。另從暫停中進入後繼續播放，再返回清單。三種模式均維持同一首歌、播放狀態和進度，並保留搜尋結果。重新檢查曲庫搜尋、封面及歌曲列播放狀態，均通過。

## 待驗收

- 實體手機在同一個區域網路連線、播放及實際聽到聲音的結果尚待確認。瀏覽器自動化驗證了音訊開始解碼和播放進度。
- 實體手機的全螢幕切換及返回清單仍待驗收。
- 取得使用者驗收後再提交 PR。
