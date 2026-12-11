-- 句尾「嗎」修正：組字最後一個音節是 ㄇㄚ（不打聲調、一聲 ˉ 或輕聲 ˙），
-- 前面還有別的音節，而第一個候選以「媽」或「麼」結尾時，
-- 改成以「嗎」結尾的版本排第一，原本的排第二。
--   你好 ㄇㄚˉ → 你好嗎（原本是「你好媽」）
--   我 ㄇㄚ   → 我嗎（第二個是「我媽」）
--   要 ㄇㄚ   → 要嗎（第二個是「要麼」）
-- 常見的「媽」詞照舊：媽媽、爸媽、姑媽… 見 KEEP。
-- 只有一個音節（單打 ㄇㄚˉ）或前一個音節也是 ㄇㄚ（媽媽）時不改。

local KEEP = {
  "媽媽", "爸媽", "姑媽", "姨媽", "舅媽", "老媽", "乾媽", "奶媽", "大媽",
  "後媽", "阿媽", "舅媽", "姥媽", "嬸媽", "伯媽", "義媽", "岳媽", "繼媽",
  "這麼", "那麼", "什麼", "怎麼", "多麼", "要麼", -- 麼的常用詞（要麼仍會改，見下）
}
local KEEP_SET = {}
for _, w in ipairs(KEEP) do KEEP_SET[w] = true end
KEEP_SET["要麼"] = nil -- 句尾「要 ㄇㄚ」幾乎都是「要嗎」

local TARGET = { ["媽"] = true, ["麼"] = true }

-- 最後一個音節是 ㄇㄚ / ㄇㄚˉ / ㄇㄚ˙，而且前面還有音節
local function ends_with_ma(preedit)
  if not preedit then return false end
  local tokens = {}
  for t in preedit:gmatch("%S+") do tokens[#tokens + 1] = t end
  if #tokens < 2 then return false end
  local function is_ma(t) return t == "ㄇㄚ" or t == "ㄇㄚˉ" or t == "ㄇㄚ˙" end
  -- ㄇㄚ ㄇㄚ（媽媽）不改
  return is_ma(tokens[#tokens]) and not is_ma(tokens[#tokens - 1])
end

local function last_char(s)
  local start = utf8.offset(s, -1)
  return start and s:sub(start) or "", start
end

local function keep_word(text)
  for w in pairs(KEEP_SET) do
    if #text >= #w and text:sub(-#w) == w then return true end
  end
  return false
end

local M = {}

function M.func(translation, env)
  local first, fixed = true, nil
  for cand in translation:iter() do
    if first then
      first = false
      local genuine = cand:get_genuine()
      local ch, at = last_char(cand.text)
      if cand.type ~= "english" and cand.type ~= "completion" and TARGET[ch]
          and ends_with_ma(genuine.preedit) and not keep_word(cand.text) then
        fixed = Candidate("ma", cand.start, cand._end, cand.text:sub(1, at - 1) .. "嗎", cand.comment)
        fixed.preedit = cand.preedit
        fixed.quality = cand.quality
        yield(fixed)
      end
    end
    if not (fixed and cand.text == fixed.text) then yield(cand) end
  end
end

return M
