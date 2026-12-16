// SPDX-License-Identifier: Apache-2.0
// Times as the pages say them, in the server's time zone: a machine's last request is "Yesterday, 4:12 PM" wherever the
// browser that shows it is, because the server counts its days (today's requests, the chart's days) in its own zone,
// and a page that counted in another would disagree with itself. A zone of "" is the browser's own, for a server that
// does not know the name of its zone.
//
// The words are American English, as the drawings have them: Dec 17, 1:52 PM.

// Clock is what a time is said against: now, and the zone the server keeps its calendar in.
export interface Clock {
  now: Date;
  zone: string;
}

const MINUTE = 60_000;
const HOUR = 60 * MINUTE;
const DAY = 24 * HOUR;

// Formatters are slow to make and quick to use, so each is made once for each zone and shape.
const formatters = new Map<string, Intl.DateTimeFormat>();
function formatter(zone: string, options: Intl.DateTimeFormatOptions): Intl.DateTimeFormat {
  const key = `${zone}|${JSON.stringify(options)}`;
  let f = formatters.get(key);
  if (!f) {
    f = new Intl.DateTimeFormat("en-US", { ...options, timeZone: zone || undefined });
    formatters.set(key, f);
  }
  return f;
}

function at(t: Date | string): Date {
  return typeof t === "string" ? new Date(t) : t;
}

// day is the calendar date of t in zone, as YYYY-MM-DD.
export function day(t: Date | string, zone: string): string {
  const parts = formatter(zone, { year: "numeric", month: "2-digit", day: "2-digit" }).formatToParts(at(t));
  const part = (type: Intl.DateTimeFormatPartTypes): string => parts.find((p) => p.type === type)?.value ?? "";
  return `${part("year")}-${part("month")}-${part("day")}`;
}

// daysBetween counts the calendar days from a to b, both YYYY-MM-DD: 1 from yesterday to today.
export function daysBetween(a: string, b: string): number {
  return Math.round((Date.parse(`${b}T00:00:00Z`) - Date.parse(`${a}T00:00:00Z`)) / DAY);
}

// date is "Dec 17, 2026".
export function date(t: Date | string, zone: string): string {
  return formatter(zone, { month: "short", day: "numeric", year: "numeric" }).format(at(t));
}

// dayDate is a calendar date, YYYY-MM-DD, said as date says a time: "Dec 17, 2026". The day is the day whatever the
// zone, so it is said in UTC, where its midnight is.
export function dayDate(d: string): string {
  return date(`${d}T00:00:00Z`, "UTC");
}

// shortDate is "Dec 17" in the current year, and date otherwise.
export function shortDate(t: Date | string, clock: Clock): string {
  const d = day(t, clock.zone);
  if (d.slice(0, 4) !== day(clock.now, clock.zone).slice(0, 4)) {
    return date(t, clock.zone);
  }
  return formatter(clock.zone, { month: "short", day: "numeric" }).format(at(t));
}

// time is "1:52 PM".
export function time(t: Date | string, zone: string): string {
  return formatter(zone, { hour: "numeric", minute: "2-digit" }).format(at(t));
}

// dateTime is "Today, 1:52 PM", "Yesterday, 4:12 PM" or "Dec 12, 9:30 AM".
export function dateTime(t: Date | string, clock: Clock): string {
  const days = daysBetween(day(t, clock.zone), day(clock.now, clock.zone));
  const d = days === 0 ? "Today" : days === 1 ? "Yesterday" : shortDate(t, clock);
  return `${d}, ${time(t, clock.zone)}`;
}

// ago is how long before now t was, roughly, as a person says it: "just now", "12 min ago", "yesterday", "3 weeks
// ago". A time a little ahead of now, from a clock a moment ahead of the browser's, is "just now".
export function ago(t: Date | string, clock: Clock): string {
  const days = daysBetween(day(t, clock.zone), day(clock.now, clock.zone));
  if (days <= 0) {
    const min = Math.round((clock.now.getTime() - at(t).getTime()) / MINUTE);
    if (min < 1) return "just now";
    if (min < 60) return `${min} min ago`;
    return `${Math.round(min / 60)} h ago`;
  }
  if (days === 1) return "yesterday";
  if (days < 14) return `${days} days ago`;
  if (days < 60) return `${Math.round(days / 7)} weeks ago`;
  if (days < 730) return `${Math.round(days / 30)} months ago`;
  return `${Math.round(days / 365)} years ago`;
}

// longDay is today as the overview heads itself: "Thursday, December 17".
export function longDay(clock: Clock): string {
  return formatter(clock.zone, { weekday: "long", month: "long", day: "numeric" }).format(clock.now);
}

// span says a length of time in its largest whole unit: "3 minutes", "5 hours", "12 days".
export function span(ms: number): string {
  const n = Math.abs(ms);
  const say = (count: number, unit: string): string => `${count} ${unit}${count === 1 ? "" : "s"}`;
  if (n < MINUTE) return say(Math.round(n / 1000), "second");
  if (n < HOUR) return say(Math.floor(n / MINUTE), "minute");
  if (n < DAY) return say(Math.floor(n / HOUR), "hour");
  return say(Math.floor(n / DAY), "day");
}

// skew says how far a machine's clock is from the server's, from the seconds the server measured (negative when the
// machine is behind): "5 hours behind", "4 hours 20 minutes ahead", "3 days behind". Minutes are said under a day,
// because the line Microsoft's own KMS hosts draw is at 4 hours, and "4 hours" would not say which side of it a clock
// is.
export function skew(seconds: number): string {
  const ms = Math.abs(seconds) * 1000;
  const way = seconds < 0 ? "behind" : "ahead";
  if (ms >= DAY) {
    return `${span(ms)} ${way}`;
  }
  const hours = Math.floor(ms / HOUR);
  const minutes = Math.round((ms - hours * HOUR) / MINUTE);
  const parts = [
    hours ? `${hours} hour${hours === 1 ? "" : "s"}` : "",
    minutes ? `${minutes} minute${minutes === 1 ? "" : "s"}` : "",
  ];
  return `${parts.filter(Boolean).join(" ") || "0 minutes"} ${way}`;
}
