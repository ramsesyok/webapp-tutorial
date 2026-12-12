import { useQueries, useQueryClient } from '@tanstack/react-query';
import type { PlaceInput, SearchFilters } from '../places';
import {
  getGetPlaceQueryKey,
  getGetPlaceQueryOptions,
  getListPlacesQueryKey,
  getListPlacePinsQueryKey,
  useCreatePlace,
  useDeletePlace,
  useGetPlace,
  useListPlaces,
  useListPlacePins,
  useUpdatePlace,
} from './generated/places';

export function usePlacesById(ids: number[]) {
  // 巡回計画に保存したIDは、候補一覧の表示ページから独立して解決する。
  return useQueries({
    queries: ids.map((id) => getGetPlaceQueryOptions(id, { query: { select: (response) => response.data } })),
  });
}

// Orvalが生成したフックを呼ぶ。HTTPレスポンスから画面で使う本文を取り出す。
export function usePlaces(filters: SearchFilters & { assigneeId?: number }, page: number, enabled = true) {
  return useListPlaces({ ...filters, page }, { query: { enabled, select: (response) => response.data } });
}

export function usePlacePins(filters: SearchFilters, bbox: string | undefined) {
  // キーにbboxを含め、Orvalが受け取るAbortSignalで古い地図リクエストを中断する。
  return useListPlacePins({ ...filters, bbox: bbox ?? '' }, {
    query: { enabled: bbox !== undefined, select: (response) => response.data },
  });
}

export const placeCatalogPaths: readonly string[] = [
  getListPlacesQueryKey()[0], getListPlacePinsQueryKey()[0],
];

export function refreshPlaceCatalog(client: ReturnType<typeof useQueryClient>) {
  return client.invalidateQueries({
    predicate: ({ queryKey: [path] }) => typeof path === 'string' && placeCatalogPaths.includes(path),
  });
}

export function usePlace(id: number | undefined) {
  return useGetPlace(id ?? 0, {
    query: {
      enabled: id !== undefined,
      select: (response) => response.data,
      // 選択を外した場所の詳細は、すぐにキャッシュから消す（gcTimeの既定値は5分）。
      // 削除した場所のURLへブラウザーの「戻る」で移ったとき、古い詳細を表示せずに取得し直し、見つからないことを表示するため。
      gcTime: 0,
    },
  });
}

export function usePlaceMutations() {
  const client = useQueryClient();
  const create = useCreatePlace();
  const update = useUpdatePlace();
  const remove = useDeletePlace();

  return {
    async create(body: PlaceInput) {
      const response = await create.mutateAsync({ data: body });
      await refreshPlaceCatalog(client);
      return response.data;
    },
    async update(id: number, body: PlaceInput) {
      const response = await update.mutateAsync({ placeId: id, data: body });
      await Promise.all([
        refreshPlaceCatalog(client),
        client.invalidateQueries({ queryKey: getGetPlaceQueryKey(id), exact: true }),
      ]);
      return response.data;
    },
    async remove(id: number) {
      await remove.mutateAsync({ placeId: id });
      // 削除した場所の詳細キャッシュは、ここでは消さない。まだ選択中なので、消すとTanStack Queryが詳細を再取得して404になる。
      // 呼び出し側が選択を外すと、usePlaceのgcTime: 0によってキャッシュから消える。
      await refreshPlaceCatalog(client);
    },
  };
}
