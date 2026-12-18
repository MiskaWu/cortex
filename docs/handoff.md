# Codex 開工單 · Cortex v0.1

**交接基準**　`e90254c` 是改名後的 CLI 原型。其後的交接提交提供規格、測試與角色設定。以包含本文件的最新版為實作起點。

## 貼給主 Agent 的第一則訊息

> 接手 Cortex v0.1。讀 AGENTS.md、docs/handoff.md 與 docs/v0.1.md，先核對當前分支和週額度。從 T0 開始在功能分支完成實作，依相依順序和額度啟用列明的角色。取得每階段可重現的測試結果後往下做，不必等我逐張派工。只接合成測試庫，保留現有 CLI。做到可以在兩個獨立本機程序之間找回研究，提供 Windows 和 Apple Silicon 啟動說明與實測紀錄。遠端平台測試、正式資料庫、發布及帳號授權另列。交付時附改動、實作 commit、測試結果、剩餘風險與下一個能直接執行的步驟。

## 分工與順序

| 工單 | 負責者與建議模型 | 開工條件及獨占檔案 | 驗收重點 |
|---|---|---|---|
| T0 | 主線 GPT-6.3 Astra / high | 先跑原型測試。主線獨占 main.go、go.mod、go.sum、internal/contract、最外層 CLI、文件與打包 | 測試維持綠燈，定義 Search、Read、Submit、Receipt 的輸入、錯誤與 fake，確認可並行後建一個基準 commit |
| R1 | cortex_reader · GPT-6.2 Sol / medium | T0 後，internal/research | K 編號、中文、查證日、失效、壞資料明顯可見 |
| W1 | cortex_writer · GPT-6.3 Astra / high | T0 後，internal/inbox | 重送不重複、不同稿不覆寫、斷電可恢復、重啟可驗證 |
| M1 | cortex_mcp · GPT-6.2 Sol / high | R1、W1 其中一張完成後，internal/mcp | 本機 stdio 協定與四工具，無任意檔案存取 |
| T1 | 主線 GPT-6.3 Astra / high | R1、W1、M1 整合後 | 兩程序回讀、跨平台建置、範例設定與演練。完成 docs/acceptance.md 適用項 |
| A1 | cortex_audit · GPT-6.3 Astra / xhigh | T1 候選版本，唯讀且另開上下文 | 不依賴開發者自評，對高風險路徑做一次驗收。主線修正後只複驗失敗項 |

角色檔放在 `.codex/agents/`。模型名稱依本次可選清單填寫，執行端缺少指定模型時，保留角色職責和驗收，記錄實際使用的型號與等級。沒有自訂角色功能時主線照表串行，不需安裝新的 Agent 框架。

### 調度原則

- 每週剩餘額度到 50% 或更低時停止新派工，保存現況。讀不到額度時標記未知，先做本地單線工作，待確認餘額再開多工。避免重複高階審查。
- R1 與 W1 可並行。主線先指定每個角色的寫入範圍，介面異動交回主線。若共用工作區，不使用 git add -A，不切換其他人的分支。若採 worktree，各自從 T0 的同一提交分支，主線整合。
- 每張工單交回修改路徑、測試指令與結果、一個未涵蓋的情境。任一資料遺失、越界、衝突覆蓋或錯誤回報成功都阻止該版本發布。
- 小型修正由原負責人處理。遇到非預期資料格式先用合成測試重現。無法連上遠端時仍要完成全部離線驗收。

## 交付分界

本次交接尚未啟動以下工作。v0.1 先交可安裝的本地版本，下一階段才測 ChatGPT / Claude 的一般聊天、Work / Cowork，分別標示已驗證、需授權、不可用。只測到本地傳輸時不可聲稱跨平台免提醒已完成。

參考文件：[AGENTS.md](https://developers.openai.com/codex/guides/agents-md/) · [自訂角色與思考等級](https://developers.openai.com/codex/subagents/) · [MCP 設定](https://developers.openai.com/codex/mcp/) · [MCP SDK](https://modelcontextprotocol.io/docs/sdk)
