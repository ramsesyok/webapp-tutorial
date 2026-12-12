import ArrowDownward from '@mui/icons-material/ArrowDownward';
import ArrowUpward from '@mui/icons-material/ArrowUpward';
import Close from '@mui/icons-material/Close';
import { Button, IconButton, MenuItem, Stack, TextField, Typography } from '@mui/material';
import type { RoutePresenceMember } from './api/generated/places';
import type { PlaceSummary } from './places';

type Props = {
  placeIds: number[];
  placesById: ReadonlyMap<number, PlaceSummary>;
  candidates?: PlaceSummary[];
  editors?: RoutePresenceMember[];
  edit?: {
    insertAt: number | undefined;
    setInsertAt: (index: number | undefined) => void;
    addPlace: (id: number) => void;
    focus?: (id: number) => void;
    focusedPlaceId?: number;
    movePlace: (index: number, offset: -1 | 1) => void;
    removePlace: (index: number) => void;
  };
};

export function RoutePlanStops({ placeIds, placesById, candidates = [], editors = [], edit }: Props) {
  const available = candidates.filter((place) => !placeIds.includes(place.id));
  return (
    <Stack spacing={1}>
      <Typography component="h3" variant="subtitle2">訪問順</Typography>
      {placeIds.length === 0 ? <Typography variant="body2" color="text.secondary">訪問先はまだない。</Typography> : (
        <ol className="route-stops">
          {placeIds.map((id, index) => {
            const name = placesById.get(id)?.name ?? `拠点 #${id}（閲覧できない）`;
            const focusedBy = [...new Set(editors.filter((editor) => editor.placeId === id).map((editor) => editor.loginId))];
            return (
              <li key={id}>
                <Stack direction="row" spacing={0.5} sx={{ alignItems: 'center', justifyContent: 'space-between' }}>
                  <Stack>
                    <Typography variant="body2">{name}</Typography>
                    {focusedBy.length > 0 && (
                      <Typography variant="caption" color="primary" role="status">編集中 {focusedBy.join('、')}</Typography>
                    )}
                  </Stack>
                  {edit && (
                    <Stack direction="row" sx={{ flexShrink: 0 }}>
                      <IconButton size="small" aria-label={`${name}を前へ`} disabled={index === 0}
                        onClick={() => edit.movePlace(index, -1)}><ArrowUpward fontSize="small" /></IconButton>
                      <IconButton size="small" aria-label={`${name}を後ろへ`} disabled={index === placeIds.length - 1}
                        onClick={() => edit.movePlace(index, 1)}><ArrowDownward fontSize="small" /></IconButton>
                      <IconButton size="small" aria-label={`${name}を訪問順から外す`}
                        onClick={() => edit.removePlace(index)}><Close fontSize="small" /></IconButton>
                    </Stack>
                  )}
                </Stack>
                {edit?.focus && placesById.has(id) && (
                  <Button size="small" aria-label={`${name}の編集状態を共有`} aria-pressed={edit.focusedPlaceId === id}
                    onClick={() => edit.focus?.(id)}>
                    {edit.focusedPlaceId === id ? '編集中を解除' : '編集中にする'}
                  </Button>
                )}
              </li>
            );
          })}
        </ol>
      )}
      {edit && available.length > 0 && (
        <>
          {placeIds.length > 0 && (
            <TextField select label="追加位置" size="small" value={edit.insertAt ?? 'end'}
              onChange={(event) => edit.setInsertAt(event.target.value === 'end' ? undefined : Number(event.target.value))}>
              <MenuItem value="end">末尾</MenuItem>
              <MenuItem value={0}>先頭</MenuItem>
              {placeIds.slice(0, -1).map((id, index) => (
                <MenuItem key={id} value={index + 1}>{index + 1}番の後</MenuItem>
              ))}
            </TextField>
          )}
          <TextField select label="訪問先を選ぶ" size="small" value=""
            onChange={(event) => edit.addPlace(Number(event.target.value))}>
            {available.map((place) => <MenuItem key={place.id} value={place.id}>{place.name}</MenuItem>)}
          </TextField>
        </>
      )}
    </Stack>
  );
}
