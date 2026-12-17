// SPDX-License-Identifier: Apache-2.0
// The products, as the products page shares them with the product it opens beside its list (ProductView), which is a
// route of its own under the page's and is drawn in the page's RouterView: the page reads the list once, and provides
// it; the product finds itself in it.
import { inject, provide, type InjectionKey, type Ref } from "vue";

import type { CatalogProduct } from "@/features/products/api";

const KEY: InjectionKey<Ref<CatalogProduct[] | null>> = Symbol("products");

export function provideCatalog(products: Ref<CatalogProduct[] | null>): void {
  provide(KEY, products);
}

// useCatalog is the list the products page provides. A product drawn anywhere else has no list to find itself in,
// which is a mistake in the routes, and is said at once.
export function useCatalog(): Ref<CatalogProduct[] | null> {
  const products = inject(KEY);
  if (!products) {
    throw new Error("a product is drawn outside the products page, which provides the list it is found in");
  }
  return products;
}
