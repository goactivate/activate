// SPDX-License-Identifier: Apache-2.0

// Coalesced is a function that runs another at most once in a while, and can be told to forget a run it still owes.
export interface Coalesced {
  (): void;
  cancel(): void;
}

// coalesce runs fn at once, and then at most once every wait milliseconds: calls in between are run as one, at the end
// of the wait. A page that reads again whenever a machine asks would otherwise read a hundred times a second on a busy
// morning, and show nothing a person could take in any sooner.
export function coalesce(fn: () => void, wait: number): Coalesced {
  let timer: ReturnType<typeof setTimeout> | undefined;
  let owed = false;

  function run(): void {
    owed = false;
    fn();
    timer = setTimeout(after, wait);
  }
  function after(): void {
    timer = undefined;
    if (owed) {
      run();
    }
  }

  const coalesced = (() => {
    if (timer === undefined) {
      run();
    } else {
      owed = true;
    }
  }) as Coalesced;
  coalesced.cancel = () => {
    clearTimeout(timer);
    timer = undefined;
    owed = false;
  };
  return coalesced;
}
