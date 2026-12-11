-- 注音·中英混打的按鍵處理（放在 processors 最前面）：
--   1. 英文／數字候選排第一時按空白鍵：直接送出並補一個空格，進入「英文連打」
--      （數字只在連打中才補空格，方便打「2024年」）
--   2. Tab：有補完候選（如 wat → water）時，把輸入換成補完的字
--   3. 英文連打中，輸入是空的或英文排第一時，, . ; : ! ? " ( ) 直接送出半形符號
--      （英文先送出）；Enter、Esc、送出中文或全形標點就結束連打
--   4. Ctrl+,  Ctrl+.  Ctrl+/  Ctrl+;  Ctrl+'：送出 ，。？：「」
--      （這幾個鍵在大千式注音是 ㄝㄡㄥㄤ 等注音符號，所以全形標點要靠修飾鍵）
--   5. `：符號鍵盤（symkbd.exe）在跑就叫它顯示／隱藏；沒在跑則用候選窗版
--      （候選窗版裡按 ` 切換分類，按對應的鍵直接送出符號）
--   6. 英文模式（Shift 切到西文）：開了 mixed_english/ascii_suggest 時，字母收進組字區
--      讓 mixed_ascii.lua 給補完提示；空白、標點先送出打的字再照常輸入，
--      Enter 只送出打的字（不送出訊息），Tab 換成第一個建議，↑↓ 選建議，Esc 送出打的字。
--      沒開提示就完全不處理。
--   7. 打中文到一半單按 Shift：已打的按鍵變成英文留在組字區並切到英文模式（見 shift_to_english）

local symbols = require("mixed_symbols")

local kAccepted, kNoop = 1, 2

local GRAVE, SPACE, QUOTE, TAB = 0x60, 0x20, 0x27, 0xff09
local RETURN, KP_ENTER, ESCAPE = 0xff0d, 0xff8d, 0xff1b
local CTRL_PUNCT = { [0x2c] = "，", [0x2e] = "。", [0x2f] = "？", [0x3b] = "：" }
local STREAK_PUNCT = { [","] = true, ["."] = true, [";"] = true, [":"] = true, ["!"] = true,
                       ["?"] = true, ['"'] = true, ["("] = true, [")"] = true }

local M = {}

function M.init(env)
  env.quote_open = false
  env.ascii_suggest = env.engine.schema.config:get_bool("mixed_english/ascii_suggest") ~= false
end

local function streak_on(ctx) return ctx:get_property("mixed_streak") == "1" end
local function set_streak(ctx, on) ctx:set_property("mixed_streak", on and "1" or "") end

local function is_english(cand)
  return cand and (cand.type == "english" or cand.type == "completion")
end

-- 目前候選頁裡的補完候選
local function find_completion(ctx)
  local seg = ctx.composition:back()
  if not seg or not seg.menu then return nil end
  local n = seg.menu:prepare(10)
  for i = 0, n - 1 do
    local c = seg.menu:get_candidate_at(i)
    if c and c.type == "completion" then return seg, c end
  end
  return nil
end

-- 先把正在組的字送出，再送出 text
local function commit_after(ctx, engine, text)
  if ctx:is_composing() then ctx:commit() end
  engine:commit_text(text)
end

