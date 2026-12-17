<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, useId, useTemplateRef } from "vue";

import { num } from "@/utils/numbers";
import { dayDate } from "@/utils/time";

// The one chart: requests a day for the last 30 days, Windows and Office stacked. It is drawn as SVG at the width it is
// given, and drawn again when that changes. Windows is blue and Office orange, validated as a pair on both schemes'
// surfaces; the legend says the totals in words, and a table view gives every value, because light orange is under 3:1
// on white. Bars stand on the baseline with a 4px round at their data end, and a 2px gap of the surface between the two
// parts of a stack. Hovering a day shows its numbers; the table is how a keyboard or a screen reader reads them.
const props = defineProps<{
  days: { date: string; windows: number; office: number }[];
  // today is the server's date, YYYY-MM-DD, which the last day is, said as "Today".
  today: string;
}>();

const box = useTemplateRef<HTMLElement>("box");
const width = ref(0);
const hovered = ref<number | null>(null);
const tip = ref({ left: 0, top: 0 });
const tableShown = ref(false);
const tableId = useId();

let observer: ResizeObserver | null = null;
onMounted(() => {
  const el = box.value!;
  width.value = el.clientWidth;
  observer = new ResizeObserver(() => (width.value = el.clientWidth));
  observer.observe(el);
});
onBeforeUnmount(() => observer?.disconnect());

const windows = computed(() => props.days.reduce((n, d) => n + d.windows, 0));
const office = computed(() => props.days.reduce((n, d) => n + d.office, 0));
const busiest = computed(() =>
  props.days.reduce<(typeof props.days)[number] | null>(
    (top, d) => (!top || d.windows + d.office > top.windows + top.office ? d : top),
    null,
  ),
);

// Short and long names of a day: "Dec 14", and "Today, so far" for the last.
const short = (d: string): string => (d === props.today ? "Today" : dayDate(d).replace(/, \d{4}$/, ""));
const long = (d: string): string => (d === props.today ? "Today, so far" : dayDate(d));

const summary = computed(() => {
  const top = busiest.value;
  const most =
    top && top.windows + top.office > 0 ? ` Busiest on ${long(top.date)}, with ${num(top.windows + top.office)}.` : "";
  return `Requests a day for the last ${props.days.length} days: ${num(windows.value)} from Windows and ${num(office.value)} from Office.${most}`;
});

// The drawing, worked out from the width.
const PAD_LEFT = 30;
const PAD_BOTTOM = 24;
const PAD_TOP = 6;
const chart = computed(() => {
  const W = width.value;
  if (!W || props.days.length === 0) {
    return null;
  }
  const H = W < 520 ? 150 : 190;
  const plotW = W - PAD_LEFT;
  const plotH = H - PAD_BOTTOM - PAD_TOP;
  const max = Math.max(1, ...props.days.map((d) => d.windows + d.office));
  const step = niceStep(max);
  const top = Math.ceil(max / step) * step;
  const y = (v: number): number => PAD_TOP + plotH - (v / top) * plotH;
  const slot = plotW / props.days.length;
  const bw = Math.max(3, Math.min(28, slot - (slot > 14 ? 6 : 2)));
  const r = Math.min(4, bw / 2);
  const base = PAD_TOP + plotH;

  // A bar's top part has its data end rounded; the rest are square.
  const roundTop = (x: number, yy: number, w: number, h: number): string =>
    h <= 0
      ? ""
      : h < r
        ? `M${x},${yy + h}V${yy}H${x + w}V${yy + h}Z`
        : `M${x},${yy + h}V${yy + r}Q${x},${yy} ${x + r},${yy}H${x + w - r}Q${x + w},${yy} ${x + w},${yy + r}V${yy + h}Z`;

  const grid: { y: number; label: string }[] = [];
  for (let v = 0; v <= top; v += step) {
    grid.push({ y: y(v), label: num(v) });
  }

  const bars = props.days.map((d, i) => {
    const x = PAD_LEFT + i * slot + (slot - bw) / 2;
    const hw = (d.windows / top) * plotH;
    const ho = (d.office / top) * plotH;
    const gap = d.windows && d.office ? 2 : 0;
    return {
      i,
      x,
      hit: { x: PAD_LEFT + i * slot, w: slot },
      office: d.office ? roundTop(x, base - hw - gap - ho, bw, ho) : "",
      windows: d.windows
        ? d.office
          ? { rect: { y: base - hw, h: hw } }
          : { path: roundTop(x, base - hw, bw, hw) }
        : null,
    };
  });

  // A label under each Monday, and today's. From today back, a label too close to the one after it is left out, so
  // none overlap; the last stays inside the drawing.
  const marks = props.days
    .map((d, i) => ({ d, x: PAD_LEFT + i * slot + slot / 2 }))
    .filter(({ d }) => d.date === props.today || new Date(`${d.date}T00:00:00Z`).getUTCDay() === 1);
  const labels: { x: number; anchor: string; text: string }[] = [];
  let next = Infinity;
  for (const { d, x } of marks.reverse()) {
    if (next - x < 52) continue;
    const end = x + 18 > W;
    labels.push({ x: end ? W : x, anchor: end ? "end" : "middle", text: short(d.date) });
    next = x;
  }

  return { W, H, base, bw, grid, bars, labels };
});

