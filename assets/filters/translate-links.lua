local is_secure = os.getenv("KYKLOI_SECURE_BUILD") == "1"

local viewable_extensions = {
  pdf = true,
  png = true,
  jpg = true,
  jpeg = true,
  gif = true,
  webp = true,
  svg = true,
  bmp = true,
  ico = true,
  mp4 = true,
  webm = true,
  mp3 = true,
  wav = true,
  ogg = true,
  m4a = true,
  flac = true,
  txt = true,
  csv = true,
  tsv = true,
  json = true,
  xml = true,
}

local function is_external(url)
  return url:match("^%a+://") ~= nil or url:match("^//") ~= nil or url:match("^mailto:") ~= nil
end

local function is_forced_download(el, suffix)
  if el.attributes["download"] and el.attributes["download"] ~= "" then
    return true
  end
  if el.title == "download" then
    return true
  end
  if suffix and suffix:match("[?&]download") then
    return true
  end
  return false
end

function Link(el)
  -- Bypass external protocols and pure in-page anchors immediately
  if is_external(el.target) or el.target:sub(1, 1) == "#" or el.target:sub(1, 1) == "?" then
    return el
  end

  local path, separator, suffix = el.target:match("^([^#?]+)([#?])(.*)$")
  if not path then
    path = el.target
    separator = ""
    suffix = ""
  end

  -- If path component is empty, it is an in-page query or fragment
  if path == "" then
    return el
  end

  local ext = path:match("%.([a-zA-Z0-9]+)$")
  if ext then
    local lower_ext = ext:lower()
    if lower_ext == "md" or lower_ext == "markdown" then
      path = path:sub(1, -#ext - 2) .. ".html"
      el.target = path .. separator .. suffix
    elseif lower_ext ~= "html" and lower_ext ~= "htm" then
      local filename = path:match("([^/]+)$") or path
      local force_download = is_forced_download(el, suffix)
      local is_viewable = viewable_extensions[lower_ext] and not force_download

      if force_download or not is_viewable then
        if not el.attributes["download"] or el.attributes["download"] == "" then
          el.attributes["download"] = filename
        end
        table.insert(el.classes, "media-download")
      else
        el.attributes["target"] = "_blank"
        el.attributes["rel"] = "noopener noreferrer"
        table.insert(el.classes, "media-viewable")
      end
      table.insert(el.classes, "file-" .. lower_ext)

      if is_secure then
        if not path:match("%.enc$") then
          path = path .. ".enc"
          el.target = path .. separator .. suffix
        end
        if force_download or not is_viewable then
          el.attributes["data-encrypted-download"] = "true"
        else
          el.attributes["data-encrypted-view"] = "true"
        end
      end
    end
  end

  return el
end

function Image(el)
  if not is_secure or is_external(el.src) or el.src:match("^data:") then
    return el
  end

  local path, separator, suffix = el.src:match("^([^#?]+)([#?])(.*)$")
  if not path then
    path = el.src
    separator = ""
    suffix = ""
  end

  if not path:match("%.enc$") then
    path = path .. ".enc"
    el.src = path .. separator .. suffix
  end

  el.attributes["data-encrypted-media"] = "true"
  return el
end
