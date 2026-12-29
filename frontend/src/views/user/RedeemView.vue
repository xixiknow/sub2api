<template>
  <AppLayout>
    <div class="mx-auto max-w-2xl">
      <RedeemPanel :show-balance-card="true" />
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import AppLayout from '@/components/layout/AppLayout.vue'
import RedeemPanel from '@/components/user/payment/RedeemPanel.vue'
</script>
