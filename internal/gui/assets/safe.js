// safeHref 只放行 http(s) 链接，其它一律返回空串。
//
// 为什么单独一个函数：esc() 只管字符，不管协议。导入的清单里写
// `href="javascript:..."` 时没有任何字符需要转义，用户点一下就执行；
// `data:` 同理。所有来自外部数据（清单的 sources / source_url / src，
// 以及 /api/info 的 homepage / history_url）的链接都必须过这里。
//
// 相对地址（以 / 开头）按当前 origin 解析，因此照常放行。
function safeHref(raw) {
  var s = String(raw == null ? "" : raw).trim();
  if (!s) return "";
  try {
    var u = new URL(s, window.location.origin);
    if (u.protocol === "http:" || u.protocol === "https:") return s;
  } catch (e) {
    // 解析失败按不安全处理：宁可少一个链接，也不要多一个可执行的。
  }
  return "";
}
