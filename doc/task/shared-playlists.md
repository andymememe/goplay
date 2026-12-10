# Milestone 2｜跨裝置共用播放清單進度

- 使用者於 2026-12-10 核准 [實作計畫](../milestone/shared-playlists.md)。
- 實作基線為 `f48cbfff7eb84d1cc77671de70c434e13f6607f5`。工作樹原有 `status.md` 的 Milestone 1 更新，以及待提交的本 milestone 計畫。`status.md` 原樣保留。
- 核准路徑為 `library.go`、`library.html`、`library_test.go`、`playlists.go`、`playlists_test.go`、`README.md`、`doc/milestone/shared-playlists.md`、`doc/task/shared-playlists.md`。

## Phase 01｜共用播放清單實作及本機檢查（2026-12-10）

Status: Complete

- 提供清單建立、重新命名、刪除、歌曲加入及移除。清單依加入順序接播並在最後一首停止，曲庫維持單曲播放。刪除清單前會確認。
- 清單保存在曲庫的 `.goplay-playlists.json`。服務依曲庫相對路徑對應歌曲，完整寫入後才發布更新。音檔暫時移走並重新掃描後，清單保留仍可移除的項目，接播時跳過該項目。
- Verification: `go test -v -run '^(TestSharedPlaylists|TestPlaylistStorageFailure)$' ./...` PASS。涵蓋操作、重啟後的曲目對應、外部曲目與跨來源寫入拒絕、儲存失敗及損毀資料保留。
- Verification: `go test ./...` PASS（Windows、Go 1.27.5），`go test -race ./...` PASS，`go vet ./...` PASS。

### 瀏覽器操作

用 FFmpeg 產生每首 2.5 秒的驗收 MP3，在 Windows 以 `goplay.exe -music <驗收資料夾> -listen 192.168.1.102:<測試連接埠>` 啟動服務。使用 Playwright 驅動 Edge 158.0.4370.61，桌面與 Pixel 7 模擬各使用獨立瀏覽器環境，每次啟動都從兩個環境使用同一網址。

| 實際操作 | 結果 |
| --- | --- |
| 桌面建立清單，先搜尋並加入 `b-first`，再從曲庫加入 `c-second`。Pixel 7 模擬開啟同一清單 | 兩首歌的順序一致，手機版面沒有水平溢出。 |
| 用 Pixel 7 模擬播放第一首並展開滿版播放器，讓兩首歌自然播完，再返回清單 | 第一首接播第二首，滿版切換期間維持播放，第二首結束後停止。 |
| 在 Pixel 7 模擬改名並移除第二首，桌面重新開啟，再加入排序較早的 `a-new` 並重啟服務 | 桌面看到手機端的修改。掃描編號改變後，清單仍指向原本的 `b-first`。 |
| 加入 `c-second` 和 `d-third`，暫時移走第二首音檔並重啟 | 第二首標示為無法播放。從第一首自動接到第三首，且仍可移除第二首。 |
| 先取消再確認刪除，兩個環境重新開啟曲庫，在桌面單獨播放 `b-first` | 取消時保留清單。確認後兩端皆看不到清單，原音檔仍可播放，單曲播完後停止。 |

## Milestone 驗收（2026-12-10）

- 使用者確認「驗收成功」。實體手機的機型、瀏覽器及逐項結果未另行記錄。