local function symbol_mode(env, key, ctx, input)
  local code = key.keycode
  if key:ctrl() then return kNoop end
  if code == GRAVE and not key:shift() then
    ctx.input = string.rep("`", #input % symbols.count() + 1)
    return kAccepted
  end
  if code == SPACE or code == RETURN or code == KP_ENTER then
    local cand = ctx:get_selected_candidate()
    ctx:clear()
    if cand then env.engine:commit_text(cand.text) end
    return kAccepted
  end
  local sym = not key:shift() and symbols.lookup(#input, code)
  if sym then
    ctx:clear()
    env.engine:commit_text(sym)
    return kAccepted
  end
  -- 其他可列印字元一律吃掉，以免混進輸入；方向鍵、翻頁、Esc、Backspace 照常
  if code > SPACE and code <= 0x7e then return kAccepted end
  return kNoop
end

local BACKSPACE = 0xff08
-- 英文模式組字中，交給 navigator / selector / editor 處理、不先送出的鍵
local UP, DOWN = 0xff52, 0xff54
local ASCII_KEEP = {
  [BACKSPACE] = true,
  [0xffe1] = true, [0xffe2] = true,   -- Shift
  [0xffe3] = true, [0xffe4] = true,   -- Control
  [0xffe9] = true, [0xffea] = true,   -- Alt
  [0xffeb] = true, [0xffec] = true,   -- Super
}

local function ascii_mode(env, key, ctx)
  local code = key.keycode
  local composing = ctx:is_composing()
  local plain = not (key:ctrl() or key:alt() or key:super())
  local ch = (code >= 0x20 and code <= 0x7e) and string.char(code) or nil
  if not composing then
    if plain and ch and ch:match("%a") then
      ctx:push_input(ch)
      return kAccepted
    end
    return kNoop
  end
  if plain and ch and (ch:match("[%w'%-]")) then
    ctx:push_input(ch)
    return kAccepted
  end
  if plain and code == TAB then
    local _, cand = find_completion(ctx)
    if cand then
      ctx.input = cand.text
      return kAccepted
    end
  end
  -- 英文模式下 navigator 不處理方向鍵，自己移動反白
  if plain and (code == UP or code == DOWN) then
    local seg = ctx.composition:back()
    if seg and seg.menu then
      local n = seg.menu:prepare(10)
      local i = seg.selected_index + (code == DOWN and 1 or -1)
      if i >= 0 and i < n then
        if ctx.highlight then ctx:highlight(i) else seg.selected_index = i end
      end
    end
    return kAccepted
  end
  if ASCII_KEEP[code] then return kNoop end
  -- Enter 只送出打的字，不把 Enter 交給程式（和中文模式一樣，避免聊天軟體直接送出訊息）
  if code == RETURN or code == KP_ENTER then
    ctx:commit()
    return kAccepted
  end
  -- 其他鍵（空白、標點、Enter、方向鍵、組合鍵…）：先送出目前選的字，按鍵照常交給程式
  ctx:commit()
  if code == ESCAPE then return kAccepted end
  return kNoop
end

local SHIFT_L, SHIFT_R = 0xffe1, 0xffe2

-- 打中文到一半單按 Shift：已打的按鍵變成英文、留在組字區（有底線）並切到英文模式，
-- 可以接著打英文，Enter 才送出。沒開英文模式提示時照 schema 的 commit_code 直接送出。
local function shift_to_english(env, key, ctx)
  local code = key.keycode
  if code ~= SHIFT_L and code ~= SHIFT_R then
    if not key:release() then env.shift_alone = false end
    return nil
  end
  local eligible = env.ascii_suggest and ctx:is_composing()
    and not ctx:get_option("ascii_mode") and not ctx.input:match("^`+$")
  if not key:release() then
    env.shift_alone = eligible
    return kNoop
  end
  local alone = env.shift_alone
  env.shift_alone = false
  if not (alone and eligible) then return kNoop end
  local raw = ctx.input
  ctx:set_option("ascii_mode", true)
  ctx.input = raw
  set_streak(ctx, false)
  return kAccepted
end

function M.func(key, env)
  local shifted = shift_to_english(env, key, env.engine.context)
  if shifted then return shifted end
  if key:release() or key:alt() or key:super() then return kNoop end
  local ctx = env.engine.context
  if ctx:get_option("ascii_mode") then
    return env.ascii_suggest and ascii_mode(env, key, ctx) or kNoop
  end
  local code = key.keycode
  local input = ctx.input

  if input:match("^`+$") then
    return symbol_mode(env, key, ctx, input)
  end

  if key:ctrl() then
    if key:shift() then return kNoop end
    local text = CTRL_PUNCT[code]
    if code == QUOTE then
      text = env.quote_open and "」" or "「"
      env.quote_open = not env.quote_open
    end
    if not text then return kNoop end
    commit_after(ctx, env.engine, text)
    set_streak(ctx, false)
    return kAccepted
  end

  local streak = streak_on(ctx)
  local composing = ctx:is_composing()
  local selected = composing and ctx:get_selected_candidate() or nil

  -- 英文連打中的半形標點（Shift 組合的 ! ? : " ( ) 也在這裡處理）
  if streak and code >= 0x20 and code <= 0x7e then
    local ch = string.char(code)
    if STREAK_PUNCT[ch] and (not composing or is_english(selected)) then
      commit_after(ctx, env.engine, ch)
      set_streak(ctx, true)
      return kAccepted
    end
  end

  if code == RETURN or code == KP_ENTER or code == ESCAPE then
    set_streak(ctx, false)
    return kNoop
  end

  if key:shift() then return kNoop end

  if code == GRAVE then
    if composing then ctx:commit() end
    -- 符號鍵盤在跑就叫它切換；沒在跑才用候選窗版
    if not (symbols.keyboard_running() and symbols.toggle_keyboard()) then
      ctx.input = "`"
    end
    return kAccepted
  end

  if code == TAB and composing then
    local seg, cand = find_completion(ctx)
    if cand then
      ctx.input = input:sub(1, seg.start) .. cand.text .. input:sub(seg._end + 1)
      ctx:set_property("mixed_force", (cand.text:gsub("%s+$", "")):lower())
      return kAccepted
    end
    return kNoop
  end

  if code == SPACE and is_english(selected) then
    local number = selected.comment == "〔數〕"
    ctx:commit()
    if streak or not number then env.engine:commit_text(" ") end
    set_streak(ctx, streak or not number)
    return kAccepted
  end

  return kNoop
end

return M
