-- 注音中英混打（bopomofo_mixed 方案的 filter）：把英文／數字加進候選列表，依判斷結果決定排第幾個。
--
-- 原則：英文只會以「候選」出現，絕不自動把輸入轉走；
--       只要輸入長得像英文或數字，英文原文一定留在第一頁候選裡。
--
-- 排序規則（1 = 第一個候選，按 Enter 直接送出）：
--   使用者先前選過英文的輸入                    → 1
--   「中文不可信」= 第一候選沒涵蓋整串、用到聲母縮寫，或只是拼湊出的句子
--   純數字：中文不可信                          → 1，否則 2
--   英文詞表命中：中文不可信                    → 1，否則 2
--   純英文字母、不在詞表：注音整串拼不出來      → 1
--                         拼湊句子或一半以上縮寫
--                           且字母組合像英文     → 1（「沒有合適的中文詞」）
--                           不像英文             → 2
--                         其他                  → 3
--   對同一串輸入，英文被排第一卻改選了中文      → 之後最多排 2（記成 -輸入）
--   字母和數字混合（如 mp3）只在詞表或學習紀錄命中時才提供
--
-- 「像英文」：用 english_words.txt 算字母 bigram 機率，平均對數機率
-- 高於 ENGLISH_LIKE 就算。注音鍵位打出來的中文（如 fugjiapdku＝其實我們可以）
-- 通常有 gj、pd、dk 這種英文很少見的組合，分數會偏低。
--
-- 英文連打：用空白鍵送出英文後（mixed_keys.lua 設定 context 屬性 mixed_streak），
-- 下一段輸入只要是英文字母／數字就讓英文排第一，單一字母（i、a）也算；
-- 但中文是真的詞、字母組合又不像英文時（如 dku＝可以），中文仍排第一。
-- 送出中文、標點、符號，或按 Enter 就結束連打。
--
-- 補完：英文排在候選裡時，另外提供一個補完候選（type = "completion"，註解〔Tab〕），
-- 例如 wat → water。來源依序是學習紀錄、english_rank.txt（越前面越常用）。
-- 按 Tab 把輸入換成補完的字（mixed_keys.lua）。

local INITIAL_FIRST, INITIAL_LAST = 0x3105, 0x3119 -- ㄅ … ㄙ
local SYLLABIC_FIRST = 0x3113 -- ㄓㄔㄕㄖㄗㄘㄙ 單獨就是完整音節
local TONES = { [0x02C9] = true, [0x02CA] = true, [0x02C7] = true,
                [0x02CB] = true, [0x02D9] = true } -- ˉˊˇˋ˙
local SHORT_WORD_LEN = 3 -- 這個長度以下只認 english_words.txt 裡標 ! 的常用短字
local ENGLISH_LIKE = -3.3 -- 字母 bigram 平均對數機率門檻，越高越嚴格

-- 所有 session 共用，只載入一次
local DICT, SHORT = nil, nil
local BIGRAM, UNIGRAM = nil, nil -- 字母組合統計，"^" 與 "$" 代表字首字尾
local LEARNED, REJECTED, learned_path = nil, nil, nil
local PREFIX = nil -- 字首 → 最常用、比字首長的字（english_rank.txt）
local COMPLETE_MIN = 2 -- 打幾個字母以上才給補完

local function count_letters(w)
  local prev = "^"
  for i = 1, #w + 1 do
    local c = i <= #w and w:sub(i, i) or "$"
    BIGRAM[prev .. c] = (BIGRAM[prev .. c] or 0) + 1
    UNIGRAM[prev] = (UNIGRAM[prev] or 0) + 1
    prev = c
  end
end

local function load_dict(path)
  DICT, SHORT, BIGRAM, UNIGRAM = {}, {}, {}, {}
  local f = io.open(path, "r")
  if not f then return end
  for line in f:lines() do
    local mark, w = line:match("^(!?)([%w][%w%-%.]*)%s*$")
    if w then
      w = w:lower()
      if mark == "!" then SHORT[w] = true else DICT[w] = true end
      if w:match("^%a+$") then count_letters(w) end
    end
  end
  f:close()
end

-- 字母組合像不像英文單字
local function english_like(w)
  if not next(UNIGRAM) then return false end
  local total, n, prev = 0, 0, "^"
  for i = 1, #w + 1 do
    local c = i <= #w and w:sub(i, i) or "$"
    total = total + math.log(((BIGRAM[prev .. c] or 0) + 0.5) / ((UNIGRAM[prev] or 0) + 14))
    n = n + 1
    prev = c
  end
  return total / n >= ENGLISH_LIKE
end

