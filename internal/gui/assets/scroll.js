// 自动隐藏的自定义滚动条：滚动时显形，停手后隐去。
//
// 为什么不用系统默认滚动条：那是一块灰白凹槽，和这套纸墨界面完全不搭；
// 而且常驻的滚动条在阅读时会一直占着视线。样式只解决外观，"滚动时才出现"
// 必须靠脚本——::-webkit-scrollbar 无法按滚动状态切换。
//
// 实现要点：scroll 事件不冒泡，但在**捕获阶段**能从 document 统一接住所有
// 滚动容器，所以不必给每个容器单独绑监听（页面里滚动区域很多）。
(() => {
  const HIDE_AFTER_MS = 800;
  const timers = new WeakMap();

  function scrollable(el) {
    return el.scrollHeight > el.clientHeight + 1 || el.scrollWidth > el.clientWidth + 1;
  }

  function reveal(el) {
    if (!el || !el.classList || !scrollable(el)) return;
    el.classList.add("scrolling");
    const prev = timers.get(el);
    if (prev) clearTimeout(prev);
    timers.set(
      el,
      setTimeout(() => {
        el.classList.remove("scrolling");
        timers.delete(el);
      }, HIDE_AFTER_MS)
    );
  }

  document.addEventListener(
    "scroll",
    (e) => {
      const t = e.target;
      if (t === document || t === document.documentElement || t === document.body) {
        // 整页滚动：让文档与主滚动区一起显形。
        reveal(document.documentElement);
        reveal(document.body);
        document.querySelectorAll("main, .list, .main").forEach(reveal);
        return;
      }
      reveal(t);
    },
    { capture: true, passive: true }
  );

  window.addEventListener("scroll", () => reveal(document.documentElement), { passive: true });

  // 键盘滚动（PageDown / 空格）同样会触发 scroll 事件，无需单独处理。
})();
