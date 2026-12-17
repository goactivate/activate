// SPDX-License-Identifier: Apache-2.0
// Numbers in words, as the pages write them: 1,204 rather than 1204, and "1 machine" but "2 machines".

const integers = new Intl.NumberFormat("en-US");

// num writes n with its thousands separated.
export function num(n: number): string {
  return integers.format(n);
}

// plural writes n with the word for one of it or for many: plural(2, "machine") is "2 machines".
export function plural(n: number, one: string, many = `${one}s`): string {
  return `${num(n)} ${n === 1 ? one : many}`;
}

// bytes writes a size as a person reads one: 812 bytes, 41 KB, 2.3 MB. A kilobyte is 1,024 bytes, as a file's size is
// shown by the system it is on. The number and its unit are joined by a no-break space, so a line never ends between
// them.
export function bytes(n: number): string {
  if (n < 1024) {
    return `${num(n)}\u00a0${n === 1 ? "byte" : "bytes"}`;
  }
  const units = ["KB", "MB", "GB", "TB"];
  let size = n / 1024;
  let unit = 0;
  while (size >= 1024 && unit < units.length - 1) {
    size /= 1024;
    unit++;
  }
  const shown = size < 10 ? Math.round(size * 10) / 10 : Math.round(size);
  return `${num(shown)}\u00a0${units[unit]}`;
}
