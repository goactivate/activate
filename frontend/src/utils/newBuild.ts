// SPDX-License-Identifier: Apache-2.0
// A page's code is fetched the first time the page is visited, under the names of the build the tab was opened on. A
// server that has been upgraded since no longer has those files, and the tab would stay broken until somebody reloaded
// it. Vite says when a fetch of that kind fails: the tab reloads, which brings the new build, and does so once a minute
// at most, so that a server that really is down is not asked again and again.
//
// A tab that is being left is not reloaded. Firefox cancels what a page is still fetching as soon as it starts to leave
// the page, and Vite cannot tell a cancelled fetch from a file the server no longer has, so a reload then would take the
// tab back to the page it was leaving. The browser says that it is about to leave (beforeunload) before it cancels
// anything. A page that stays after all, as it does when a link turns out to be a download, is in use again with the
// next click or key.

const REMEMBER = "activate-reloaded-for-a-new-build";
const A_MINUTE = 60_000;

// The window and its location are given, so that a test can give its own, as the real location cannot be stood in for.
export function reloadForANewBuild(
  page: EventTarget = window,
  location: Pick<Location, "reload"> = window.location,
): void {
  let leaving = false;
  page.addEventListener("beforeunload", () => {
    leaving = true;
  });
  for (const used of ["pointerdown", "keydown"]) {
    page.addEventListener(
      used,
      () => {
        leaving = false;
      },
      { capture: true },
    );
  }
  page.addEventListener("vite:preloadError", (event) => {
    if (leaving) {
      // What could not be fetched goes with the page, and nothing needs saying about it.
      event.preventDefault();
      return;
    }
    try {
      const last = Number(sessionStorage.getItem(REMEMBER));
      if (Date.now() - last < A_MINUTE) {
        return;
      }
      sessionStorage.setItem(REMEMBER, String(Date.now()));
    } catch {
      // Where nothing can be remembered, a reload could not be told from the one before it, and the error is left to
      // be seen.
      return;
    }
    event.preventDefault();
    location.reload();
  });
}
