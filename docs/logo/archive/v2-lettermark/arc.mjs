// 用厚圆弧（C 形）构造标记。
//
// 比「样条 + 法线偏移」可靠的地方：圆弧的端面天然垂直于笔画方向，
// 不会自交、不会在收笔处出现缺口；半径与厚度是显式参数，改一点就知道变在哪。
// 几何无衬线体里的 S 就是两个这样的 C 叠加——一个朝右下开口，一个朝左上开口。

const DEG = Math.PI / 180;

/** 一段厚圆弧的点集（外弧正向 + 内弧反向）。角度按屏幕坐标：0°向右、90°向下。 */
function thickArc(cx, cy, rOuter, rInner, a0, a1, steps = 96) {
  const outer = [];
  const inner = [];
  for (let i = 0; i <= steps; i++) {
    const t = i / steps;
    const a = (a0 + (a1 - a0) * t) * DEG;
    const cos = Math.cos(a), sin = Math.sin(a);
    outer.push([cx + rOuter * cos, cy + rOuter * sin]);
    inner.push([cx + rInner * cos, cy + rInner * sin]);
  }
  return { outer, inner };
}

function pathFrom(outer, inner) {
  const f = (v) => Math.round(v * 100) / 100;
  const pts = [...outer, ...inner.slice().reverse()];
  return "M" + pts.map((p) => `${f(p[0])} ${f(p[1])}`).join(" L") + " Z";
}

/** 一段 C：外弧正向 → 端面 → 内弧反向 → 端面。 */
function cShape(cx, cy, rOuter, rInner, a0, a1, steps = 96) {
  const { outer, inner } = thickArc(cx, cy, rOuter, rInner, a0, a1, steps);
  return pathFrom(outer, inner);
}

/** 构造图：把圆心、半径、起止角画出来。 */
function cGuides(cx, cy, rOuter, rInner, a0, a1, color = "#A9762A") {
  const f = (v) => Math.round(v * 100) / 100;
  const p0 = [cx + rOuter * Math.cos(a0 * DEG), cy + rOuter * Math.sin(a0 * DEG)];
  const p1 = [cx + rOuter * Math.cos(a1 * DEG), cy + rOuter * Math.sin(a1 * DEG)];
  return `
    <circle cx="${cx}" cy="${cy}" r="${rOuter}" fill="none" stroke="${color}" stroke-width="0.7"
            stroke-dasharray="2 3" opacity=".55"/>
    <circle cx="${cx}" cy="${cy}" r="${rInner}" fill="none" stroke="${color}" stroke-width="0.7"
            stroke-dasharray="2 3" opacity=".55"/>
    <circle cx="${cx}" cy="${cy}" r="1.4" fill="${color}"/>
    <path d="M${f(cx)} ${f(cy)} L${f(p0[0])} ${f(p0[1])} M${f(cx)} ${f(cy)} L${f(p1[0])} ${f(p1[1])}"
          stroke="${color}" stroke-width="0.7" opacity=".7"/>`;
}

export { cShape, cGuides, thickArc, pathFrom, DEG };
