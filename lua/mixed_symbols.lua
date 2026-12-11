-- 符號：按 ` 時
--   * 符號鍵盤（symkbd.exe）在執行 → 建立 symkbd.signal 讓它顯示／隱藏
--   * 沒在執行 → 退回候選窗版：列出目前分類的符號，註解是對應的按鍵，
--     按鍵直接送出、再按 ` 切換分類（按鍵處理在 mixed_keys.lua）
--
-- 符號表和符號鍵盤共用 Rime 使用者資料夾裡的 symkbd.txt：
-- 每個分類 [名稱] 開頭，下面 4 行依鍵盤列排列，符號以空白隔開。

local KEYS = "1234567890-=qwertyuiop[]\\asdfghjkl;'zxcvbnm,./"
local ROW_SIZES = { 12, 13, 11, 10 }

local FALLBACK = [[
[一般]
１ ２ ３ ４ ５ ６ ７ ８ ９ ０ － ＝
《 》 〈 〉 〝 〞 【 】 （ ） 〔 〕 ＼
※ ＊ ○ ● 「 」 『 』 ： ； 、
！ ？ … ⋯ — ｛ ｝ ， 。 ／
]]

local SETS = nil

local function user_path(name)
  return rime_api.get_user_data_dir() .. package.config:sub(1, 1) .. name
end

local function parse(text)
  local sets, cur = {}, nil
  for line in text:gmatch("[^\r\n]+") do
    line = line:gsub("^\239\187\191", ""):match("^%s*(.-)%s*$")
    local name = line:match("^%[(.+)%]$")
    if name then
      cur = { name = name, rows = {} }
      sets[#sets + 1] = cur
    elseif line ~= "" and not line:match("^#") and cur and #cur.rows < #ROW_SIZES then
      local row = {}
      for sym in line:gmatch("%S+") do row[#row + 1] = sym end
      cur.rows[#cur.rows + 1] = row
    end
  end
  for _, set in ipairs(sets) do -- 依 KEYS 順序攤平，缺的位置留空字串
    set.list = {}
    for r, n in ipairs(ROW_SIZES) do
      local row = set.rows[r] or {}
      for c = 1, n do set.list[#set.list + 1] = row[c] or "" end
    end
  end
  return sets
end

local function load()
  if SETS then return SETS end
  local f = io.open(user_path("symkbd.txt"), "r")
  local text = f and f:read("a")
  if f then f:close() end
  SETS = text and parse(text) or {}
  if #SETS == 0 then SETS = parse(FALLBACK) end
  return SETS
end

local M = {}

-- 符號鍵盤有在跑嗎？它獨占開著 symkbd.alive，所以這裡打不開
function M.keyboard_running()
  local f = io.open(user_path("symkbd.alive"), "a")
  if f then f:close(); return false end
  return true
end

-- 通知符號鍵盤切換顯示
function M.toggle_keyboard()
  local f = io.open(user_path("symkbd.signal"), "w")
  if not f then return false end
  f:write(tostring(os.time()))
  f:close()
  return true
end

function M.count()
  return #load()
end

-- 連按 n 次 ` 對應第幾個分類
function M.category(n)
  local sets = load()
  local i = (n - 1) % #sets + 1
  return sets[i], i
end

-- 在第 n 個分類下，按鍵 keycode 對應的符號
function M.lookup(n, keycode)
  if keycode < 0x20 or keycode > 0x7e then return nil end
  local i = KEYS:find(string.char(keycode), 1, true)
  if not i then return nil end
  local sym = M.category(n).list[i]
  return sym ~= "" and sym or nil
end

-- lua_translator（拿到的 seg 是唯讀的，所以直接看輸入字串；
-- 分類標籤放在第一個候選的註解裡）
function M.func(input, seg, env)
  if not input:match("^`+$") then return end
  local set, idx = M.category(#input)
  local tabs = {}
  for i, s in ipairs(load()) do
    tabs[#tabs + 1] = i == idx and ("［" .. s.name .. "］") or s.name
  end
  local first = true
  for i, sym in ipairs(set.list) do
    if sym ~= "" then
      local comment = KEYS:sub(i, i):upper()
      if first then comment = comment .. "　" .. table.concat(tabs, " ") .. "（` 切換）" end
      first = false
      yield(Candidate("symbol", seg.start, seg._end, sym, comment))
    end
  end
end

return M