local function load_learned(path)
  LEARNED, REJECTED, learned_path = {}, {}, path
  local f = io.open(path, "r")
  if not f then return end
  for line in f:lines() do
    local neg, w = line:match("^%s*(%-?)([^%s#%-]%S*)%s*$")
    if w then
      if neg == "-" then REJECTED[w] = true else LEARNED[w] = true end
    end
  end
  f:close()
end

local function save_learned()
  if not learned_path then return end
  local keys = {}
  for k in pairs(LEARNED) do keys[#keys + 1] = k end
  for k in pairs(REJECTED) do keys[#keys + 1] = "-" .. k end
  table.sort(keys)
  local f = io.open(learned_path, "w")
  if not f then return end
  f:write("# 注音中英混打：選過英文的輸入，下次英文排第一；"
          .. "行首 - 表示英文排第一時改選了中文，之後不再搶第一。可手動編輯。\n")
  for _, k in ipairs(keys) do f:write(k, "\n") end
  f:close()
end

local function load_rank(path)
  PREFIX = {}
  local f = io.open(path, "r")
  if not f then return end
  for line in f:lines() do
    local w = line:match("^(%a+)%s*$")
    if w then
      w = w:lower()
      for n = COMPLETE_MIN, #w - 1 do
        local p = w:sub(1, n)
        if not PREFIX[p] then PREFIX[p] = w end
      end
    end
  end
  f:close()
end

-- 補完：學習紀錄裡比字首長的字（取最短的）優先，其次是常用字
local function complete(prefix)
  if #prefix < COMPLETE_MIN then return nil end
  local best = nil
  for w in pairs(LEARNED) do
    if #w > #prefix and w:sub(1, #prefix) == prefix and w:match("^%a+$")
        and (not best or #w < #best or (#w == #best and w < best)) then
      best = w
    end
  end
  return best or (PREFIX and PREFIX[prefix])
end

local function in_dict(key)
  if #key <= SHORT_WORD_LEN then return SHORT[key] == true end
  return DICT[key] == true or SHORT[key] == true
end

-- 分析中文候選的注音預編輯：共幾個音節、幾個是只打了聲母的縮寫
-- （例如 ㄉˋ、ㄘ；但 ㄕˋ、ㄓ 這類本身就是完整音節，不算縮寫）
local function analyze_preedit(preedit)
  local total, abbr = 0, 0
  if not preedit then return total, abbr end
  for tok in preedit:gmatch("%S+") do
    total = total + 1
    local initials, others, last = 0, 0, 0
    for _, cp in utf8.codes(tok) do
      if cp >= INITIAL_FIRST and cp <= INITIAL_LAST then
        initials, last = initials + 1, cp
      elseif not TONES[cp] then
        others = others + 1
      end
    end
    if others == 0 and initials > 0
        and not (initials == 1 and last >= SYLLABIC_FIRST) then
      abbr = abbr + 1
    end
  end
  return total, abbr
end

-- 這段輸入可以當英文／數字嗎？回傳 kind 與去掉尾端空白（一聲）後的字串
-- single：英文連打中，單一字母也算英文
local function classify(raw, single)
  local word, tail = raw:match("^(.-)(%s*)$")
  if #word < 1 or (#word < 2 and not single) then return nil end
  if word:match("^%d+$") or word:match("^%d+%.%d+$") then
    return "number", word, tail
  end
  if word:match("^%a+$") or word:match("^%a+%-%a+$") then
    return "word", word, tail
  end
  if word:match("^[%w][%w%-%.]*[%w]$") then
    return "mixed", word, tail
  end
  return nil
end

-- abc：注音段落；mixed_number：以聲調鍵 3 4 6 7 開頭的數字（見 recognizer）
local function is_target(seg)
  return seg and seg._end > seg.start
      and (seg:has_tag("abc") or seg:has_tag("mixed_number"))
end

local function segment_input(ctx)
  local seg = ctx.composition:back()
  if not is_target(seg) then return nil end
  return seg, ctx.input:sub(seg.start + 1, seg._end)
end

-- english：這次選的是英文；guessed：英文是被自動判斷排到第一的
local function learn(key, english, guessed)
  local changed = false
  if english then
    if not LEARNED[key] or REJECTED[key] then changed = true end
    LEARNED[key], REJECTED[key] = true, nil
  else
    if LEARNED[key] then LEARNED[key], changed = nil, true end
    if guessed and not REJECTED[key] then REJECTED[key], changed = true, true end
  end
  if changed then save_learned() end
end

local M = {}

function M.init(env)
  local config = env.engine.schema.config
  local user_dir = rime_api.get_user_data_dir()
  local sep = package.config:sub(1, 1)
  if not DICT then
    local name = config:get_string("mixed_english/word_list") or "english_words.txt"
    local path = user_dir .. sep .. name
    local probe = io.open(path, "r")
    if probe then
      probe:close()
    else
      path = rime_api.get_shared_data_dir() .. sep .. name
    end
    load_dict(path)
    local rank = config:get_string("mixed_english/rank_list") or "english_rank.txt"
    local rank_path = user_dir .. sep .. rank
    local probe2 = io.open(rank_path, "r")
    if probe2 then probe2:close() else rank_path = rime_api.get_shared_data_dir() .. sep .. rank end
    load_rank(rank_path)
  end
  if not LEARNED then
    local name = config:get_string("mixed_english/learned_file") or "mixed_english_learned.txt"
    load_learned(user_dir .. sep .. name)
  end

  -- 學習：選了英文就記住；之後對同一串輸入改選中文就忘掉
  -- 送出時組字尾端可能多一個空段落，所以逐段檢查
  -- 英文連打：這次送出的不是英文（中文、標點、符號）就結束連打
  env.commit_conn = env.engine.context.commit_notifier:connect(function(ctx)
    local input = ctx.input
    local english_commit = false
    for _, seg in ipairs(ctx.composition:toSegmentation():get_segments()) do
      local cand = seg:get_selected_candidate()
      if cand and (cand.type == "english" or cand.type == "completion") then
        english_commit = true
      end
      if is_target(seg) then
        local kind, word = classify(input:sub(seg.start + 1, seg._end), true)
        if cand and cand.type == "completion" then
          learn(cand.text:lower(), true, false)
        elseif kind and kind ~= "number" and cand and #word >= 2 then
          local key = word:lower()
          learn(key, cand.type == "english", env.guessed_first == key)
        end
      end
    end
    if not english_commit then ctx:set_property("mixed_streak", "") end
    ctx:set_property("mixed_force", "")
  end)
end

function M.fini(env)
  if env.commit_conn then env.commit_conn:disconnect() end
end

function M.func(translation, env)
  local ctx = env.engine.context
  -- 符號鍵盤（見 mixed_symbols.lua）：只留符號，去掉內建標點產生的 ` 候選
  if ctx.input:match("^`+$") then
    for cand in translation:iter() do
      if cand.type == "symbol" then yield(cand) end
    end
    return
  end
  local seg, raw = segment_input(ctx)
  local kind, word, tail
  local streak = ctx:get_property("mixed_streak") == "1"
  env.guessed_first = nil
  if seg then kind, word, tail = classify(raw, streak) end
  -- 連打只管純字母／純數字；帶聲調鍵的（如 su3cl3）照常判斷
  if kind == "mixed" then streak = false end
  if not kind then
    for cand in translation:iter() do yield(cand) end
    return
  end

  local key = word:lower()
  local learned = LEARNED[key] == true
  local known = in_dict(key)
  if kind == "mixed" and not (learned or known) then
    for cand in translation:iter() do yield(cand) end
    return
  end

  local english = Candidate("english", seg.start, seg._end, word .. tail,
                            kind == "number" and "〔數〕" or "〔英〕")
  english.quality = 0
  local completion = nil
  if kind == "word" then
    local full = complete(key)
    if full then
      completion = Candidate("completion", seg.start, seg._end,
                             word .. full:sub(#word + 1) .. tail, "〔Tab〕")
    end
  end

  local pos = nil -- 決定好之後再插入
  local index = 0
  local placed = false
  for cand in translation:iter() do
    if not pos then
      -- 中文第一候選可不可信：要涵蓋整串輸入、沒有聲母縮寫，
      -- 而且是詞庫裡的詞，不是引擎臨時拼湊的句子（如 hello → 從高傲誒）
      local genuine = cand:get_genuine()
      local covers = cand._end >= seg._end
      local sentence = genuine.type == "sentence"
      local total, abbr = analyze_preedit(genuine.preedit)
      local weak = (not covers) or sentence or abbr > 0
      -- 連打中，除非中文是真的詞、而且字母組合不像英文（如 dku＝可以）
      local streak_english = streak and (weak or #key < 2 or english_like(key))
      if learned or streak_english or ctx:get_property("mixed_force") == key then
        pos = 1
      elseif kind == "number" or known then
        pos = (weak and not REJECTED[key]) and 1 or 2
      elseif not covers then
        pos = REJECTED[key] and 2 or 1
      elseif sentence or (total > 0 and abbr * 2 >= total) then
        -- 沒有合適的中文詞：像英文就讓英文排第一
        pos = (english_like(key) and not REJECTED[key]) and 1 or 2
      else
        pos = 3
      end
      env.guessed_first = (pos == 1 and not learned and not streak) and key or nil
    end
    if not placed and index + 1 == pos then
      yield(english)
      if completion then yield(completion); index = index + 1 end
      placed = true
      index = index + 1
    end
    if cand.text ~= english.text and not (completion and cand.text == completion.text) then
      yield(cand)
      index = index + 1
    end
  end
  if not placed then
    yield(english)
    if completion then yield(completion) end
  end
end

return M
