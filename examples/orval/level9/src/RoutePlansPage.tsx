import {
  Alert, Button, CircularProgress, List, ListItemButton, ListItemText,
  Pagination, Paper, Stack, TextField, Typography,
} from '@mui/material';
import { useEffect, useMemo, useRef, useState, type FormEvent } from 'react';
import { useSearchParams } from 'react-router';
import { getApiError, isUnauthenticated } from './api/errors';
import { usePlaces, usePlacesById } from './api/use-places';
import { useRoutePresence } from './api/use-route-presence';
import {
  routePlanInputSchema, useRoutePlanActions, useRoutePlanDetail, useRoutePlans,
  type RoutePlanDetail, type RoutePlanInput, type RoutePlanStatus, type Transition,
} from './api/use-route-plans';
import { useUsers, type User } from './api/use-management';
import { useNotificationDraft } from './LiveNotifications';
import type { PlaceSummary } from './places';
import { routeGeometry } from './route-geometry';
import { RoutePlanMap } from './RoutePlanMap';
import { RoutePlanStops } from './RoutePlanStops';

const emptyPlaces: PlaceSummary[] = [];
const emptyPlaceIds: number[] = [];
const statusLabels: Record<RoutePlanStatus, string> = { draft: '下書き', submitted: '申請中', approved: '承認済み' };
const actionLabels: Record<Transition, string> = { submit: '申請', approve: '承認', return: '差し戻し' };

type Draft = RoutePlanInput & { base?: { id: number; etag: string } };
type Errors = { name?: string; placeIds?: string; message?: string };

function editDraft({ plan, etag }: RoutePlanDetail): Draft {
  // レベル4と同じく、編集を始めた時点のデータと版を組にして保持する。
  return { name: plan.name, placeIds: plan.placeIds, base: { id: plan.id, etag } };
}

