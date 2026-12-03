/**
 * 渠道状态页的测智状态（fork）：在渠道状态外层加载一次可见分组的测智结论，
 * 通过 provide / inject 交给卡片与画廊入口；加载失败时静默不显示。
 */
import { computed, inject, provide, ref, type ComputedRef, type InjectionKey, type Ref } from 'vue'
import { iqGalleryAPI, type IQGalleryGroup } from '@/api/iqGallery'

export interface IQGroupStatusContext {
  groups: Ref<Map<number, IQGalleryGroup>>
  hasAny: ComputedRef<boolean>
  reload: () => Promise<void>
}

const IQ_GROUP_STATUS_KEY: InjectionKey<IQGroupStatusContext> = Symbol('iqGroupStatus')

export function provideIQGroupStatus(): IQGroupStatusContext {
  const groups = ref(new Map<number, IQGalleryGroup>())
  const hasAny = computed(() => groups.value.size > 0)
  async function reload() {
    try {
      const list = await iqGalleryAPI.listGroups()
      groups.value = new Map(list.map((g) => [g.group_id, g]))
    } catch {
      groups.value = new Map()
    }
  }
  const ctx: IQGroupStatusContext = { groups, hasAny, reload }
  provide(IQ_GROUP_STATUS_KEY, ctx)
  void reload()
  return ctx
}

export function useIQGroupStatus(): IQGroupStatusContext | null {
  return inject(IQ_GROUP_STATUS_KEY, null)
}

const VERDICT_RANK: Record<string, number> = { failed: 0, unknown: 1, '': 2, passed: 3 }

/** 一张卡片可能对应多个分组：优先展示最差的结论（未通过 > 未知 > 通过）。 */
export function pickIQGroupStatus(
  groups: Map<number, IQGalleryGroup> | undefined,
  groupIds: number[] | undefined
): IQGalleryGroup | null {
  if (!groups || groups.size === 0 || !groupIds?.length) return null
  let picked: IQGalleryGroup | null = null
  for (const id of groupIds) {
    const g = groups.get(id)
    if (!g) continue
    if (!picked || (VERDICT_RANK[g.verdict] ?? 1) < (VERDICT_RANK[picked.verdict] ?? 1)) picked = g
  }
  return picked
}
