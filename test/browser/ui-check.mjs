// 用 CDP 在真实浏览器里验证确认弹层的键盘行为：
// 打开后焦点是否落在主按钮、Tab 是否被困在弹层内、Esc 是否关闭并把焦点还回去。
//
// 这些是静态检查看不出来的：querySelectorAll 的作用域、hidden 的影响、
// capture 阶段拦截的先后顺序，只有在真 DOM 里才会暴露。

const CDP_PORT = Number(process.env.CDP_PORT || 9333);
const PAGE_URL = process.env.PAGE_URL || "http://127.0.0.1:8899/";

async function cdpTargets() {
  const res = await fetch(`http://127.0.0.1:${CDP_PORT}/json/list`);
  return res.json();
}

function connect(url) {
  return new Promise((resolve, reject) => {
    const ws = new WebSocket(url);
    ws.onopen = () => resolve(ws);
    ws.onerror = (e) => reject(new Error("websocket error"));
  });
}

let nextId = 1;
function send(ws, method, params = {}) {
  const id = nextId++;
  return new Promise((resolve, reject) => {
    const onMessage = (ev) => {
      const msg = JSON.parse(ev.data);
      if (msg.id !== id) return;
      ws.removeEventListener("message", onMessage);
      if (msg.error) reject(new Error(JSON.stringify(msg.error)));
      else resolve(msg.result);
    };
    ws.addEventListener("message", onMessage);
    ws.send(JSON.stringify({ id, method, params }));
  });
}

async function evaluate(ws, expression) {
  const res = await send(ws, "Runtime.evaluate", {
    expression,
    awaitPromise: true,
    returnByValue: true,
  });
  if (res.exceptionDetails) {
    throw new Error("page exception: " + JSON.stringify(res.exceptionDetails.text || res.exceptionDetails));
  }
  return res.result.value;
}

const checks = [];
function check(name, ok, detail) {
  checks.push({ name, ok, detail });
}

