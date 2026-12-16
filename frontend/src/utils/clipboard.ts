// SPDX-License-Identifier: Apache-2.0

// copyText puts text on the clipboard, and says whether it could.
//
// Activate is served over plain HTTP on an address inside a network, and a browser gives the clipboard API only to a
// page it counts as secure: HTTPS, or localhost. Everywhere else the API is not there at all, so the text is copied the
// way that came before it: selected in a field of its own, and copied as a person's Ctrl+C would. The browser allows
// that from the click of a button, which is the only place this is called from.
export async function copyText(text: string): Promise<boolean> {
  if (window.isSecureContext && navigator.clipboard) {
    try {
      await navigator.clipboard.writeText(text);
      return true;
    } catch {
      // Refused (no permission, or the document is not focused): the old way may still work.
    }
  }
  const field = document.createElement("textarea");
  field.value = text;
  field.setAttribute("readonly", "");
  // Out of sight, and fixed so that selecting it does not scroll the page to where it is.
  field.style.position = "fixed";
  field.style.top = "0";
  field.style.left = "-9999px";
  document.body.append(field);
  const focused = document.activeElement as HTMLElement | null;
  field.select();
  let copied: boolean;
  try {
    copied = document.execCommand("copy");
  } catch {
    copied = false;
  }
  field.remove();
  focused?.focus();
  return copied;
}
