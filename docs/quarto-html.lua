local repository = "https://github.com/ramsesyok/webapp-tutorial/blob/main/"

function Link(link)
  -- 教材サイトの外にある資料は、リポジトリ上の原稿を参照する。
  local source = link.target:match("^%.%./(examples/.+)$")
    or link.target:match("^%.%./(schema/.+)$")
    or link.target:match("^%.%./(tutorial%-plan%.md.*)$")
  if link.target:match("^orval%-hey%-api%-comparison%.md") then
    source = "docs/" .. link.target
  end
  if source then
    link.target = repository .. source
    return link
  end
end

function CodeBlock(block)
  -- Quarto 1.9のハイライトではtsとして扱うとTSXにもコピーボタンが付く。
  for i, language in ipairs(block.classes) do
    if language == "tsx" then
      block.classes[i] = "ts"
      return block
    end
  end
end
