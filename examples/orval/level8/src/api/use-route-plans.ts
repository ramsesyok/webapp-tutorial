import { useQueryClient } from '@tanstack/react-query';
import { areaNameSchema } from '../area-name';
import {
  getGetRoutePlanQueryKey, getListRoutePlansQueryKey, useApproveRoutePlan, useCreateRoutePlan,
  useGetRoutePlan, useListRoutePlans, useReturnRoutePlan, useSubmitRoutePlan, useUpdateRoutePlan,
  type RoutePlan, type RoutePlanInput,
} from './generated/places';
import { UpdateRoutePlanBody } from './generated/validation';

export type { RoutePlanInput, RoutePlanStatus } from './generated/places';
export type RoutePlanDetail = { plan: RoutePlan; etag: string };

// レベル4と同様に、生成したスキーマを使い、名前の文字数をサーバーの数え方に揃える。
export const routePlanInputSchema = UpdateRoutePlanBody.extend({ name: areaNameSchema(UpdateRoutePlanBody.shape.name) });

export function useRoutePlans() {
  return useListRoutePlans({ query: { select: (response) => response.data } });
}

export function useRoutePlanDetail(id: number | undefined) {
  return useGetRoutePlan(id ?? 0, {
    query: {
      enabled: id !== undefined,
      select: (response): RoutePlanDetail => {
        const etag = response.headers.get('ETag');
        if (!etag) throw new Error('巡回計画の版を取得できませんでした。');
        return { plan: response.data, etag };
      },
    },
  });
}

type Transition = 'submit' | 'approve' | 'return';
export type { Transition };

export function useRoutePlanActions() {
  const client = useQueryClient();
  const create = useCreateRoutePlan();
  const update = useUpdateRoutePlan();
  const submit = useSubmitRoutePlan();
  const approve = useApproveRoutePlan();
  const returnToDraft = useReturnRoutePlan();

  async function refreshPlan(routePlanId: number) {
    // 一覧の状態と詳細の履歴・ETagを同じサーバーの状態に揃える。
    await Promise.all([
      client.invalidateQueries({ queryKey: getListRoutePlansQueryKey() }),
      client.invalidateQueries({ queryKey: getGetRoutePlanQueryKey(routePlanId), exact: true }),
    ]);
  }

  return {
    async createPlan(input: RoutePlanInput) {
      const { data } = await create.mutateAsync({ data: input });
      await refreshPlan(data.id);
      return data.id;
    },
    async updatePlan(routePlanId: number, etag: string, input: RoutePlanInput) {
      await update.mutateAsync({ routePlanId, data: input, headers: { 'If-Match': etag } });
      await refreshPlan(routePlanId);
    },
    async changeStatus(action: Transition, routePlanId: number, etag: string) {
      const mutation = { submit, approve, return: returnToDraft }[action];
      await mutation.mutateAsync({ routePlanId, headers: { 'If-Match': etag } });
      await refreshPlan(routePlanId);
    },
    refreshList: () => client.invalidateQueries({ queryKey: getListRoutePlansQueryKey() }),
  };
}
