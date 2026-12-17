<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
import { RouterLink, useRoute } from "vue-router";

import BaseCard from "@/components/BaseCard.vue";
import EmptyState from "@/components/EmptyState.vue";
import PageHead from "@/components/PageHead.vue";

// An address the interface has no page for: a link from an older version, or one typed wrong.
const route = useRoute();
</script>

<template>
  <PageHead title="No such page">
    <template #sub
      >Activate has nothing at <code class="ac-mono">{{ route.path }}</code>. The link may be wrong, or from an older
      version.</template
    >
  </PageHead>
  <BaseCard>
    <EmptyState icon="bi-signpost-split" title="Where to?">
      <template #actions>
        <RouterLink :to="{ name: 'overview' }" class="btn btn-primary">Overview</RouterLink>
        <RouterLink :to="{ name: 'machines' }" class="btn btn-outline-secondary">Machines</RouterLink>
        <RouterLink :to="{ name: 'connect' }" class="btn btn-outline-secondary">Connect a machine</RouterLink>
      </template>
    </EmptyState>
  </BaseCard>
</template>