// niceStep is the gap between the grid's lines: a round number that gives four or five lines over the tallest day.
function niceStep(max: number): number {
  const rough = max / 4;
  const power = 10 ** Math.floor(Math.log10(rough));
  for (const m of [1, 2, 2.5, 5, 10]) {
    if (m * power >= rough) {
      return Math.max(1, m * power);
    }
  }
  return 10 * power;
}

function hover(e: MouseEvent, i: number): void {
  hovered.value = i;
  const el = box.value!;
  const rect = el.getBoundingClientRect();
  const tipEl = el.querySelector<HTMLElement>(".ac-tip");
  const tw = tipEl?.offsetWidth ?? 160;
  const th = tipEl?.offsetHeight ?? 90;
  tip.value = {
    left: Math.min(Math.max(0, e.clientX - rect.left + 12), el.clientWidth - tw),
    top: Math.max(0, e.clientY - rect.top - th - 12),
  };
}

const shownDay = computed(() => (hovered.value === null ? null : (props.days[hovered.value] ?? null)));
const newestFirst = computed(() => props.days.slice().reverse());
</script>

<template>
  <div class="d-flex flex-wrap align-items-center gap-2 mb-3">
    <ul class="ac-legend">
      <li>
        <i></i>Windows <b>{{ num(windows) }}</b>
      </li>
      <li>
        <i class="office"></i>Office <b>{{ num(office) }}</b>
      </li>
    </ul>
    <button
      type="button"
      class="btn btn-sm btn-outline-secondary ms-auto d-inline-flex align-items-center gap-2"
      :aria-expanded="tableShown"
      :aria-controls="tableId"
      @click="tableShown = !tableShown"
    >
      <i class="bi bi-table" aria-hidden="true"></i>Table
    </button>
  </div>
  <div ref="box" class="ac-chart" role="img" :aria-label="summary" @mouseleave="hovered = null">
    <svg v-if="chart" :viewBox="`0 0 ${chart.W} ${chart.H}`" :height="chart.H" aria-hidden="true">
      <g class="ac-grid">
        <line v-for="g in chart.grid" :key="g.y" :x1="30" :x2="chart.W" :y1="g.y" :y2="g.y" />
      </g>
      <g class="ac-axis">
        <text v-for="g in chart.grid" :key="g.y" :x="22" :y="g.y + 4" text-anchor="end">{{ g.label }}</text>
        <text v-for="l in chart.labels" :key="l.text" :x="l.x" :y="chart.H - 6" :text-anchor="l.anchor">
          {{ l.text }}
        </text>
      </g>
      <g v-for="b in chart.bars" :key="b.i">
        <path v-if="b.office" class="ac-bar-off" :d="b.office" />
        <rect
          v-if="b.windows && b.windows.rect"
          class="ac-bar-win"
          :x="b.x"
          :y="b.windows.rect.y"
          :width="chart.bw"
          :height="b.windows.rect.h"
        />
        <path v-else-if="b.windows && b.windows.path" class="ac-bar-win" :d="b.windows.path" />
        <rect
          class="ac-hit"
          :x="b.hit.x"
          :y="6"
          :width="b.hit.w"
          :height="chart.base - 6"
          @mousemove="hover($event, b.i)"
        />
        <rect
          class="ac-hl"
          :class="{ on: hovered === b.i }"
          :x="b.x"
          :y="chart.base + 3"
          :width="chart.bw"
          height="2"
          rx="1"
        />
      </g>
    </svg>
    <div v-show="shownDay" class="ac-tip" :style="{ left: `${tip.left}px`, top: `${tip.top}px` }">
      <template v-if="shownDay">
        <b>{{ long(shownDay.date) }}</b>
        <span><span class="ac-fam">Windows</span>{{ num(shownDay.windows) }}</span>
        <span><span class="ac-fam office">Office</span>{{ num(shownDay.office) }}</span>
        <span class="border-top mt-1 pt-1"
          ><span>All</span><b class="m-0">{{ num(shownDay.windows + shownDay.office) }}</b></span
        >
      </template>
    </div>
  </div>
  <div v-show="tableShown" :id="tableId" class="table-responsive mt-3">
    <table class="table table-sm ac-table mb-0">
      <caption class="visually-hidden">
        Requests a day, the newest first
      </caption>
      <thead>
        <tr>
          <th scope="col">Day</th>
          <th scope="col" class="text-end">Windows</th>
          <th scope="col" class="text-end">Office</th>
          <th scope="col" class="text-end">All</th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="d in newestFirst" :key="d.date">
          <th scope="row" class="fw-normal">{{ long(d.date) }}</th>
          <td class="text-end">{{ num(d.windows) }}</td>
          <td class="text-end">{{ num(d.office) }}</td>
          <td class="text-end fw-semibold">{{ num(d.windows + d.office) }}</td>
        </tr>
      </tbody>
    </table>
  </div>
</template>
