// SwiftInstall 品牌标志 · 第五版：完整对象
//
// 前四版都在"几何拼装"里打转，用户一句话点破："我只有套一个圆角矩形才看出来"。
// 结论：不要抽象构图，要一个**完整的对象**——它自己就有轮廓、有体积、有含义，
// 不依赖容器，也不需要说明。
//
// 三个对象，都从产品内核出发（安装 + 推荐；省去麻烦、减少操作）：
//   A 书签：我们替你看过一堆，只留这一处。
//   B 折角：这一页重要，其余的不用看。
//   C 单笔：一键，就一笔。（最极端的完整图形，但也是最没有对象的）

const INK = "#1C1B17";
const MOSS = "#2F5D46";

// ---------------------------------------------------------------- A. 书签
// 一枚完整的书签：上端圆角、下端一个 V 形缺口的实体。
// 它是"留下来的那一处"——推荐不是给你更多，是替你留好。
function bookmark({ w = 58, top = 12, bottom = 116, notch = 26, r = 7 } = {}) {
  const cx = 64;
  const x0 = cx - w / 2;
  const x1 = cx + w / 2;
  return `<path d="
    M${x0} ${top + r}
    A${r} ${r} 0 0 1 ${x0 + r} ${top}
    H${x1 - r} A${r} ${r} 0 0 1 ${x1} ${top + r}
    V${bottom}
    L${cx} ${bottom - notch}
    L${x0} ${bottom}
    Z" fill="${INK}"/>`;
}

// 书签 · 带一道纸色的衬线：读作"夹在书里的那一条"。
function bookmarkStripe(opts = {}) {
  const w = opts.w ?? 58;
  const top = opts.top ?? 12;
  return `${bookmark(opts)}
    <rect x="${64 - w / 2 + 8}" y="${top + 16}" width="${w - 16}" height="7" rx="3.5" fill="#F4EFE6"/>`;
}

// ---------------------------------------------------------------- B. 折角
// 一张纸折了一个角：省去整页读完的麻烦，只标出关键。完整对象，不是构图。
function dogear({ size = 104, r = 6, fold = 34 } = {}) {
  const x0 = (128 - size) / 2;
  const y0 = (128 - size) / 2;
  const x1 = x0 + size;
  const y1 = y0 + size;
  return `
    <path d="M${x0} ${y0 + r} A${r} ${r} 0 0 1 ${x0 + r} ${y0} H${x1 - fold} L${x1} ${y0 + fold}
             V${y1 - r} A${r} ${r} 0 0 1 ${x1 - r} ${y1} H${x0 + r}
             A${r} ${r} 0 0 1 ${x0} ${y1 - r} Z" fill="${INK}"/>
    <path d="M${x1 - fold} ${y0} L${x1} ${y0 + fold} H${x1 - fold} Z" fill="#F4EFE6"/>`;
}

// ---------------------------------------------------------------- C. 单笔（书法笔锋）
// 一条笔画，左端尖、右端厚重并微微上翘。整枚标记只有一个部件。
function brush() {
  const cy = 66;
  return `<path d="
    M14 ${cy - 5}
    C 36 ${cy - 5}, 74 ${cy - 17}, 104 ${cy - 16}
    A 14 14 0 0 1 104 ${cy + 12}
    C 74 ${cy + 13}, 36 ${cy + 5}, 14 ${cy + 5}
    A 5 5 0 0 1 14 ${cy - 5}
    Z" fill="${INK}"/>`;
}

// ---------------------------------------------------------------- D. 书签 · 手工切口
// 库存书签的两处对称被刻意打破：左上角切方（右上仍圆），下缺口两爪不等长。
// 这一点不对称是它不属于任何图标库的理由——"被人手工剪下来的那一枚"。
function bookmarkCut({ w = 58, top = 12, bottom = 116, notch = 27, r = 7 } = {}) {
  const cx = 64;
  const x0 = cx - w / 2;
  const x1 = cx + w / 2;
  const longX = x0 - 0; // 左爪更长
  return `<path d="
    M${x0} ${top}
    H${x1 - r} A${r} ${r} 0 0 1 ${x1} ${top + r}
    V${bottom}
    L${cx + 3} ${bottom - notch}
    L${longX} ${bottom - notch * 0.42}
    Z" fill="${INK}"/>`;
}

// 带字标的锁定（展示用）
function lockup(body, wm = "SwiftInstall") {
  return `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 360 128">
    <g>${body}</g>
  </svg>`;
}

const directions = [
  {
    id: "c5-bookmark-cut",
    name: "书签 · 手工切口",
    note: "左上角切方、右上仍圆，下缺口两爪不等长。这一点不对称是它不属于任何图标库的理由。",
    body: bookmarkCut(),
  },
  {
    id: "c1-bookmark",
    name: "书签",
    note: "一个完整的实物：上端圆角、下端 V 形缺口的书签。推荐=替你留好那一处，不是给你更多。",
    body: bookmark(),
  },
  {
    id: "c2-bookmark-stripe",
    name: "书签 · 衬线",
    note: "同上，多一道纸色的横向衬线：读作夹在书里的那一条，也让实心块面有呼吸。",
    body: bookmarkStripe(),
  },
  {
    id: "c3-dogear",
    name: "折角",
    note: "一张纸折了一个角：这一页重要，其余不必读完。折角本身是画面里唯一的细节。",
    body: dogear(),
  },
  {
    id: "c4-brush",
    name: "单笔",
    note: "一条书法笔锋：左尖右重、尾端微翘。整枚标记只有一个部件，「一键」就是一笔。",
    body: brush(),
  },
];

export { directions, INK, MOSS, lockup };
