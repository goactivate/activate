// SPDX-License-Identifier: Apache-2.0
/// <reference types="vite/client" />

// Bootstrap's JavaScript ships without types. These are the parts the interface uses, and the little of each it calls.
// Each is imported by the component that opens and closes things with it, never as the whole bundle.
declare module "bootstrap/js/dist/dropdown" {
  export default class Dropdown {
    static getOrCreateInstance(element: Element): Dropdown;
    hide(): void;
    dispose(): void;
  }
}
declare module "bootstrap/js/dist/modal" {
  export default class Modal {
    constructor(element: Element, options?: { backdrop?: boolean | "static"; keyboard?: boolean; focus?: boolean });
    show(): void;
    hide(): void;
    dispose(): void;
  }
}
declare module "bootstrap/js/dist/offcanvas" {
  export default class Offcanvas {
    constructor(element: Element);
    show(): void;
    hide(): void;
    dispose(): void;
  }
}
