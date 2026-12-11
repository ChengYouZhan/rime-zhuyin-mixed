# 注音·中英混打（rime-zhuyin-mixed）

給 [小狼毫（Weasel）](https://github.com/rime/weasel) 用的 Rime 注音方案：打中文時不用切換就能夾英文，並附一個螢幕符號鍵盤。

**介紹頁與線上體驗：** <https://chengyouzhan.github.io/rime-zhuyin-mixed/>（按鍵對照、英文補完可以直接在網頁上試）

以小狼毫內建的「注音·臺灣正體」為基礎，是獨立的方案，不會改動原本的注音方案，兩者可以並存，也共用同一份使用者詞庫。

## 示範

**中英混打**：`pixpin` 自動排英文第一，空白送出；句尾 ㄇㄚ 打出「嗎」；`Ctrl+.`、`Ctrl+/` 打全形標點

![中英混打](docs/mixed.gif)

**英文連打與補完**：送出英文後標點都是半形；`prog` 按 Tab 補成 `program`

![英文連打與補完](docs/english.gif)

**英文模式打字提示**：按 Shift 切到英文，打字時提示補完，↑↓ 選擇、Tab 接受

![英文模式打字提示](docs/ascii.gif)

**符號鍵盤**：按 `` ` `` 在游標上方叫出，按對應的鍵輸入；再按 `` ` `` 切換分類

![符號鍵盤](docs/symkbd.gif)

## 功能

- **自動判斷英文**：打 `pixpin`、`figma` 這種注音拼不出合理中文的字，英文直接排第一；按空白鍵就送出英文並補一個空格。
- **英文連打**：送出英文後繼續打英文，`, . ; : ! ? " ( )` 都是半形，打一整句英文不用切換。按 Enter、Esc 或送出中文就結束。
- **補完提示**：打 `prog` 會提示 `program〔Tab〕`，按 Tab 接受。
- **英文模式打字提示**：按 Shift 切到英文後，打字也會提示補完，Tab 接受、↑↓ 選擇。
- **句尾「嗎」**：`你好 ㄇㄚ`＋空白會打出「你好嗎」而不是「你好媽」；爸媽、媽媽等詞照舊。
- **全形標點**：大千式注音的 `, . / ; '` 是注音符號，所以改用 `Ctrl+,` 等組合鍵打 `，。？：「」`。
- **符號鍵盤**：按 `` ` `` 在游標上方叫出符號鍵盤，按鍵盤上對應的鍵或用滑鼠點都能輸入，再按 `` ` `` 切換「一般／數學／特殊」。
- **會學習**：選過英文的字下次英文排第一；英文排第一時你改選中文，之後就不再搶第一。

## 安裝

需要先安裝 [小狼毫](https://github.com/rime/weasel/releases)（0.17 以上測試過）。

1. 到 [Releases](../../releases) 下載 `bopomofo-mixed-english-setup.exe`，雙擊執行。
   Windows 跳出「Windows 已保護您的電腦」時，按「其他資訊 → 仍要執行」（安裝檔沒有數位簽章）。
2. 安裝完成後按 `` Ctrl+` `` 或 `F4`，選「注音·中英混打」。

安裝程式會：

- 把方案、詞表、Lua 腳本、符號鍵盤複製到 `%APPDATA%\Rime`
- 把方案加進 `default.custom.yaml` 的方案清單
- 設定符號鍵盤在登入時自動啟動
- 重新部署小狼毫（必要時重新啟動小狼毫服務，打字會停頓幾秒）

也可以下載原始碼，在資料夾裡執行 `install.bat`（需要先建置 `symkbd.exe`，見下方）。

## 按鍵

| 按鍵 | 作用 |
|---|---|
| 空白（英文排第一時） | 送出英文並補空格，進入英文連打 |
| Tab | 接受補完 |
| 單按左／右 Shift | 切換中／英；打中文到一半時，已打的按鍵變成英文留在組字區（有底線），可以接著打英文 |
| Enter（組字中） | 只送出組字，不會連帶把訊息送出（中、英文模式都一樣） |
| Shift+Enter、Ctrl+Enter | 已打的按鍵以英文原樣送出 |
| 以大寫字母開頭 | 整串直接當英文 |
| `Ctrl+,` `Ctrl+.` `Ctrl+/` `Ctrl+;` `Ctrl+'` | ，。？：「」 |
| `Shift+,` `Shift+.` `Shift+/` `Shift+;` `Shift+'` | `< > ? : "`（半形） |
| `` ` `` | 符號鍵盤；再按切換分類，Esc 關閉 |

## 自訂

設定寫在 `%APPDATA%\Rime\bopomofo_mixed.custom.yaml`，改完在小狼毫圖示按右鍵「重新部署」。例如關閉英文模式的打字提示：

```yaml
patch:
  mixed_english/ascii_suggest: false
```

- **符號鍵盤的符號**：編輯 `%APPDATA%\Rime\symkbd.txt`，每個分類是 `[名稱]` 加 4 行，符號用空白隔開，對應鍵盤的 4 排按鍵。
- **學習紀錄**：`%APPDATA%\Rime\mixed_english_learned.txt`，一行一個字，可以手動編輯；行首 `-` 表示這個輸入不要英文排第一。

## 建置

需要 [Go](https://go.dev/) 1.24 以上。

```powershell
# 符號鍵盤
cd symkbd
go build -ldflags "-s -w -H windowsgui" -o symkbd.exe .

# 單檔安裝程式（輸出到上一層資料夾）
..\installer\build.ps1
```

`tools/gifrec` 會重新錄製 `docs/` 裡的示範 GIF（會在畫面上開示範視窗並模擬按鍵，錄影時不要操作電腦）：

```powershell
cd tools\gifrec
go run . -out ..\..\docs            # 全部錄
go run . -out ..\..\docs -only mixed  # 只錄一段
```

符號鍵盤那段需要先以 `symkbd.exe --accept-injected` 執行符號鍵盤（它平常會忽略模擬按鍵），錄完再改回一般方式執行。

`docs/index.html` 是介紹頁（GitHub Pages 從 `main` 分支的 `/docs` 發布）；英文補完體驗用的 `docs/words.js` 由 `python tools/gen_web_words.py` 產生。

`tools/test_rime.py` 用小狼毫的 `rime.dll` 跑按鍵測試：

```powershell
python -X utf8 tools/test_rime.py "C:/Program Files/Rime/weasel-0.17.4" <暫存資料夾>
```

## 檔案

| 路徑 | 內容 |
|---|---|
| `bopomofo_mixed.schema.yaml` | 方案設定 |
| `lua/` | 英文判斷、按鍵處理、英文模式提示、「嗎」修正、符號表 |
| `english_words.txt` | 英文詞表 |
| `english_rank.txt` | 英文常用字排名（`tools/gen_rank.py` 產生） |
| `symkbd/` | 螢幕符號鍵盤（Go，只用標準函式庫） |
| `installer/` | 單檔安裝程式 |
| `install.ps1`、`install.bat` | 安裝腳本 |

## 授權

程式碼以 [MIT](LICENSE) 授權。

`english_rank.txt` 由 [hermitdave/FrequencyWords](https://github.com/hermitdave/FrequencyWords)（OpenSubtitles 2018）的英文詞頻產生，以 [CC BY-SA 4.0](https://creativecommons.org/licenses/by-sa/4.0/) 授權。

方案以 Rime 的「注音·臺灣正體」（佛振）為基礎，執行時引用小狼毫內建的檔案，本倉庫不包含其內容。