(async () => {
  const targets = await cdpTargets();
  const page = targets.find((t) => t.type === "page" && t.url.startsWith(PAGE_URL));
  if (!page) {
    console.error("找不到页面目标:", targets.map((t) => `${t.type} ${t.url}`).join(", "));
    process.exit(2);
  }
  const ws = await connect(page.webSocketDebuggerUrl);
  await send(ws, "Runtime.enable");

  // 等页面把脚本跑完（app.js 是普通 script，届时已执行）。
  await evaluate(ws, "new Promise(r => setTimeout(r, 300))");

  const opened = await evaluate(ws, `(() => {
    if (typeof askConfirm !== "function") return "askConfirm 未定义";
    askConfirm({ title: "测试确认", body: "只用于验证焦点行为。", ok: "开始安装" });
    const dlg = document.getElementById("confirm");
    if (!dlg || dlg.hidden) return "弹层没有打开";
    return document.activeElement && document.activeElement.id;
  })()`);
  check("打开后焦点在主按钮", opened === "cfOk", `activeElement=${opened}`);

  const tab1 = await evaluate(ws, `(() => {
    document.dispatchEvent(new KeyboardEvent("keydown", { key: "Tab", bubbles: true, cancelable: true }));
    return document.activeElement && document.activeElement.id;
  })()`);
  check("Tab 移到取消", tab1 === "cfCancel", `activeElement=${tab1}`);

  const tab2 = await evaluate(ws, `(() => {
    document.dispatchEvent(new KeyboardEvent("keydown", { key: "Tab", bubbles: true, cancelable: true }));
    return document.activeElement && document.activeElement.id;
  })()`);
  check("Tab 回到主按钮（不逃到页面）", tab2 === "cfOk", `activeElement=${tab2}`);

  const shiftTab = await evaluate(ws, `(() => {
    document.dispatchEvent(new KeyboardEvent("keydown", { key: "Tab", shiftKey: true, bubbles: true, cancelable: true }));
    return document.activeElement && document.activeElement.id;
  })()`);
  check("Shift+Tab 反向循环", shiftTab === "cfCancel", `activeElement=${shiftTab}`);

  const escaped = await evaluate(ws, `(() => {
    document.dispatchEvent(new KeyboardEvent("keydown", { key: "Escape", bubbles: true, cancelable: true }));
    const dlg = document.getElementById("confirm");
    return { hidden: dlg.hidden, active: document.activeElement && (document.activeElement.id || document.activeElement.tagName) };
  })()`);
  check("Esc 关闭弹层", escaped.hidden === true, JSON.stringify(escaped));
  check(
    "关闭后焦点已归还（未停在 body）",
    escaped.active !== "BODY" && escaped.active !== "",
    `activeElement=${escaped.active}`
  );

  // 危险操作默认把焦点放在「取消」上，就是为了「弹层刚出现手一抖按到 Enter
  // 不该卸载任何东西」。以前 Enter 被无条件当成确认，正好把这条默认值抵消掉。
  const enterOnDanger = await evaluate(ws, `(async () => {
    const p = askConfirm({ title: "危险确认", body: "只用于验证 Enter 的行为。", ok: "卸载", danger: true });
    await new Promise((r) => setTimeout(r, 30));
    const focusAtOpen = document.activeElement && document.activeElement.id;
    document.dispatchEvent(new KeyboardEvent("keydown", { key: "Enter", bubbles: true, cancelable: true }));
    const answer = await p;
    return { focusAtOpen, answer };
  })()`);
  check("危险弹层默认焦点在取消", enterOnDanger.focusAtOpen === "cfCancel", `activeElement=${enterOnDanger.focusAtOpen}`);
  check("危险弹层按 Enter 不会确认", enterOnDanger.answer === false, `resolved=${enterOnDanger.answer}`);

  // 真实点击路径：未选中任何软件时点「安装所选」，应当给出提示而不是打开弹层。
  const noSelection = await evaluate(ws, `(async () => {
    if (state && state.selected) state.selected.clear();
    if (typeof updateActions === "function") updateActions();
    $("install").click();
    await new Promise((r) => setTimeout(r, 200));
    const dlg = document.getElementById("confirm");
    return { hidden: dlg.hidden, toast: (document.querySelector(".toast, #toast") || {}).textContent || "" };
  })()`);
  check("未选中时点安装不弹确认", noSelection.hidden === true, JSON.stringify(noSelection));

  // 全选后点安装：弹层应打开，标题里的数字来自 /api/plan（真实计划），
  // 而不是写死的文案。计划里 toDo 为 0 时应当只提示、不弹层，所以这条同时
  // 验证「有计划才弹」。
  const withSelection = await evaluate(ws, `(async () => {
    if (!state || !state.packages) return { error: "state 不可用" };
    state.packages.forEach((p) => state.selected.add(p.id));
    if (typeof updateActions === "function") updateActions();
    $("install").click();
    // setPlanning 在第一个 await 之前同步执行，所以此刻文案应已是等待态
    const labelAtClick = document.getElementById("install").textContent;
    const busyAtClick = document.getElementById("install").getAttribute("aria-busy");
    // 计划要问包管理器才算得出来：53 项实测 2003ms，死等固定时长会在
    // 慢一点的机器上随机失败（本机正好卡在 2000ms 边界）。改成轮询等弹层出现。
    const dlg = document.getElementById("confirm");
    const started = performance.now();
    while (dlg.hidden && performance.now() - started < 15000) {
      await new Promise((r) => setTimeout(r, 100));
    }
    return {
      hidden: dlg.hidden,
      title: document.getElementById("cfTitle").textContent,
      sub: document.getElementById("cfSub").textContent,
      items: document.querySelectorAll("#cfBody .cf-list li").length,
      labelAtClick,
      busyAtClick,
    };
  })()`);
  check(
    "全选后点安装弹出确认",
    withSelection && withSelection.hidden === false,
    JSON.stringify(withSelection)
  );
  check(
    "确认标题来自真实计划（含数量）",
    /安装 \d+ (个|项)软件/.test((withSelection && withSelection.title) || ""),
    JSON.stringify(withSelection && withSelection.title)
  );
  // 生成计划要 2 秒左右，中间必须有可见反馈，否则用户以为点空了会连点。
  check(
    "生成计划期间按钮进入等待态",
    withSelection &&
      /正在生成计划/.test(withSelection.labelAtClick || "") &&
      withSelection.busyAtClick === "true",
    `label=${withSelection && withSelection.labelAtClick} busy=${withSelection && withSelection.busyAtClick}`
  );
  check(
    "确认里列出了将安装的软件",
    (withSelection && withSelection.items) > 0,
    JSON.stringify(withSelection && withSelection.items)
  );

  // 先关掉前面几条留下的确认弹层，保证这次测的是列表本身。
  await evaluate(ws, `(() => {
    const d = document.getElementById("confirm");
    if (d && !d.hidden) {
      document.dispatchEvent(new KeyboardEvent("keydown", { key: "Escape", bubbles: true, cancelable: true }));
    }
    return true;
  })()`);
  // 这个页面在多次运行之间是持续的：上一轮留下的「已展开」会让 Enter 变成收起。
  await evaluate(ws, `(() => {
    document.querySelectorAll(".row-wrap.open").forEach((w) => {
      w.classList.remove("open");
      const d = w.querySelector(".detail");
      if (d) d.remove();
      const m = w.querySelector(".pkg-main");
      if (m) m.setAttribute("aria-expanded", "false");
    });
    return true;
  })()`);
  // 列表行的详情开关以前只是个 div：读屏器不知道它能展开，Tab 也到不了，
  // 只有鼠标用户能看详情。
  const rowKey = await evaluate(ws, `(async () => {
    const main = document.querySelector(".pkg-main");
    if (!main) return { error: "没有列表行" };
    main.focus();
    const focused = document.activeElement === main;
    main.dispatchEvent(new KeyboardEvent("keydown", { key: "Enter", bubbles: true, cancelable: true }));
      // 同步读：详情是 toggleDetail 里同步插入的，而列表会周期性重绘，
      // 等一会儿再读会读到已经被重绘掉的空壳。
      const wrap = main.closest(".row-wrap");
      return {
        role: main.getAttribute("role"),
        tab: main.getAttribute("tabindex"),
        focused,
        open: wrap.classList.contains("open"),
        expanded: main.getAttribute("aria-expanded"),
        detail: !!wrap.querySelector(".detail"),
      };
  })()`);
  check(
    "列表行可用键盘打开详情",
    rowKey.role === "button" && rowKey.tab === "0" && rowKey.focused && rowKey.open && rowKey.detail,
    JSON.stringify(rowKey)
  );
  check("aria-expanded 跟着状态", rowKey.expanded === "true", JSON.stringify(rowKey));

  ws.close();

  let failed = 0;
  for (const c of checks) {
    console.log(`${c.ok ? "✓" : "✗"} ${c.name}${c.ok ? "" : "  — " + c.detail}`);
    if (!c.ok) failed++;
  }
  process.exit(failed === 0 ? 0 : 1);
})().catch((e) => {
  console.error("验证失败:", e.message);
  process.exit(2);
});
