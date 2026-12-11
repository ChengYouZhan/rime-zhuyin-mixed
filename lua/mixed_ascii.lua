-- 英文模式（按 Shift 切到「西文」後）的打字提示。
--
-- 英文模式下輸入法本來會把按鍵直接交給程式；開了提示後（mixed_english/ascii_suggest），
-- mixed_keys.lua 會把字母收進組字區，這個 translator 依輸入給候選：
--   第 1 個：原本打的字（空白鍵、標點、Enter 都是送出它）
--   之後：補完建議，依 english_rank.txt 的常用程度排序，
--         常用字表沒有的再從 english_words.txt 依字母順序補
-- 第一個建議的註解是〔Tab〕，按 Tab 換成它。打的字首字母大寫，建議也跟著大寫。
--
-- 英文模式下整串輸入是一個 raw 段落（ascii_segmentor），所以直接看輸入字串。

local MAX_SUGGEST = 4
local SCAN_LIMIT = 4000 -- 一次最多掃幾個同字首的字

local WORDS, RANK = nil, nil -- 依字母排序的小寫字、字 → 常用排名

local function user_or_shared(name)
  local sep = package.config:sub(1, 1)
  local p = rime_api.get_user_data_dir() .. sep .. name
  local f = io.open(p, "r")
  if f then f:close(); return p end
  return rime_api.get_shared_data_dir() .. sep .. name
end

local function load(config)
  if WORDS then return end
  WORDS, RANK = {}, {}
  local seen = {}
  local function add(w)
    w = w:lower()
    if not seen[w] then
      seen[w] = true
      WORDS[#WORDS + 1] = w
    end
  end
  local rank_name = config:get_string("mixed_english/rank_list") or "english_rank.txt"
  local f = io.open(user_or_shared(rank_name), "r")
  if f then
    local n = 0
    for line in f:lines() do
      local w = line:match("^(%a+)%s*$")
      if w then
        n = n + 1
        w = w:lower()
        if not RANK[w] then RANK[w] = n end
        add(w)
      end
    end
    f:close()
  end
  local word_name = config:get_string("mixed_english/word_list") or "english_words.txt"
  f = io.open(user_or_shared(word_name), "r")
  if f then
    for line in f:lines() do
      local w = line:match("^!?(%a+)%s*$")
      if w and #w >= 2 then add(w) end
    end
    f:close()
  end
  table.sort(WORDS)
end

-- 第一個 >= prefix 的位置
local function lower_bound(prefix)
  local lo, hi = 1, #WORDS + 1
  while lo < hi do
    local mid = (lo + hi) // 2
    if WORDS[mid] < prefix then lo = mid + 1 else hi = mid end
  end
  return lo
end

-- 字首相同、比字首長的字，最常用的前 n 個
local function suggest(prefix, n)
  local found = {}
  local i = lower_bound(prefix)
  local scanned = 0
  while i <= #WORDS and scanned < SCAN_LIMIT do
    local w = WORDS[i]
    if w:sub(1, #prefix) ~= prefix then break end
    if #w > #prefix then
      found[#found + 1] = { w = w, r = RANK[w] or (1000000 + i) }
    end
    i, scanned = i + 1, scanned + 1
  end
  table.sort(found, function(a, b) return a.r < b.r end)
  local out = {}
  for k = 1, math.min(n, #found) do out[k] = found[k].w end
  return out
end

-- 依打的字調整大小寫：Hel → Hello，HEL → HELLO
local function match_case(typed, word)
  if #typed >= 2 and typed:upper() == typed and typed:lower() ~= typed then
    return word:upper()
  end
  if typed:sub(1, 1):match("%u") then
    return word:sub(1, 1):upper() .. word:sub(2)
  end
  return word
end

local M = {}

function M.init(env)
  env.enabled = env.engine.schema.config:get_bool("mixed_english/ascii_suggest") ~= false
  if env.enabled then load(env.engine.schema.config) end
end

function M.func(input, seg, env)
  if not env.enabled or not env.engine.context:get_option("ascii_mode") then return end
  -- 從中文切過來的組字可能含注音按鍵（數字、, . ; /），照樣當作打的字
  if not input:match("^[%w%p]+$") then return end
  local typed = Candidate("ascii", seg.start, seg._end, input, "")
  typed.preedit = input
  yield(typed)
  if not input:match("^%a+$") then return end
  for k, w in ipairs(suggest(input:lower(), MAX_SUGGEST)) do
    local c = Candidate("completion", seg.start, seg._end, match_case(input, w), k == 1 and "〔Tab〕" or "")
    c.preedit = input
    yield(c)
  end
end

return M
