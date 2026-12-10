# goplay 專案工作規則

## Go 專案指引

- `main.go` contains the entry point and file navigation. `ui.go` contains the terminal UI.
- Use the Go version requirement in `go.mod`. See `README.md` for the local run and test commands.
- Run `gofmt` on changed Go files and `go test ./...` from the repository root after Go changes.

## Milestone 分支與規劃

1. 每個 milestone 開始時，先建立工作分支，再撰寫實作計畫。
2. 將計畫存為 `doc/milestone/<milestone>.md`，寫明目標、範圍、實作步驟、驗證方式及驗收條件。
3. 提交規劃給使用者確認，取得核准後才開始實作。

## 開發進度

- 每完成一小段可檢查的工作，就更新 `doc/task/<milestone>.md`。進度文件的檔名須與 `doc/milestone/` 下的對應計畫完全相同。
- 記錄這一段完成的工作、已執行的驗證與結果、剩餘工作或阻礙。
- 每次更新進度後，將該段變更與進度紀錄一併 commit，再將 milestone 分支 push 到遠端。

## 測試與驗收

- 在本機使用 Go 工具鏈執行 `go test ./...`，並記錄結果。
- 在本機實際啟動 Web service，使用瀏覽器開啟網站，依 milestone 的驗收條件操作相關使用流程，確認畫面與操作結果符合預期。把實際執行的步驟與結果記錄在進度文件。
- 向使用者提供 Go 測試及網站操作證據，確認 milestone 驗收完成後，再提交 PR。

## PR 合併後

- 確認 PR 已合併後，清理本機 milestone 分支，以及仍存在的對應遠端分支。
- 更新 [status.md](status.md)，記錄 milestone 的完成與驗收狀態、PR 及專案目前進度。
