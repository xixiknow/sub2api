<template>
  <ChannelStatusV1View v-if="isV1" />
  <ChannelStatusV2View v-else />
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { isChannelMonitorV1Mode } from '@/utils/featureFlags'
import { provideIQGroupStatus } from '@/components/iq/useIQGroupStatus'
import ChannelStatusV1View from './ChannelStatusV1View.vue'
import ChannelStatusV2View from './ChannelStatusV2View.vue'

const isV1 = computed(() => isChannelMonitorV1Mode())

// fork: 加载一次可见分组的测智状态，供 V1 / V2 卡片徽章与画廊入口使用。
provideIQGroupStatus()
</script>
