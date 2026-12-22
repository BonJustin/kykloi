local is_secure = false

local function is_external(url)
  return url:match("^%a+://") ~= nil or url:match("^//") ~= nil or url:match("^mailto:") ~= nil
end

function Meta(meta)
  if meta.is_secure ~= nil then
    if meta.is_secure == true or meta.is_secure == "true" or tostring(meta.is_secure) == "true" then
      is_secure = true
    elseif type(meta.is_secure) == "table" and meta.is_secure.text == "true" then
      is_secure = true
    end
  end
  return meta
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
  end

  el.attributes["data-src"] = path .. separator .. suffix
  el.attributes["data-encrypted-media"] = "true"
  el.src = "data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' viewBox='0 0 1 1'%3E%3C/svg%3E"
  return el
end
