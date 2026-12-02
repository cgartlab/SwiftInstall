// 快捷键的读取与匹配，主界面与命令面板共用。
//
// 快捷键存在服务端设置里（%APPDATA%\sis\gui.json）：`sis web` 每次端口都不同，
// localStorage 按来源隔离，换端口就丢。这里取一次、缓存起来，事件触发时再比对，
// 所以设置晚到也不影响——不会出现「刚打开用不了快捷键」。
(() => {
  const defaults = {
    palette: "Ctrl+K",
    help: "?",
    selectAll: "Ctrl+A",
    focusSearch: "/",
    refreshState: "F5",
  };
  let current = Object.assign({}, defaults);

  fetch("/api/settings")
    .then((r) => r.json())
    .then((d) => {
      if (d && d.settings && d.settings.shortcuts) {
        current = Object.assign({}, defaults, d.settings.shortcuts);
      }
    })
    .catch(() => {});

  // combo 把按键事件规范成同一写法："Ctrl+K" / "?" / "F5" / "Ctrl+Shift+P"
  function combo(e) {
    const parts = [];
    if (e.ctrlKey) parts.push("Ctrl");
    if (e.altKey) parts.push("Alt");
    if (e.shiftKey) parts.push("Shift");
    if (e.metaKey) parts.push("Meta");
    let k = e.key;
    if (k === "Control" || k === "Alt" || k === "Shift" || k === "Meta") return "";
    if (k === " ") k = "Space";
    if (k.length === 1) k = k.toUpperCase();
    parts.push(k);
    return parts.join("+");
  }

  window.SIS_KEYS = {
    defaults,
    get: (name) => current[name],
    combo,
    matches: (name, e) => {
      const want = current[name];
      if (!want) return false;
      return combo(e) === want;
    },
  };
})();