export function RoutePlansPage({ user }: { user: User }) {
  const [params, setParams] = useSearchParams();
  const planParam = params.get('plan') ?? '';
  const urlId = /^[1-9]\d*$/.test(planParam) && Number(planParam) <= 2147483647 ? Number(planParam) : undefined;
  const [draft, setDraft] = useState<Draft>();
  useNotificationDraft(Boolean(draft));
  const [insertAt, setInsertAt] = useState<number>();
  const [errors, setErrors] = useState<Errors>({});
  const [notice, setNotice] = useState('');
  const [busy, setBusy] = useState(false);
  const [conflict, setConflict] = useState('');
  const isOpen = useRef(false);
  useEffect(() => {
    isOpen.current = true;
    return () => { isOpen.current = false; };
  }, []);

  const selectedId = draft ? draft.base?.id : urlId;
  const list = useRoutePlans();
  const detail = useRoutePlanDetail(selectedId);
  const [candidatePage, setCandidatePage] = useState(1);
  const [candidateSearch, setCandidateSearch] = useState('');
  const [focusedPlaceId, setFocusedPlaceId] = useState<number>();
  const actions = useRoutePlanActions();
  const selected = detail.data?.plan;
  const editingForAnother = user.role === 'admin' && !!draft?.base && !!selected && selected.creatorId !== user.id;
  const users = useUsers(editingForAnother);
  const creator = users.data?.find((candidate) => candidate.id === selected?.creatorId);
  const placeQuery = usePlaces({
    q: candidateSearch.trim() || undefined,
    assigneeId: editingForAnother && creator?.role === 'assignee' ? creator.id : undefined,
  }, candidatePage, Boolean(draft) && (!editingForAnother || Boolean(creator)));
  const savedPlaceIds = selected?.placeIds ?? emptyPlaceIds;
  // 配列1つから表示を組み立てるため、一覧と地図の訪問順を別々に更新する必要がない。
  const placeIds = draft?.placeIds ?? savedPlaceIds;
  const stopQueries = usePlacesById([...new Set([...placeIds, ...savedPlaceIds])]);
  const candidates = draft ? placeQuery.data?.items ?? emptyPlaces : emptyPlaces;
  const candidatePages = placeQuery.data ? Math.ceil(placeQuery.data.total / placeQuery.data.pageSize) : 0;
  const placesById = useMemo(() => {
    const places = new Map(candidates.map((place) => [place.id, place]));
    for (const stop of stopQueries) {
      if (stop.isSuccess) places.set(stop.data.id, stop.data);
    }
    return places;
  }, [candidates, stopQueries]);
  const route = useMemo(() => routeGeometry(placeIds, placesById), [placeIds, placesById]);
  const stopsReady = stopQueries.every((query) => !query.isPending);
  const missingPlace = stopsReady && placeIds.some((id) => !placesById.has(id));
  const ownsSelected = selected?.creatorId === user.id;
  const canEdit = !!draft && !busy && !conflict;
  const sharedFocus = canEdit && focusedPlaceId !== undefined && placeIds.includes(focusedPlaceId) ? focusedPlaceId : undefined;
  const presence = useRoutePresence(detail.isSuccess ? selectedId : undefined, sharedFocus);
  const otherEditors = presence?.others ?? [];

  function setDraftEditor(next?: Draft) {
    setDraft(next);
    setInsertAt(undefined);
    setFocusedPlaceId(undefined);
    setCandidateSearch('');
    setCandidatePage(1);
    setErrors({});
    setConflict('');
    setNotice('');
  }

  function selectPlan(id: number) {
    setErrors({});
    setConflict('');
    setNotice('');
    // レベル0の拠点詳細と同様に、URLから同じ計画を開ける。
    setParams({ plan: String(id) });
  }

  function changeDraft(update: (current: Draft) => Draft) {
    if (!canEdit) return;
    setDraft((current) => current && update(current));
    setErrors({});
  }

  function changeVisitOrder(update: (current: number[]) => number[]) {
    changeDraft((current) => ({ ...current, placeIds: update(current.placeIds) }));
    setInsertAt(undefined);
  }

  function addPlace(id: number) {
    if (!placesById.has(id)) return;
    setFocusedPlaceId(id);
    changeVisitOrder((current) => {
      if (current.includes(id)) return current;
      const index = insertAt ?? current.length;
      return [...current.slice(0, index), id, ...current.slice(index)];
    });
  }

  function movePlace(index: number, offset: -1 | 1) {
    changeVisitOrder((current) => {
      const reordered = [...current];
      const destination = index + offset;
      if (destination < 0 || destination >= current.length) return current;
      [reordered[index], reordered[destination]] = [reordered[destination], reordered[index]];
      return reordered;
    });
  }

  async function handleWriteError(error: unknown) {
    if (isUnauthenticated(error)) return;
    const apiError = getApiError(error);
    if (error instanceof Error && 'status' in error && (error.status === 412 || error.status === 409)) {
      // 最新版を取得しても、表示中の下書きと編集開始時の版は置き換えない。
      setConflict(apiError.message);
      await Promise.all([detail.refetch(), actions.refreshList()]);
    } else {
      setErrors({ ...apiError.fieldErrors, message: apiError.message });
    }
  }

  async function save(event: FormEvent) {
    event.preventDefault();
    if (!draft || !canEdit) return;
    const parsed = routePlanInputSchema.safeParse({ name: draft.name, placeIds: draft.placeIds });
    if (!parsed.success) {
      const fields: Errors = {};
      for (const issue of parsed.error.issues) {
        if (issue.path[0] === 'name') fields.name = '空白以外の文字を含む名前を80文字以内で入力してください。';
        if (issue.path[0] === 'placeIds') fields.placeIds = '重複しない訪問先を選んでください。';
      }
      setErrors(fields);
      return;
    }
    setBusy(true);
    setErrors({});
    try {
      if (draft.base) {
        await actions.updatePlan(draft.base.id, draft.base.etag, parsed.data);
        if (isOpen.current && urlId !== draft.base.id) selectPlan(draft.base.id);
      } else {
        const id = await actions.createPlan(parsed.data);
        if (isOpen.current) selectPlan(id);
      }
      setDraftEditor();
      setNotice('下書きを保存しました。');
    } catch (error) {
      await handleWriteError(error);
    } finally {
      setBusy(false);
    }
  }

  async function changeStatus(action: Transition) {
    if (busy || draft || !detail.isSuccess) return;
    setBusy(true);
    setErrors({});
    setConflict('');
    setNotice('');
    try {
      await actions.changeStatus(action, detail.data.plan.id, detail.data.etag);
      setNotice(`${actionLabels[action]}しました。`);
    } catch (error) {
      await handleWriteError(error);
    } finally {
      setBusy(false);
    }
  }

  return (
    <main className="workspace">
      <Paper component="section" variant="outlined" className="map-panel" aria-labelledby="route-map-title">
        <div className="panel-heading map-heading">
          <Typography id="route-map-title" component="h2" variant="h6">巡回経路</Typography>
        </div>
        {canEdit && <Alert severity="info" className="picking-alert">地図のピンをクリックすると、指定した位置に訪問先を追加できる。</Alert>}
        <RoutePlanMap places={[...placesById.values()]} placeIds={placeIds} line={route?.line} focusPlaceIds={savedPlaceIds}
          onAddPlace={canEdit ? addPlace : undefined} />
        <div className="map-footer">
          {route ? `直線区間の概算合計 ${(route.distanceMeters / 1000).toLocaleString('ja-JP', { maximumFractionDigits: 1 })} km`
            : missingPlace ? '閲覧できない拠点があるため距離を計算できない。' : '訪問先を2件以上選ぶと概算距離を表示する。'}
          <span className="map-credit">背景地図 Natural Earth</span>
        </div>
      </Paper>
      <div className="side-panel">
        <Paper component="section" variant="outlined" aria-labelledby="route-list-title">
          <div className="panel-heading">
            <Typography id="route-list-title" component="h2" variant="h6">巡回計画</Typography>
            <Button variant="contained" size="small" disabled={!!draft || busy}
              onClick={() => setDraftEditor({ name: '', placeIds: [] })}>新規計画</Button>
          </div>
          {list.isPending && <div className="list-message"><CircularProgress size={20} aria-label="巡回計画を取得中" /></div>}
          {list.isError && (
            <Alert severity="error" action={<Button onClick={() => list.refetch()}>再試行</Button>}>{getApiError(list.error).message}</Alert>
          )}
          {list.data?.length === 0 && <Typography className="list-message" color="text.secondary">巡回計画はまだない。</Typography>}
          <List className="place-list" disablePadding>
            {list.data?.map((plan) => (
              <ListItemButton key={plan.id} disabled={!!draft || busy} selected={plan.id === selectedId}
                onClick={() => selectPlan(plan.id)}>
                <ListItemText primary={plan.name} secondary={statusLabels[plan.status]} />
              </ListItemButton>
            ))}
          </List>
        </Paper>
        {(draft || selectedId !== undefined || notice) && (
          <Paper component="section" variant="outlined" aria-labelledby="route-detail-title">
            <div className="panel-heading">
              <Typography id="route-detail-title" component="h2" variant="h6">
                {draft ? (draft.base ? '下書き編集' : '新規計画') : '計画詳細'}
              </Typography>
            </div>
            <Stack className="detail-content" spacing={2}>
              {notice && <Alert severity="success" onClose={() => setNotice('')}>{notice}</Alert>}
              {errors.message && <Alert severity="error">{errors.message}</Alert>}
              {conflict && (
                <Alert severity="warning">
                  {conflict}
                  {draft && ' 下書きは保持している。'}
                  {detail.isFetching && ' 最新の計画を取得中…'}
                  {detail.isSuccess && !detail.isFetching && (
                    <>
                      <Typography variant="body2">最新の状態は「{statusLabels[detail.data.plan.status]}」。</Typography>
                      {draft && (
                        <Typography variant="body2">
                          最新の訪問順は {detail.data.plan.placeIds.map((id) => placesById.get(id)?.name ?? `#${id}`).join(' → ') || '空'}。
                        </Typography>
                      )}
                      {draft && detail.data.plan.status === 'draft' &&
                        (detail.data.plan.creatorId === user.id || user.role === 'admin') && (
                        <Button size="small" onClick={() => setDraftEditor(editDraft(detail.data))}>最新の計画から編集し直す</Button>
                      )}
                    </>
                  )}
                </Alert>
              )}
              {selectedId !== undefined && detail.isPending && <CircularProgress size={20} aria-label="計画の詳細を取得中" />}
              {selectedId !== undefined && detail.isError && (
                <Alert severity="error" action={<Button onClick={() => detail.refetch()}>再試行</Button>}>{getApiError(detail.error).message}</Alert>
              )}
              {presence && <Typography variant="body2" color="text.secondary" role="status">
                {presence.status === 'connected'
                  ? `共同編集に接続済み${otherEditors.length ? ` · 参加者 ${[...new Set(otherEditors.map((peer) => peer.loginId))].join('、')}` : ''}`
                  : presence.status === 'reconnecting' ? '共同編集に再接続中…' : '共同編集に接続中…'}
              </Typography>}
              {editingForAnother && users.isError && (
                <Alert severity="error" action={<Button onClick={() => users.refetch()}>再試行</Button>}>作成者を確認できなかった。</Alert>
              )}
              {draft && placeQuery.isError && (
                <Alert severity="error" action={<Button onClick={() => placeQuery.refetch()}>再試行</Button>}>訪問先の候補を取得できなかった。</Alert>
              )}
              {draft ? (
                <Stack component="form" spacing={2} onSubmit={save} noValidate>
                  <TextField label="計画名" size="small" value={draft.name} required disabled={!canEdit}
                    onChange={(event) => changeDraft((current) => ({ ...current, name: event.target.value }))}
                    error={!!errors.name} helperText={errors.name} />
                  <TextField label="訪問先を検索" size="small" value={candidateSearch}
                    slotProps={{ htmlInput: { maxLength: 100 } }}
                    onChange={(event) => { setCandidateSearch(event.target.value); setCandidatePage(1); }} />
                  {candidatePages > 1 && <Pagination aria-label="訪問先候補のページ" size="small"
                    count={candidatePages} page={Math.min(candidatePage, candidatePages)}
                    onChange={(_event, page) => setCandidatePage(page)} />}
                  <RoutePlanStops placeIds={placeIds} placesById={placesById} candidates={candidates}
                    editors={otherEditors} edit={canEdit ? {
                    insertAt, setInsertAt, addPlace, movePlace, focusedPlaceId: sharedFocus,
                    focus: selectedId === undefined ? undefined : (id) => setFocusedPlaceId(sharedFocus === id ? undefined : id),
                    removePlace: (index) => changeVisitOrder((ids) => ids.filter((_, position) => position !== index)),
                  } : undefined} />
                  {errors.placeIds && <Typography color="error" variant="body2" role="alert">{errors.placeIds}</Typography>}
                  <Stack direction="row" spacing={1}>
                    <Button type="submit" variant="contained" disabled={!canEdit}>下書きを保存</Button>
                    <Button disabled={busy} onClick={() => setDraftEditor()}>キャンセル</Button>
                  </Stack>
                </Stack>
              ) : selected && (
                <>
                  <div>
                    <Typography component="h3" variant="h6">{selected.name}</Typography>
                    <Typography variant="body2">状態 {statusLabels[selected.status]}</Typography>
                  </div>
                  <RoutePlanStops placeIds={placeIds} placesById={placesById} editors={otherEditors} />
                  {errors.placeIds && <Typography color="error" variant="body2" role="alert">{errors.placeIds}</Typography>}
                  {selected.status === 'draft' && (ownsSelected || user.role === 'admin') && (
                    <>
                      {placeIds.length < 2 && <Typography variant="body2" color="text.secondary">申請には訪問先が2件以上必要。</Typography>}
                      {missingPlace && <Typography variant="body2" color="text.secondary">申請するには閲覧できない拠点を訪問順から外す。</Typography>}
                      <Stack direction="row" spacing={1}>
                        <Button disabled={busy || !detail.isSuccess} onClick={() => detail.isSuccess && setDraftEditor(editDraft(detail.data))}>編集</Button>
                        {ownsSelected && <Button variant="contained" disabled={busy || !detail.isSuccess || !stopsReady || missingPlace || placeIds.length < 2}
                          onClick={() => changeStatus('submit')}>申請</Button>}
                      </Stack>
                    </>
                  )}
                  {selected.status === 'submitted' && user.role === 'admin' && (
                    <Stack direction="row" spacing={1}>
                      <Button variant="contained" disabled={busy || !detail.isSuccess} onClick={() => changeStatus('approve')}>承認</Button>
                      <Button variant="outlined" disabled={busy || !detail.isSuccess} onClick={() => changeStatus('return')}>差し戻し</Button>
                    </Stack>
                  )}
                  <div>
                    <Typography component="h3" variant="subtitle2">承認履歴</Typography>
                    {selected.history.length === 0 ? <Typography variant="body2" color="text.secondary">状態の変更はまだない。</Typography> : (
                      <ul className="route-history">
                        {selected.history.map((change, index) => (
                          <li key={`${change.changedAt}-${index}`}>
                            <Typography variant="body2">{statusLabels[change.previousStatus]} → {statusLabels[change.newStatus]}</Typography>
                            <Typography variant="caption" color="text.secondary">
                              {change.actorLoginId} · <time dateTime={change.changedAt}>{new Date(change.changedAt).toLocaleString('ja-JP')}</time>
                            </Typography>
                          </li>
                        ))}
                      </ul>
                    )}
                  </div>
                </>
              )}
            </Stack>
          </Paper>
        )}
      </div>
    </main>
  );
}
