// SPDX-License-Identifier: Apache-2.0
import { onBeforeUnmount, ref, type Ref } from "vue";

import { useToastsStore } from "@/stores/toasts";
import { copyText } from "@/utils/clipboard";

// How long a copy button says Copied before it goes back to Copy.
const SAID_FOR = 1600;

// useCopy puts text on the clipboard (utils/clipboard.ts), and says so on the button for a moment (done). A browser that
// refuses is said in a notice, with what to do instead.
export function useCopy(): { done: Ref<boolean>; copy: (text: string) => Promise<void> } {
  const done = ref(false);
  const toasts = useToastsStore();
  let timer: ReturnType<typeof setTimeout> | undefined;

  async function copy(text: string): Promise<void> {
    if (!(await copyText(text))) {
      toasts.error("The browser didn't let Activate copy.", "Select the text and copy it with the keyboard instead.");
      return;
    }
    done.value = true;
    clearTimeout(timer);
    timer = setTimeout(() => (done.value = false), SAID_FOR);
  }

  onBeforeUnmount(() => clearTimeout(timer));
  return { done, copy };
}
